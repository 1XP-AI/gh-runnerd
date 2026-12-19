package livecanary

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestVerifyGitHubActionsOIDCIdentityBindsImmutablePublicCallee(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal("generate synthetic OIDC signing key:", err)
	}
	now := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	policy := testGitHubOIDCPolicy()
	claims := testGitHubOIDCClaims(policy, now)
	token := signGitHubOIDCToken(t, key, `{"alg":"RS256","typ":"JWT","kid":"fixture-key"}`, claims)

	identity, err := verifyGitHubActionsOIDCIdentity(token, map[string]*rsa.PublicKey{"fixture-key": &key.PublicKey}, policy, now)
	if err != nil {
		t.Fatalf("verify exact identity: %v", err)
	}
	if identity.Repository != policy.Repository || identity.RepositoryID != policy.RepositoryID || identity.RunID != policy.RunID || identity.RunAttempt != "1" || identity.WorkflowSHA != policy.WorkflowSHA || identity.JobWorkflowSHA != policy.JobWorkflowSHA || identity.TokenID != "fixture-jti" {
		t.Fatalf("verified identity lost bound fields: %+v", identity)
	}
	claims["aud"] = []string{policy.Audience}
	token = signGitHubOIDCToken(t, key, `{"alg":"RS256","typ":"JWT","kid":"fixture-key"}`, claims)
	if _, err := verifyGitHubActionsOIDCIdentity(token, map[string]*rsa.PublicKey{"fixture-key": &key.PublicKey}, policy, now); err != nil {
		t.Fatalf("verify exact single-entry audience array: %v", err)
	}
}

func TestVerifyGitHubActionsOIDCIdentityRejectsMismatchedAuthorityClaims(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal("generate synthetic OIDC signing key:", err)
	}
	now := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	policy := testGitHubOIDCPolicy()
	base := testGitHubOIDCClaims(policy, now)

	for _, tc := range []struct {
		name  string
		claim string
		value any
	}{
		{name: "issuer", claim: "iss", value: "https://attacker.invalid"},
		{name: "audience", claim: "aud", value: "another-audience"},
		{name: "multiple audiences", claim: "aud", value: []string{policy.Audience, "another-audience"}},
		{name: "subject", claim: "sub", value: "repo:1XP-AI/gh-runnerd-public-canary:environment:g01-public-canary-approval"},
		{name: "repository", claim: "repository", value: "1XP-AI/other"},
		{name: "repository id", claim: "repository_id", value: "999"},
		{name: "owner id", claim: "repository_owner_id", value: "998"},
		{name: "visibility", claim: "repository_visibility", value: "private"},
		{name: "event", claim: "event_name", value: "pull_request_target"},
		{name: "ref", claim: "ref", value: "refs/heads/attacker"},
		{name: "run sha", claim: "sha", value: strings.Repeat("d", 40)},
		{name: "caller workflow ref", claim: "workflow_ref", value: "1XP-AI/gh-runnerd-public-canary/.github/workflows/other.yml@refs/heads/main"},
		{name: "caller workflow sha", claim: "workflow_sha", value: strings.Repeat("d", 40)},
		{name: "callee workflow ref", claim: "job_workflow_ref", value: "1XP-AI/gh-runnerd-public-canary/.github/workflows/canary-public-runner.yml@refs/heads/main"},
		{name: "callee workflow sha", claim: "job_workflow_sha", value: strings.Repeat("d", 40)},
		{name: "actor", claim: "actor_id", value: "998"},
		{name: "run id", claim: "run_id", value: "70002"},
		{name: "attempt", claim: "run_attempt", value: "2"},
		{name: "environment", claim: "environment", value: "other"},
		{name: "runner environment", claim: "runner_environment", value: "github-hosted"},
		{name: "missing token id", claim: "jti", value: ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			claims := cloneGitHubOIDCClaims(t, base)
			claims[tc.claim] = tc.value
			token := signGitHubOIDCToken(t, key, `{"alg":"RS256","typ":"JWT","kid":"fixture-key"}`, claims)
			if _, err := verifyGitHubActionsOIDCIdentity(token, map[string]*rsa.PublicKey{"fixture-key": &key.PublicKey}, policy, now); err == nil {
				t.Fatalf("accepted mismatched %s claim", tc.claim)
			}
		})
	}
}

