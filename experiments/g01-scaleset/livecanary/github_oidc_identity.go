package livecanary

import (
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/1XP-AI/gh-runnerd/experiments/g02-auth/handoff"
)

const (
	githubActionsOIDCIssuer     = "https://token.actions.githubusercontent.com"
	githubOIDCAdmissionAudience = "gh-runnerd-g01-admission-v1"
	maxGitHubOIDCTokenBytes     = 32 * 1024
	maxGitHubOIDCPartBytes      = 16 * 1024
	githubOIDCClockSkew         = 30 * time.Second
	// Local admission ceilings; they are not claims about GitHub's configured token TTL.
	maxGitHubOIDCAge      = 10 * time.Minute
	maxGitHubOIDCLifetime = 10 * time.Minute
)

// githubOIDCPolicy binds one approved public canary job. Its values come from
// reviewed configuration; this type does not discover or infer authority from
// token claims. Subject uses GitHub's immutable owner/repository ID format and
// the named environment.
type githubOIDCPolicy struct {
	Audience             string
	Subject              string
	RepositoryOwner      string
	RepositoryOwnerID    string
	Repository           string
	RepositoryID         string
	RepositoryVisibility string
	EventName            string
	Ref                  string
	SHA                  string
	WorkflowRef          string
	WorkflowSHA          string
	JobWorkflowRef       string
	JobWorkflowSHA       string
	ActorID              string
	RunID                string
	RunAttempt           string
	Environment          string
	RunnerEnvironment    string
	MaxTokenAge          time.Duration
	MaxTokenLifetime     time.Duration
}

// githubOIDCIdentity contains only verified identity claims. TokenID must be
// consumed by durable replay state before any protected effect; this function
// is stateless and does not prevent reuse of the same valid token.
type githubOIDCIdentity struct {
	Issuer               string
	Audience             string
	Subject              string
	RepositoryOwner      string
	RepositoryOwnerID    string
	Repository           string
	RepositoryID         string
	RepositoryVisibility string
	EventName            string
	Ref                  string
	SHA                  string
	WorkflowRef          string
	WorkflowSHA          string
	JobWorkflowRef       string
	JobWorkflowSHA       string
	ActorID              string
	RunID                string
	RunAttempt           string
	Environment          string
	RunnerEnvironment    string
	TokenID              string
	IssuedAt             time.Time
	NotBefore            time.Time
	ExpiresAt            time.Time
}

// verifyGitHubActionsOIDCIdentity verifies an RS256 GitHub Actions OIDC token
// against keys that the caller has already obtained and trusted. It performs
// no discovery, network access, token request, credential handling, or replay
// accounting. A production caller must source/rotate the keys from a reviewed
// issuer trust policy and durably consume TokenID before protected effects.
func verifyGitHubActionsOIDCIdentity(token string, trustedKeys map[string]*rsa.PublicKey, policy githubOIDCPolicy, now time.Time) (githubOIDCIdentity, error) {
	if len(token) == 0 || len(token) > maxGitHubOIDCTokenBytes || now.IsZero() || !policy.valid() {
		return githubOIDCIdentity{}, ErrApproval
	}
	first := strings.IndexByte(token, '.')
	if first < 1 {
		return githubOIDCIdentity{}, ErrApproval
	}
	relativeSecond := strings.IndexByte(token[first+1:], '.')
	if relativeSecond < 1 || strings.IndexByte(token[first+1+relativeSecond+1:], '.') >= 0 {
		return githubOIDCIdentity{}, ErrApproval
	}
	second := first + 1 + relativeSecond
	encodedHeader, encodedClaims, encodedSignature := token[:first], token[first+1:second], token[second+1:]
	headerBytes, okHeader := decodeGitHubOIDCPart(encodedHeader, maxGitHubOIDCPartBytes)
	claimsBytes, okClaims := decodeGitHubOIDCPart(encodedClaims, maxGitHubOIDCPartBytes)
	signature, okSignature := decodeGitHubOIDCPart(encodedSignature, maxGitHubOIDCPartBytes)
	if !okHeader || !okClaims || !okSignature {
		return githubOIDCIdentity{}, ErrApproval
	}
	var header map[string]json.RawMessage
	if DecodeStrict(headerBytes, &header) != nil || header == nil {
		return githubOIDCIdentity{}, ErrApproval
	}
	for name := range header {
		if name != "alg" && name != "typ" && name != "kid" && name != "x5t" {
			return githubOIDCIdentity{}, ErrApproval
		}
	}
	algorithm, errAlgorithm := decodeGitHubOIDCStringClaim(header["alg"], 32)
	tokenType, errType := decodeGitHubOIDCStringClaim(header["typ"], 32)
	keyID, errKeyID := decodeGitHubOIDCStringClaim(header["kid"], 256)
	if errAlgorithm != nil || errType != nil || errKeyID != nil || algorithm != "RS256" || tokenType != "JWT" {
		return githubOIDCIdentity{}, ErrApproval
	}
	if thumbprint, ok := header["x5t"]; ok {
		if _, err := decodeGitHubOIDCStringClaim(thumbprint, 256); err != nil {
			return githubOIDCIdentity{}, ErrApproval
		}
	}
	key := trustedKeys[keyID]
	if !validGitHubOIDCSigningKey(key) || len(signature) != (key.N.BitLen()+7)/8 {
		return githubOIDCIdentity{}, ErrApproval
	}
	signed := token[:second]
	digest := sha256.Sum256([]byte(signed))
	if rsa.VerifyPKCS1v15(key, crypto.SHA256, digest[:], signature) != nil {
		return githubOIDCIdentity{}, ErrApproval
	}
	var claims map[string]json.RawMessage
	if DecodeStrict(claimsBytes, &claims) != nil || claims == nil {
		return githubOIDCIdentity{}, ErrApproval
	}
	identity, err := decodeGitHubOIDCIdentity(claims)
	if err != nil || !identity.matches(policy, now) {
		return githubOIDCIdentity{}, ErrApproval
	}
	return identity, nil
}

