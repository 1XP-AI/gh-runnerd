package livecanary

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"strings"
	"testing"
	"time"
)

func TestParseGitHubActionsOIDCJWKSFeedsRS256IdentityVerifier(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal("generate synthetic OIDC signing key:", err)
	}
	unsupported := map[string]any{"kty": "EC", "kid": "ec-key", "alg": "ES256", "crv": "P-256", "x": "ignored", "y": "ignored"}
	jwk := githubOIDCJWKFixture(key, "fixture-key")
	jwk["x5c"] = []string{"unused-certificate-chain"}
	jwk["x5t#S256"] = "unused-thumbprint"
	data := encodeGitHubOIDCJWKSet(t, unsupported, jwk)

	keys, err := parseGitHubActionsOIDCJWKS(data)
	if err != nil || len(keys) != 1 || keys["fixture-key"] == nil {
		t.Fatalf("parse issuer key set: keys=%v err=%v", keys, err)
	}
	now := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	policy := testGitHubOIDCPolicy()
	token := signGitHubOIDCToken(t, key, `{"alg":"RS256","typ":"JWT","kid":"fixture-key"}`, testGitHubOIDCClaims(policy, now))
	identity, err := verifyGitHubActionsOIDCIdentity(token, keys, policy, now)
	if err != nil || identity.TokenID != "fixture-jti" {
		t.Fatalf("verify identity using parsed JWKS key: identity=%+v err=%v", identity, err)
	}
	minimal := githubOIDCJWKFixture(key, "fixture-key")
	delete(minimal, "alg")
	delete(minimal, "use")
	delete(minimal, "key_ops")
	if _, err := parseGitHubActionsOIDCJWKS(encodeGitHubOIDCJWKSet(t, minimal)); err != nil {
		t.Fatalf("parse RFC-optional JWK use and algorithm fields: %v", err)
	}
}

func TestParseGitHubActionsOIDCJWKSRejectsAmbiguousOrUnusableKeySets(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal("generate synthetic OIDC signing key:", err)
	}
	valid := githubOIDCJWKFixture(key, "fixture-key")
	validJSON, err := json.Marshal(valid)
	if err != nil {
		t.Fatal("encode synthetic JWK:", err)
	}
	duplicateMember := strings.Replace(string(validJSON), `"kty":"RSA"`, `"kty":"RSA","KTY":"RSA"`, 1)
	duplicateMemberSet := []byte(`{"keys":[` + duplicateMember + `]}`)
	duplicateKeyIDSet := encodeGitHubOIDCJWKSet(t, valid, githubOIDCJWKFixture(key, "fixture-key"))
	wrongUse := githubOIDCJWKFixture(key, "fixture-key")
	wrongUse["use"] = "enc"
	wrongOperations := githubOIDCJWKFixture(key, "fixture-key")
	wrongOperations["key_ops"] = []string{"sign"}
	duplicateOperations := githubOIDCJWKFixture(key, "fixture-key")
	duplicateOperations["key_ops"] = []string{"verify", "verify"}
	wrongAlgorithm := githubOIDCJWKFixture(key, "fixture-key")
	wrongAlgorithm["alg"] = "PS256"
	badModulus := githubOIDCJWKFixture(key, "fixture-key")
	badModulus["n"] = "="
	badExponent := githubOIDCJWKFixture(key, "fixture-key")
	badExponent["e"] = base64.RawURLEncoding.EncodeToString([]byte{1})
	privateKey := githubOIDCJWKFixture(key, "fixture-key")
	privateKey["d"] = base64.RawURLEncoding.EncodeToString(key.D.Bytes())
	unknownOnly := map[string]any{"kty": "EC", "kid": "ec-key", "alg": "ES256", "crv": "P-256", "x": "ignored", "y": "ignored"}

	for _, tc := range []struct {
		name string
		data []byte
	}{
		{name: "empty", data: nil},
		{name: "missing keys", data: []byte(`{}`)},
		{name: "empty keys", data: []byte(`{"keys":[]}`)},
		{name: "duplicate member", data: duplicateMemberSet},
		{name: "duplicate key id", data: duplicateKeyIDSet},
		{name: "wrong use", data: encodeGitHubOIDCJWKSet(t, wrongUse)},
		{name: "wrong key operations", data: encodeGitHubOIDCJWKSet(t, wrongOperations)},
		{name: "duplicate key operations", data: encodeGitHubOIDCJWKSet(t, duplicateOperations)},
		{name: "wrong algorithm", data: encodeGitHubOIDCJWKSet(t, wrongAlgorithm)},
		{name: "malformed modulus", data: encodeGitHubOIDCJWKSet(t, badModulus)},
		{name: "malformed exponent", data: encodeGitHubOIDCJWKSet(t, badExponent)},
		{name: "private key parameter", data: encodeGitHubOIDCJWKSet(t, privateKey)},
		{name: "unsupported key only", data: encodeGitHubOIDCJWKSet(t, unknownOnly)},
		{name: "oversized document", data: bytes.Repeat([]byte(" "), maxGitHubActionsOIDCJWKSBytes+1)},
		{name: "trailing JSON", data: append(encodeGitHubOIDCJWKSet(t, valid), []byte(` {}`)...)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := parseGitHubActionsOIDCJWKS(tc.data); err == nil {
				t.Fatal("accepted ambiguous or unusable JWKS")
			}
		})
	}
}

func githubOIDCJWKFixture(key *rsa.PrivateKey, kid string) map[string]any {
	return map[string]any{
		"kty": "RSA", "kid": kid, "alg": "RS256", "use": "sig", "key_ops": []string{"verify"},
		"n": base64.RawURLEncoding.EncodeToString(key.N.Bytes()),
		"e": base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.E)).Bytes()),
	}
}

func encodeGitHubOIDCJWKSet(t *testing.T, keys ...map[string]any) []byte {
	t.Helper()
	data, err := json.Marshal(map[string]any{"keys": keys})
	if err != nil {
		t.Fatal("encode synthetic JWK set:", err)
	}
	return data
}