func TestVerifyGitHubActionsOIDCIdentityRejectsInvalidSignatureAndJOSEHeader(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal("generate synthetic OIDC signing key:", err)
	}
	now := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	policy := testGitHubOIDCPolicy()
	claims := testGitHubOIDCClaims(policy, now)
	good := signGitHubOIDCToken(t, key, `{"alg":"RS256","typ":"JWT","kid":"fixture-key"}`, claims)
	parts := strings.Split(good, ".")
	parts[1] = "A" + parts[1][1:]
	badPayloadSignature := strings.Join(parts, ".")

	for _, tc := range []struct {
		name  string
		token string
		keys  map[string]*rsa.PublicKey
	}{
		{name: "signature", token: badPayloadSignature, keys: map[string]*rsa.PublicKey{"fixture-key": &key.PublicKey}},
		{name: "unknown key id", token: signGitHubOIDCToken(t, key, `{"alg":"RS256","typ":"JWT","kid":"other-key"}`, claims), keys: map[string]*rsa.PublicKey{"fixture-key": &key.PublicKey}},
		{name: "wrong key for id", token: good, keys: map[string]*rsa.PublicKey{"fixture-key": &mustGenerateOIDCKey(t).PublicKey}},
		{name: "algorithm confusion", token: signGitHubOIDCToken(t, key, `{"alg":"HS256","typ":"JWT","kid":"fixture-key"}`, claims), keys: map[string]*rsa.PublicKey{"fixture-key": &key.PublicKey}},
		{name: "missing type", token: signGitHubOIDCToken(t, key, `{"alg":"RS256","kid":"fixture-key"}`, claims), keys: map[string]*rsa.PublicKey{"fixture-key": &key.PublicKey}},
		{name: "case aliased header", token: signGitHubOIDCToken(t, key, `{"ALG":"RS256","typ":"JWT","kid":"fixture-key"}`, claims), keys: map[string]*rsa.PublicKey{"fixture-key": &key.PublicKey}},
		{name: "unsupported critical header", token: signGitHubOIDCToken(t, key, `{"alg":"RS256","typ":"JWT","kid":"fixture-key","crit":["b64"]}`, claims), keys: map[string]*rsa.PublicKey{"fixture-key": &key.PublicKey}},
		{name: "remote key reference", token: signGitHubOIDCToken(t, key, `{"alg":"RS256","typ":"JWT","kid":"fixture-key","jku":"https://attacker.invalid/keys"}`, claims), keys: map[string]*rsa.PublicKey{"fixture-key": &key.PublicKey}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := verifyGitHubActionsOIDCIdentity(tc.token, tc.keys, policy, now); err == nil {
				t.Fatal("accepted invalid signature or JOSE header")
			}
		})
	}
}