func decodeGitHubOIDCIdentity(claims map[string]json.RawMessage) (githubOIDCIdentity, error) {
	stringClaim := func(name string) (string, error) {
		raw, ok := claims[name]
		if !ok {
			return "", ErrApproval
		}
		return decodeGitHubOIDCStringClaim(raw, 4096)
	}
	numberClaim := func(name string) (int64, error) {
		raw, ok := claims[name]
		if !ok {
			return 0, ErrApproval
		}
		value, err := strconv.ParseInt(string(raw), 10, 64)
		if err != nil || value <= 0 {
			return 0, ErrApproval
		}
		return value, nil
	}
	audience, err := decodeGitHubOIDCAudience(claims["aud"])
	if err != nil {
		return githubOIDCIdentity{}, ErrApproval
	}
	var identity githubOIDCIdentity
	identity.Audience = audience
	fields := []struct {
		name string
		to   *string
	}{
		{"iss", &identity.Issuer}, {"sub", &identity.Subject},
		{"repository_owner", &identity.RepositoryOwner}, {"repository_owner_id", &identity.RepositoryOwnerID},
		{"repository", &identity.Repository}, {"repository_id", &identity.RepositoryID},
		{"repository_visibility", &identity.RepositoryVisibility}, {"event_name", &identity.EventName},
		{"ref", &identity.Ref}, {"sha", &identity.SHA},
		{"workflow_ref", &identity.WorkflowRef}, {"workflow_sha", &identity.WorkflowSHA},
		{"job_workflow_ref", &identity.JobWorkflowRef}, {"job_workflow_sha", &identity.JobWorkflowSHA},
		{"actor_id", &identity.ActorID}, {"run_id", &identity.RunID}, {"run_attempt", &identity.RunAttempt},
		{"environment", &identity.Environment}, {"runner_environment", &identity.RunnerEnvironment},
		{"jti", &identity.TokenID},
	}
	for _, field := range fields {
		value, e := stringClaim(field.name)
		if e != nil {
			return githubOIDCIdentity{}, ErrApproval
		}
		*field.to = value
	}
	issued, err := numberClaim("iat")
	if err != nil {
		return githubOIDCIdentity{}, ErrApproval
	}
	notBefore, err := numberClaim("nbf")
	if err != nil {
		return githubOIDCIdentity{}, ErrApproval
	}
	expires, err := numberClaim("exp")
	if err != nil {
		return githubOIDCIdentity{}, ErrApproval
	}
	identity.IssuedAt = time.Unix(issued, 0).UTC()
	identity.NotBefore = time.Unix(notBefore, 0).UTC()
	identity.ExpiresAt = time.Unix(expires, 0).UTC()
	return identity, nil
}

func decodeGitHubOIDCStringClaim(raw json.RawMessage, max int) (string, error) {
	var value string
	if len(raw) == 0 || json.Unmarshal(raw, &value) != nil || !validOIDCString(value, max) {
		return "", ErrApproval
	}
	return value, nil
}

func decodeGitHubOIDCAudience(raw json.RawMessage) (string, error) {
	if len(raw) == 0 {
		return "", ErrApproval
	}
	var single string
	if json.Unmarshal(raw, &single) == nil && validOIDCString(single, 512) {
		return single, nil
	}
	var values []string
	if json.Unmarshal(raw, &values) != nil || len(values) != 1 || !validOIDCString(values[0], 512) {
		return "", ErrApproval
	}
	return values[0], nil
}

func decodeGitHubOIDCPart(encoded string, max int) ([]byte, bool) {
	if len(encoded) == 0 || len(encoded) > max || strings.Contains(encoded, "=") {
		return nil, false
	}
	decoded, err := base64.RawURLEncoding.Strict().DecodeString(encoded)
	if err != nil || base64.RawURLEncoding.EncodeToString(decoded) != encoded {
		return nil, false
	}
	return decoded, true
}

func validGitHubOIDCSigningKey(key *rsa.PublicKey) bool {
	return key != nil && key.N != nil && key.N.Sign() > 0 && key.N.Bit(0) == 1 && key.N.BitLen() >= 2048 && key.N.BitLen() <= 8192 && key.E >= 3 && key.E <= (1<<31)-1 && key.E%2 == 1
}

