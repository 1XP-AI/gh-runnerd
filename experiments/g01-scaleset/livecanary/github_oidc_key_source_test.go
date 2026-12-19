package livecanary

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"io"
	"net/http"
	"testing"
	"time"
)

func TestFetchGitHubActionsOIDCVerificationKeysUsesFixedTLSURLs(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal("generate synthetic OIDC signing key:", err)
	}
	metadata := `{"issuer":"` + githubActionsOIDCIssuer + `","jwks_uri":"` + githubActionsOIDCJWKSURL + `"}`
	transport := &scriptedOIDCHTTPTransport{responses: map[string]*http.Response{
		githubActionsOIDCDiscoveryURL: oidcHTTPResponse(http.StatusOK, "application/json", []byte(metadata)),
		githubActionsOIDCJWKSURL:      oidcHTTPResponse(http.StatusOK, "application/json", encodeGitHubOIDCJWKSet(t, githubOIDCJWKFixture(key, "fixture-key"))),
	}}

	keys, err := fetchGitHubActionsOIDCVerificationKeysWithTransport(context.Background(), transport)
	if err != nil || len(keys) != 1 || keys["fixture-key"] == nil {
		t.Fatalf("fetch GitHub OIDC verification keys: keys=%v err=%v", keys, err)
	}
	if len(transport.requests) != 2 || transport.requests[0].URL.String() != githubActionsOIDCDiscoveryURL || transport.requests[1].URL.String() != githubActionsOIDCJWKSURL {
		t.Fatalf("requested URLs = %v, want only the fixed discovery and JWKS URLs", transport.requestURLs())
	}
	for _, request := range transport.requests {
		if request.Method != http.MethodGet || request.URL.Scheme != "https" || request.URL.Host != "token.actions.githubusercontent.com" || request.Header.Get("Authorization") != "" {
			t.Fatalf("unexpected OIDC key request: method=%q url=%q authorization=%t", request.Method, request.URL, request.Header.Get("Authorization") != "")
		}
	}
	now := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	policy := testGitHubOIDCPolicy()
	token := signGitHubOIDCToken(t, key, `{"alg":"RS256","typ":"JWT","kid":"fixture-key"}`, testGitHubOIDCClaims(policy, now))
	identity, err := verifyGitHubActionsOIDCIdentity(token, keys, policy, now)
	if err != nil || identity.TokenID != "fixture-jti" {
		t.Fatalf("verify identity using fetched issuer keys: identity=%+v err=%v", identity, err)
	}
}

func TestFetchGitHubActionsOIDCVerificationKeysRejectsUntrustedResponses(t *testing.T) {
	validMetadata := `{"issuer":"` + githubActionsOIDCIssuer + `","jwks_uri":"` + githubActionsOIDCJWKSURL + `"}`
	attackerMetadata := `{"issuer":"` + githubActionsOIDCIssuer + `","jwks_uri":"https://attacker.invalid/keys"}`
	duplicateMetadata := `{"issuer":"` + githubActionsOIDCIssuer + `","ISSUER":"` + githubActionsOIDCIssuer + `","jwks_uri":"` + githubActionsOIDCJWKSURL + `"}`

	for _, tc := range []struct {
		name      string
		metadata  *http.Response
		jwks      *http.Response
		wantCalls int
	}{
		{name: "issuer mismatch", metadata: oidcHTTPResponse(http.StatusOK, "application/json", []byte(`{"issuer":"https://attacker.invalid","jwks_uri":"`+githubActionsOIDCJWKSURL+`"}`)), wantCalls: 1},
		{name: "untrusted JWKS URI", metadata: oidcHTTPResponse(http.StatusOK, "application/json", []byte(attackerMetadata)), wantCalls: 1},
		{name: "duplicate metadata member", metadata: oidcHTTPResponse(http.StatusOK, "application/json", []byte(duplicateMetadata)), wantCalls: 1},
		{name: "metadata redirect", metadata: oidcHTTPResponse(http.StatusFound, "application/json", []byte(validMetadata)), wantCalls: 1},
		{name: "metadata status", metadata: oidcHTTPResponse(http.StatusServiceUnavailable, "application/json", []byte(validMetadata)), wantCalls: 1},
		{name: "metadata media type", metadata: oidcHTTPResponse(http.StatusOK, "text/plain", []byte(validMetadata)), wantCalls: 1},
		{name: "oversized metadata", metadata: oidcHTTPResponse(http.StatusOK, "application/json", bytes.Repeat([]byte(" "), maxGitHubActionsOIDCDiscoveryBytes+1)), wantCalls: 1},
		{name: "JWKS redirect", metadata: oidcHTTPResponse(http.StatusOK, "application/json", []byte(validMetadata)), jwks: oidcHTTPResponse(http.StatusFound, "application/json", []byte(`{}`)), wantCalls: 2},
		{name: "JWKS status", metadata: oidcHTTPResponse(http.StatusOK, "application/json", []byte(validMetadata)), jwks: oidcHTTPResponse(http.StatusForbidden, "application/json", []byte(`{}`)), wantCalls: 2},
		{name: "JWKS media type", metadata: oidcHTTPResponse(http.StatusOK, "application/json", []byte(validMetadata)), jwks: oidcHTTPResponse(http.StatusOK, "text/plain", []byte(`{"keys":[]}`)), wantCalls: 2},
		{name: "malformed JWKS", metadata: oidcHTTPResponse(http.StatusOK, "application/json", []byte(validMetadata)), jwks: oidcHTTPResponse(http.StatusOK, "application/json", []byte(`{"keys":[]}`)), wantCalls: 2},
		{name: "oversized JWKS", metadata: oidcHTTPResponse(http.StatusOK, "application/json", []byte(validMetadata)), jwks: oidcHTTPResponse(http.StatusOK, "application/json", bytes.Repeat([]byte(" "), maxGitHubActionsOIDCJWKSBytes+1)), wantCalls: 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			transport := &scriptedOIDCHTTPTransport{responses: map[string]*http.Response{githubActionsOIDCDiscoveryURL: tc.metadata}}
			if tc.jwks != nil {
				transport.responses[githubActionsOIDCJWKSURL] = tc.jwks
			}
			if _, err := fetchGitHubActionsOIDCVerificationKeysWithTransport(context.Background(), transport); err == nil {
				t.Fatal("accepted untrusted or invalid OIDC key response")
			}
			if len(transport.requests) != tc.wantCalls {
				t.Fatalf("request count = %d, want %d", len(transport.requests), tc.wantCalls)
			}
			for _, request := range transport.requests {
				if request.URL.String() == "https://attacker.invalid/keys" {
					t.Fatal("followed untrusted JWKS URI from discovery metadata")
				}
			}
		})
	}
}