func TestVerifyGitHubActionsOIDCIdentityEnforcesFreshnessAndShape(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal("generate synthetic OIDC signing key:", err)
	}
	now := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	policy := testGitHubOIDCPolicy()
	base := testGitHubOIDCClaims(policy, now)
	cases := []struct {
		name   string
		mutate func(map[string]any)
	}{
		{name: "expired", mutate: func(c map[string]any) { c["exp"] = now.Unix() }},
		{name: "future not before", mutate: func(c map[string]any) { c["nbf"] = now.Add(time.Minute).Unix() }},
		{name: "future issued at", mutate: func(c map[string]any) { c["iat"] = now.Add(time.Minute).Unix() }},
		{name: "stale issued at", mutate: func(c map[string]any) { c["iat"] = now.Add(-policy.MaxTokenAge - time.Minute).Unix() }},
		{name: "excessive token lifetime", mutate: func(c map[string]any) { c["exp"] = now.Add(policy.MaxTokenLifetime + time.Minute).Unix() }},
		{name: "missing claim", mutate: func(c map[string]any) { delete(c, "job_workflow_sha") }},
		{name: "fractional timestamp", mutate: func(c map[string]any) { c["iat"] = float64(now.Unix()) + 0.5 }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			claims := cloneGitHubOIDCClaims(t, base)
			tc.mutate(claims)
			token := signGitHubOIDCToken(t, key, `{"alg":"RS256","typ":"JWT","kid":"fixture-key"}`, claims)
			if _, err := verifyGitHubActionsOIDCIdentity(token, map[string]*rsa.PublicKey{"fixture-key": &key.PublicKey}, policy, now); err == nil {
				t.Fatal("accepted invalid timestamp or missing claim")
			}
		})
	}

	invalidPolicies := []struct {
		name   string
		mutate func(*githubOIDCPolicy)
	}{
		{name: "no audience", mutate: func(p *githubOIDCPolicy) { p.Audience = "" }},
		{name: "not immutable subject", mutate: func(p *githubOIDCPolicy) {
			p.Subject = "repo:1XP-AI/gh-runnerd-public-canary:environment:g01-public-canary-approval"
		}},
		{name: "caller workflow and run SHA differ", mutate: func(p *githubOIDCPolicy) { p.SHA = strings.Repeat("d", 40) }},
		{name: "not first attempt", mutate: func(p *githubOIDCPolicy) { p.RunAttempt = "2" }},
		{name: "overlong age", mutate: func(p *githubOIDCPolicy) { p.MaxTokenAge = time.Hour }},
	}
	for _, tc := range invalidPolicies {
		t.Run("policy/"+tc.name, func(t *testing.T) {
			badPolicy := policy
			tc.mutate(&badPolicy)
			token := signGitHubOIDCToken(t, key, `{"alg":"RS256","typ":"JWT","kid":"fixture-key"}`, base)
			if _, err := verifyGitHubActionsOIDCIdentity(token, map[string]*rsa.PublicKey{"fixture-key": &key.PublicKey}, badPolicy, now); err == nil {
				t.Fatal("accepted invalid identity policy")
			}
		})
	}
}

func TestVerifyGitHubActionsOIDCIdentityRejectsDuplicateAndNoncanonicalJSON(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal("generate synthetic OIDC signing key:", err)
	}
	now := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	policy := testGitHubOIDCPolicy()
	claims, err := json.Marshal(testGitHubOIDCClaims(policy, now))
	if err != nil {
		t.Fatal("encode claims:", err)
	}
	duplicateClaim := append([]byte(`{"aud":"`+policy.Audience+`",`), claims[1:]...)
	header := []byte(`{"alg":"RS256","typ":"JWT","kid":"fixture-key"}`)
	duplicateHeader := []byte(`{"alg":"RS256","alg":"RS256","typ":"JWT","kid":"fixture-key"}`)
	for _, tc := range []struct {
		name    string
		header  []byte
		payload []byte
	}{
		{name: "duplicate claim", header: header, payload: duplicateClaim},
		{name: "duplicate header", header: duplicateHeader, payload: claims},
	} {
		t.Run(tc.name, func(t *testing.T) {
			token := signGitHubOIDCBytes(t, key, tc.header, tc.payload)
			if _, err := verifyGitHubActionsOIDCIdentity(token, map[string]*rsa.PublicKey{"fixture-key": &key.PublicKey}, policy, now); err == nil {
				t.Fatal("accepted duplicate JSON member")
			}
		})
	}

	good := signGitHubOIDCBytes(t, key, header, claims)
	for _, token := range []string{good + ".extra", "=" + good, good[:len(good)-1] + "="} {
		if _, err := verifyGitHubActionsOIDCIdentity(token, map[string]*rsa.PublicKey{"fixture-key": &key.PublicKey}, policy, now); err == nil {
			t.Fatal("accepted noncompact or noncanonical JWT")
		}
	}
}