func (p githubOIDCPolicy) valid() bool {
	if p.Audience != githubOIDCAdmissionAudience || !validOIDCString(p.RepositoryOwner, 100) || !component.MatchString(p.RepositoryOwner) || !validOIDCString(p.Repository, 205) || !validOIDCPositiveDecimal(p.RepositoryOwnerID) || !validOIDCPositiveDecimal(p.RepositoryID) || p.RepositoryVisibility != "public" || p.EventName != "workflow_dispatch" || p.RunnerEnvironment != "self-hosted" || p.RunAttempt != "1" || !validOIDCPositiveDecimal(p.ActorID) || !validOIDCPositiveDecimal(p.RunID) || !validOIDCPositiveDecimal(p.RunAttempt) || !validOIDCString(p.Environment, 100) || !component.MatchString(p.Environment) || !validOIDCString(p.Subject, 512) || !sha.MatchString(p.SHA) || p.SHA != p.WorkflowSHA || !sha.MatchString(p.WorkflowSHA) || !sha.MatchString(p.JobWorkflowSHA) || !handoffValidBranchRef(p.Ref) || p.MaxTokenAge <= 0 || p.MaxTokenAge > maxGitHubOIDCAge || p.MaxTokenLifetime <= 0 || p.MaxTokenLifetime > maxGitHubOIDCLifetime {
		return false
	}
	repositoryParts := strings.Split(p.Repository, "/")
	if len(repositoryParts) != 2 || repositoryParts[0] != p.RepositoryOwner || !component.MatchString(repositoryParts[1]) {
		return false
	}
	immutableSubject := "repo:" + p.RepositoryOwner + "@" + p.RepositoryOwnerID + "/" + repositoryParts[1] + "@" + p.RepositoryID + ":environment:" + p.Environment
	if p.Subject != immutableSubject || !validGitHubOIDCWorkflowRef(p.WorkflowRef, p.Repository, p.Ref) || !validGitHubOIDCWorkflowRef(p.JobWorkflowRef, p.Repository, p.JobWorkflowSHA) {
		return false
	}
	return true
}

func (identity githubOIDCIdentity) matches(policy githubOIDCPolicy, now time.Time) bool {
	if identity.Issuer != githubActionsOIDCIssuer || identity.Audience != policy.Audience || identity.Subject != policy.Subject ||
		identity.RepositoryOwner != policy.RepositoryOwner || identity.RepositoryOwnerID != policy.RepositoryOwnerID ||
		identity.Repository != policy.Repository || identity.RepositoryID != policy.RepositoryID || identity.RepositoryVisibility != policy.RepositoryVisibility ||
		identity.EventName != policy.EventName || identity.Ref != policy.Ref || identity.SHA != policy.SHA ||
		identity.WorkflowRef != policy.WorkflowRef || identity.WorkflowSHA != policy.WorkflowSHA ||
		identity.JobWorkflowRef != policy.JobWorkflowRef || identity.JobWorkflowSHA != policy.JobWorkflowSHA ||
		identity.ActorID != policy.ActorID || identity.RunID != policy.RunID || identity.RunAttempt != policy.RunAttempt ||
		identity.Environment != policy.Environment || identity.RunnerEnvironment != policy.RunnerEnvironment || !validOIDCString(identity.TokenID, 256) {
		return false
	}
	issued, notBefore, expires := identity.IssuedAt.Unix(), identity.NotBefore.Unix(), identity.ExpiresAt.Unix()
	if issued < 0 || notBefore < 0 || expires <= issued || notBefore > expires || !identity.ExpiresAt.After(now) || identity.IssuedAt.After(now.Add(githubOIDCClockSkew)) {
		return false
	}
	if identity.IssuedAt.Before(now.Add(-policy.MaxTokenAge-githubOIDCClockSkew)) || identity.ExpiresAt.Sub(identity.IssuedAt) > policy.MaxTokenLifetime || identity.NotBefore.After(now.Add(githubOIDCClockSkew)) {
		return false
	}
	return true
}

func validGitHubOIDCWorkflowRef(value, repository, suffix string) bool {
	prefix := repository + "/"
	if !strings.HasPrefix(value, prefix) {
		return false
	}
	rest := strings.TrimPrefix(value, prefix)
	separator := strings.LastIndexByte(rest, '@')
	if separator < 0 || rest[separator+1:] != suffix || !workflowPath.MatchString(rest[:separator]) {
		return false
	}
	return true
}

func validOIDCString(value string, max int) bool {
	if value == "" || len(value) > max {
		return false
	}
	for _, r := range value {
		if unicode.IsControl(r) || unicode.IsSpace(r) {
			return false
		}
	}
	return true
}

func validOIDCPositiveDecimal(value string) bool {
	parsed, err := strconv.ParseInt(value, 10, 64)
	return err == nil && parsed > 0 && strconv.FormatInt(parsed, 10) == value
}

func handoffValidBranchRef(value string) bool {
	return strings.HasPrefix(value, "refs/heads/") && value != "refs/heads/" && handoff.ValidWorkflowRef(value)
}
