package livecanary

import (
	"bytes"
	"context"
	"net/http"
	"strings"
	"testing"
)

const syntheticGitHubOIDCToken = "eyJhbGciOiJSUzI1NiJ9.eyJzdWIiOiJ4In0.c2lnbmF0dXJl"

func TestReadGitHubActionsOIDCRequestCapabilityValidatesJobEnvironment(t *testing.T) {
	const endpoint = "https://pipelines.actions.githubusercontent.com/tenant/run/_apis/oidc/token"
	t.Setenv(githubActionsOIDCRequestURLVariable, endpoint)
	t.Setenv(githubActionsOIDCRequestTokenVariable, "synthetic-job-capability")

	capability, err := readGitHubActionsOIDCRequestCapability()
	if err != nil || capability.endpoint != endpoint || capability.capability != "synthetic-job-capability" {
		t.Fatalf("read valid synthetic job capability: endpoint=%q capabilityPresent=%t err=%v", capability.endpoint, capability.capability != "", err)
	}

	for name, values := range map[string][2]string{
		"missing endpoint":     {"", "synthetic-job-capability"},
		"missing capability":   {endpoint, ""},
		"untrusted endpoint":   {"https://attacker.invalid/oidc", "synthetic-job-capability"},
		"oversized capability": {endpoint, strings.Repeat("x", maxGitHubOIDCRequestCapabilityBytes+1)},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv(githubActionsOIDCRequestURLVariable, values[0])
			t.Setenv(githubActionsOIDCRequestTokenVariable, values[1])
			got, err := readGitHubActionsOIDCRequestCapability()
			if err == nil || got.endpoint != "" || got.capability != "" {
				t.Fatalf("accepted invalid job capability: endpoint=%q capabilityPresent=%t err=%v", got.endpoint, got.capability != "", err)
			}
		})
	}
}

func TestRequestGitHubActionsOIDCTokenAddsFixedAudienceWithoutLoggingCapability(t *testing.T) {
	endpoint := "https://pipelinesghubeus13.actions.githubusercontent.com/tenant/run/_apis/oidc/token?api-version=2.0"
	requestCapability := "synthetic-actions-request-capability"
	transport := &scriptedOIDCHTTPTransport{responses: map[string]*http.Response{
		endpoint + "&audience=" + githubOIDCAdmissionAudience: oidcHTTPResponse(http.StatusOK, "application/json", []byte(`{"value":"`+syntheticGitHubOIDCToken+`"}`)),
	}}

	token, err := requestGitHubActionsOIDCTokenWithTransport(context.Background(), endpoint, requestCapability, transport)
	if err != nil || token != syntheticGitHubOIDCToken {
		t.Fatalf("request OIDC token: tokenReturned=%t err=%v", token != "", err)
	}
	if len(transport.requests) != 1 {
		t.Fatalf("request count = %d, want one token request", len(transport.requests))
	}
	request := transport.requests[0]
	if request.Method != http.MethodGet || request.URL.Scheme != "https" || request.URL.Host != "pipelinesghubeus13.actions.githubusercontent.com" || request.URL.Path != "/tenant/run/_apis/oidc/token" {
		t.Fatalf("unexpected OIDC token request target: method=%q url=%q", request.Method, request.URL)
	}
	query := request.URL.Query()
	if query.Get("api-version") != "2.0" || query.Get("audience") != githubOIDCAdmissionAudience || len(query["audience"]) != 1 {
		t.Fatalf("token request query = %v", query)
	}
	if request.Header.Get("Authorization") != "Bearer "+requestCapability || !strings.Contains(request.Header.Get("Accept"), "application/json") {
		t.Fatalf("token request headers missing expected auth/media type; authPresent=%t accept=%q", request.Header.Get("Authorization") != "", request.Header.Get("Accept"))
	}
}