func testGitHubOIDCPolicy() githubOIDCPolicy {
	return githubOIDCPolicy{
		Audience:        "gh-runnerd-g01-admission-v1",
		Subject:         "repo:1XP-AI@12345/gh-runnerd-public-canary@67890:environment:g01-public-canary-approval",
		RepositoryOwner: "1XP-AI", RepositoryOwnerID: "12345",
		Repository: "1XP-AI/gh-runnerd-public-canary", RepositoryID: "67890",
		RepositoryVisibility: "public", EventName: "workflow_dispatch",
		Ref: "refs/heads/main", SHA: strings.Repeat("b", 40),
		WorkflowRef:    "1XP-AI/gh-runnerd-public-canary/.github/workflows/canary-public-caller.yml@refs/heads/main",
		WorkflowSHA:    strings.Repeat("b", 40),
		JobWorkflowRef: "1XP-AI/gh-runnerd-public-canary/.github/workflows/canary-public-runner.yml@" + strings.Repeat("c", 40),
		JobWorkflowSHA: strings.Repeat("c", 40),
		ActorID:        "927149", RunID: "70001", RunAttempt: "1",
		Environment: "g01-public-canary-approval", RunnerEnvironment: "self-hosted",
		MaxTokenAge: 2 * time.Minute, MaxTokenLifetime: 10 * time.Minute,
	}
}

func testGitHubOIDCClaims(policy githubOIDCPolicy, now time.Time) map[string]any {
	return map[string]any{
		"iss": "https://token.actions.githubusercontent.com", "aud": policy.Audience,
		"sub": policy.Subject, "repository": policy.Repository,
		"repository_owner": policy.RepositoryOwner, "repository_owner_id": policy.RepositoryOwnerID,
		"repository_id": policy.RepositoryID, "repository_visibility": policy.RepositoryVisibility,
		"event_name": policy.EventName, "ref": policy.Ref, "sha": policy.SHA,
		"workflow_ref": policy.WorkflowRef, "workflow_sha": policy.WorkflowSHA,
		"job_workflow_ref": policy.JobWorkflowRef, "job_workflow_sha": policy.JobWorkflowSHA,
		"actor_id": policy.ActorID, "run_id": policy.RunID, "run_attempt": policy.RunAttempt,
		"environment": policy.Environment, "runner_environment": policy.RunnerEnvironment,
		"jti": "fixture-jti", "iat": now.Add(-20 * time.Second).Unix(),
		"nbf": now.Add(-20 * time.Second).Unix(), "exp": now.Add(4 * time.Minute).Unix(),
	}
}

func cloneGitHubOIDCClaims(t *testing.T, claims map[string]any) map[string]any {
	t.Helper()
	data, err := json.Marshal(claims)
	if err != nil {
		t.Fatal("marshal claims:", err)
	}
	var clone map[string]any
	if err := json.Unmarshal(data, &clone); err != nil {
		t.Fatal("clone claims:", err)
	}
	return clone
}

func signGitHubOIDCToken(t *testing.T, key *rsa.PrivateKey, header string, claims any) string {
	t.Helper()
	payload, err := json.Marshal(claims)
	if err != nil {
		t.Fatal("marshal claims:", err)
	}
	return signGitHubOIDCBytes(t, key, []byte(header), payload)
}

func mustGenerateOIDCKey(t *testing.T) *rsa.PrivateKey {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal("generate second synthetic OIDC signing key:", err)
	}
	return key
}

func signGitHubOIDCBytes(t *testing.T, key *rsa.PrivateKey, header, payload []byte) string {
	t.Helper()
	encodedHeader := base64.RawURLEncoding.EncodeToString(header)
	encodedPayload := base64.RawURLEncoding.EncodeToString(payload)
	input := encodedHeader + "." + encodedPayload
	digest := sha256.Sum256([]byte(input))
	signature, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest[:])
	if err != nil {
		t.Fatal("sign synthetic OIDC token:", err)
	}
	return fmt.Sprintf("%s.%s", input, base64.RawURLEncoding.EncodeToString(signature))
}