func TestFetchGitHubActionsOIDCVerificationKeysRejectsCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	transport := &scriptedOIDCHTTPTransport{responses: map[string]*http.Response{}}
	if _, err := fetchGitHubActionsOIDCVerificationKeysWithTransport(ctx, transport); err == nil {
		t.Fatal("accepted canceled key fetch")
	}
	if len(transport.requests) != 0 {
		t.Fatalf("issued %d requests for canceled context", len(transport.requests))
	}
}

func TestFetchGitHubActionsOIDCVerificationKeysRejectsContextCanceledWhileReadingJWKS(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal("generate synthetic OIDC signing key:", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	metadata := `{"issuer":"` + githubActionsOIDCIssuer + `","jwks_uri":"` + githubActionsOIDCJWKSURL + `"}`
	jwks := encodeGitHubOIDCJWKSet(t, githubOIDCJWKFixture(key, "fixture-key"))
	transport := &scriptedOIDCHTTPTransport{responses: map[string]*http.Response{
		githubActionsOIDCDiscoveryURL: oidcHTTPResponse(http.StatusOK, "application/json", []byte(metadata)),
		githubActionsOIDCJWKSURL: {
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       &cancelOnReadBody{ReadCloser: io.NopCloser(bytes.NewReader(jwks)), cancel: cancel},
		},
	}}
	if _, err := fetchGitHubActionsOIDCVerificationKeysWithTransport(ctx, transport); err == nil {
		t.Fatal("accepted JWKS after request context was canceled during the body read")
	}
	if len(transport.requests) != 2 {
		t.Fatalf("request count = %d, want discovery and one JWKS request", len(transport.requests))
	}
}

type scriptedOIDCHTTPTransport struct {
	responses map[string]*http.Response
	requests  []*http.Request
}

type cancelOnReadBody struct {
	io.ReadCloser
	cancel context.CancelFunc
}

func (body *cancelOnReadBody) Read(buffer []byte) (int, error) {
	body.cancel()
	return body.ReadCloser.Read(buffer)
}

func (transport *scriptedOIDCHTTPTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	transport.requests = append(transport.requests, request)
	response := transport.responses[request.URL.String()]
	if response == nil {
		return nil, io.EOF
	}
	return response, nil
}

func (transport *scriptedOIDCHTTPTransport) requestURLs() []string {
	urls := make([]string, 0, len(transport.requests))
	for _, request := range transport.requests {
		urls = append(urls, request.URL.String())
	}
	return urls
}

func oidcHTTPResponse(status int, contentType string, body []byte) *http.Response {
	return &http.Response{
		StatusCode: status,
		Status:     http.StatusText(status),
		Header:     http.Header{"Content-Type": []string{contentType}},
		Body:       io.NopCloser(bytes.NewReader(body)),
	}
}
