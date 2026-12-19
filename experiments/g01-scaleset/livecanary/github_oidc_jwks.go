package livecanary

import (
	"bytes"
	"crypto/rsa"
	"encoding/json"
	"io"
	"math/big"
)

const (
	maxGitHubActionsOIDCJWKSBytes = 64 << 10
	maxGitHubActionsOIDCJWKSKeys  = 64
	maxGitHubActionsOIDCJWKBytes  = 16 << 10
)

// parseGitHubActionsOIDCJWKS converts a bounded JWKS document into the RSA
// verification keys accepted by the offline token verifier. It does not fetch
// the document or establish its source trust; callers must obtain it through a
// separately reviewed issuer trust policy.
func parseGitHubActionsOIDCJWKS(data []byte) (map[string]*rsa.PublicKey, error) {
	if len(data) == 0 || len(data) > maxGitHubActionsOIDCJWKSBytes || !uniqueKeys(json.NewDecoder(bytes.NewReader(data))) {
		return nil, ErrApproval
	}
	var set struct {
		Keys []json.RawMessage `json:"keys"`
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	if decoder.Decode(&set) != nil || len(set.Keys) == 0 || len(set.Keys) > maxGitHubActionsOIDCJWKSKeys {
		return nil, ErrApproval
	}
	var trailing any
	if decoder.Decode(&trailing) != io.EOF {
		return nil, ErrApproval
	}

	keys := make(map[string]*rsa.PublicKey, len(set.Keys))
	seenRSAKeyIDs := make(map[string]struct{}, len(set.Keys))
	for _, encoded := range set.Keys {
		encoded = bytes.TrimSpace(encoded)
		if len(encoded) == 0 || len(encoded) > maxGitHubActionsOIDCJWKBytes || encoded[0] != '{' || !uniqueKeys(json.NewDecoder(bytes.NewReader(encoded))) {
			return nil, ErrApproval
		}
		var jwk struct {
			KeyType       string          `json:"kty"`
			KeyID         string          `json:"kid"`
			Algorithm     json.RawMessage `json:"alg"`
			Use           json.RawMessage `json:"use"`
			KeyOperations json.RawMessage `json:"key_ops"`
			Modulus       string          `json:"n"`
			Exponent      string          `json:"e"`
			D             json.RawMessage `json:"d"`
			P             json.RawMessage `json:"p"`
			Q             json.RawMessage `json:"q"`
			DP            json.RawMessage `json:"dp"`
			DQ            json.RawMessage `json:"dq"`
			QI            json.RawMessage `json:"qi"`
			OtherPrimes   json.RawMessage `json:"oth"`
		}
		if json.Unmarshal(encoded, &jwk) != nil || jwk.KeyType == "" {
			return nil, ErrApproval
		}
		if len(jwk.D) > 0 || len(jwk.P) > 0 || len(jwk.Q) > 0 || len(jwk.DP) > 0 || len(jwk.DQ) > 0 || len(jwk.QI) > 0 || len(jwk.OtherPrimes) > 0 {
			return nil, ErrApproval
		}
		if jwk.KeyType != "RSA" {
			continue
		}
		if jwk.KeyID != "" {
			if !validOIDCString(jwk.KeyID, 256) {
				return nil, ErrApproval
			}
			if _, duplicate := seenRSAKeyIDs[jwk.KeyID]; duplicate {
				return nil, ErrApproval
			}
			seenRSAKeyIDs[jwk.KeyID] = struct{}{}
		}
		if jwk.KeyID == "" {
			continue
		}
		algorithm, err := optionalJWKString(jwk.Algorithm, 32)
		if err != nil {
			return nil, ErrApproval
		}
		if algorithm != "" && algorithm != "RS256" {
			continue
		}
		use, err := optionalJWKString(jwk.Use, 16)
		if err != nil {
			return nil, ErrApproval
		}
		if use != "" && use != "sig" {
			continue
		}
		verifyOnly, err := jwkAllowsRS256Verification(jwk.KeyOperations)
		if err != nil {
			return nil, ErrApproval
		}
		if !verifyOnly {
			continue
		}
		modulusBytes, okModulus := decodeGitHubOIDCPart(jwk.Modulus, 1024)
		exponentBytes, okExponent := decodeGitHubOIDCPart(jwk.Exponent, 4)
		if !okModulus || !okExponent || len(modulusBytes) == 0 || len(exponentBytes) == 0 || modulusBytes[0] == 0 || exponentBytes[0] == 0 {
			return nil, ErrApproval
		}
		modulus := new(big.Int).SetBytes(modulusBytes)
		exponent := new(big.Int).SetBytes(exponentBytes)
		if !exponent.IsInt64() {
			return nil, ErrApproval
		}
		key := &rsa.PublicKey{N: modulus, E: int(exponent.Int64())}
		if !validGitHubOIDCSigningKey(key) {
			return nil, ErrApproval
		}
		keys[jwk.KeyID] = key
	}
	if len(keys) == 0 {
		return nil, ErrApproval
	}
	return keys, nil
}

func optionalJWKString(raw json.RawMessage, max int) (string, error) {
	if len(raw) == 0 {
		return "", nil
	}
	return decodeGitHubOIDCStringClaim(raw, max)
}

func jwkAllowsRS256Verification(raw json.RawMessage) (bool, error) {
	if len(raw) == 0 {
		return true, nil
	}
	var operations []string
	if json.Unmarshal(raw, &operations) != nil {
		return false, ErrApproval
	}
	seen := make(map[string]struct{}, len(operations))
	for _, operation := range operations {
		if _, duplicate := seen[operation]; duplicate {
			return false, ErrApproval
		}
		seen[operation] = struct{}{}
	}
	return len(operations) == 1 && operations[0] == "verify", nil
}