func TestRequestGitHubActionsOIDCTokenRejectsUntrustedRequestURLs(t *testing.T) {
	for _, endpoint := range []string{
		"",
		"http://pipelines.actions.githubusercontent.com/run",
		"https://evil.actions.githubusercontent.com/run",
		"https://pipelines.actions.githubusercontent.com.evil.test/run",
		"https://pipelines.attacker.actions.githubusercontent.com/run",
		"https://pipelines.actions.githubusercontent.com:443/run",
		"https://user@pipelines.actions.githubusercontent.com/run",
		"https://pipelines.actions.githubusercontent.com/run#fragment",
		"https://pipelines.actions.githubusercontent.com/run?audience=attacker",
		"https://pipelines.actions.githubusercontent.com/run?Audience=attacker",
		"https://pipelines.actions.githubusercontent.com/run?bad=%zz",
	} {
		t.Run(endpoint, func(t *testing.T) {
			transport := &scriptedOIDCHTTPTransport{responses: map[string]*http.Response{}}
			if _, err := requestGitHubActionsOIDCTokenWithTransport(context.Background(), endpoint, "synthetic-capability", transport); err == nil {
				t.Fatal("accepted untrusted or ambiguous OIDC request URL")
			}
			if len(transport.requests) != 0 {
				t.Fatalf("issued %d requests to rejected URL", len(transport.requests))
			}
		})
	}
}

func TestRequestGitHubActionsOIDCTokenRejectsInvalidCapabilityAndResponse(t *testing.T) {
	validEndpoint := "https://pipelines.actions.githubusercontent.com/run"
	for _, tc := range []struct {
		name       string
		capability string
		status     int
		mediaType  string
		body       []byte
	}{
		{name: "empty capability", capability: "", status: http.StatusOK, mediaType: "application/json", body: []byte(`{"value":"` + syntheticGitHubOIDCToken + `"}`)},
		{name: "response status", capability: "synthetic-capability", status: http.StatusUnauthorized, mediaType: "application/json", body: []byte(`{"value":"` + syntheticGitHubOIDCToken + `"}`)},
		{name: "redirect", capability: "synthetic-capability", status: http.StatusFound, mediaType: "application/json", body: []byte(`{"value":"` + syntheticGitHubOIDCToken + `"}`)},
		{name: "media type", capability: "synthetic-capability", status: http.StatusOK, mediaType: "text/plain", body: []byte(`{"value":"` + syntheticGitHubOIDCToken + `"}`)},
		{name: "oversized response", capability: "synthetic-capability", status: http.StatusOK, mediaType: "application/json", body: bytes.Repeat([]byte(" "), maxGitHubOIDCTokenResponseBytes+1)},
		{name: "missing value", capability: "synthetic-capability", status: http.StatusOK, mediaType: "application/json", body: []byte(`{"count":0}`)},
		{name: "duplicate value", capability: "synthetic-capability", status: http.StatusOK, mediaType: "application/json", body: []byte(`{"value":"` + syntheticGitHubOIDCToken + `","value":"` + syntheticGitHubOIDCToken + `"}`)},
		{name: "trailing JSON", capability: "synthetic-capability", status: http.StatusOK, mediaType: "application/json", body: []byte(`{"value":"` + syntheticGitHubOIDCToken + `"} {}`)},
		{name: "invalid compact token", capability: "synthetic-capability", status: http.StatusOK, mediaType: "application/json", body: []byte(`{"value":"not-a-token"}`)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			transport := &scriptedOIDCHTTPTransport{responses: map[string]*http.Response{
				validEndpoint + "?audience=" + githubOIDCAdmissionAudience: oidcHTTPResponse(tc.status, tc.mediaType, tc.body),
			}}
			if _, err := requestGitHubActionsOIDCTokenWithTransport(context.Background(), validEndpoint, tc.capability, transport); err == nil {
				t.Fatal("accepted invalid capability or token response")
			}
		})
	}
}

func TestRequestGitHubActionsOIDCTokenRejectsCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	transport := &scriptedOIDCHTTPTransport{responses: map[string]*http.Response{}}
	if _, err := requestGitHubActionsOIDCTokenWithTransport(ctx, "https://pipelines.actions.githubusercontent.com/run", "synthetic-capability", transport); err == nil {
		t.Fatal("accepted canceled OIDC token request")
	}
	if len(transport.requests) != 0 {
		t.Fatalf("issued %d requests for canceled context", len(transport.requests))
	}
}

func TestValidateGitHubActionsOIDCTokenRequestURL(t *testing.T) {
	endpoint := "https://pipelines.actions.githubusercontent.com/run?api-version=2.0"
	parsed, err := validateGitHubActionsOIDCTokenRequestURL(endpoint)
	if err != nil {
		t.Fatalf("validate runner OIDC endpoint: %v", err)
	}
	query := parsed.Query()
	query.Set("audience", githubOIDCAdmissionAudience)
	parsed.RawQuery = query.Encode()
	if got := parsed.Query().Get("audience"); got != githubOIDCAdmissionAudience {
		t.Fatalf("fixed audience = %q", got)
	}
}
