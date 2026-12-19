package livecanary

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"strings"
)

const (
	githubActionsOIDCRequestURLVariable   = "ACTIONS_ID_TOKEN_REQUEST_URL"
	githubActionsOIDCRequestTokenVariable = "ACTIONS_ID_TOKEN_REQUEST_TOKEN"
	maxGitHubOIDCRequestURLBytes          = 4096
	maxGitHubOIDCRequestCapabilityBytes   = 16 << 10
	maxGitHubOIDCTokenResponseBytes       = 40 << 10
)

type githubActionsOIDCRequestCapability struct {
	endpoint   string
	capability string
}

// requestGitHubActionsOIDCToken consumes the request capability that GitHub
// Actions exposes only to jobs granted id-token: write. The capability and JWT
// remain in memory and are never included in errors or diagnostics.
func requestGitHubActionsOIDCToken(ctx context.Context) (string, error) {
	capability, err := readGitHubActionsOIDCRequestCapability()
	if err != nil {
		return "", ErrApproval
	}
	return capability.request(ctx)
}

func readGitHubActionsOIDCRequestCapability() (githubActionsOIDCRequestCapability, error) {
	endpoint, endpointOK := os.LookupEnv(githubActionsOIDCRequestURLVariable)
	capability, capabilityOK := os.LookupEnv(githubActionsOIDCRequestTokenVariable)
	if !endpointOK || !capabilityOK || !validOIDCString(capability, maxGitHubOIDCRequestCapabilityBytes) {
		return githubActionsOIDCRequestCapability{}, ErrApproval
	}
	if _, err := validateGitHubActionsOIDCTokenRequestURL(endpoint); err != nil {
		return githubActionsOIDCRequestCapability{}, ErrApproval
	}
	return githubActionsOIDCRequestCapability{endpoint: endpoint, capability: capability}, nil
}

func (capability githubActionsOIDCRequestCapability) request(ctx context.Context) (string, error) {
	if !validOIDCString(capability.capability, maxGitHubOIDCRequestCapabilityBytes) {
		return "", ErrApproval
	}
	transport := newGitHubOIDCHTTPTransport()
	defer transport.CloseIdleConnections()
	return requestGitHubActionsOIDCTokenWithTransport(ctx, capability.endpoint, capability.capability, transport)
}

func requestGitHubActionsOIDCTokenWithTransport(ctx context.Context, endpoint, capability string, transport http.RoundTripper) (string, error) {
	if ctx == nil || transport == nil || !validOIDCString(capability, maxGitHubOIDCRequestCapabilityBytes) {
		return "", ErrApproval
	}
	parsed, err := validateGitHubActionsOIDCTokenRequestURL(endpoint)
	if err != nil {
		return "", ErrApproval
	}
	query, err := url.ParseQuery(parsed.RawQuery)
	if err != nil {
		return "", ErrApproval
	}
	for name := range query {
		if strings.EqualFold(name, "audience") {
			return "", ErrApproval
		}
	}
	query.Set("audience", githubOIDCAdmissionAudience)
	parsed.RawQuery = query.Encode()
	if ctx.Err() != nil {
		return "", ErrApproval
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, parsed.String(), nil)
	if err != nil {
		return "", ErrApproval
	}
	request.Header.Set("Authorization", "Bearer "+capability)
	request.Header.Set("Accept", "application/json")
	client := &http.Client{
		Transport: transport,
		Timeout:   githubActionsOIDCKeyFetchTimeout,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	response, err := client.Do(request)
	if err != nil || response == nil || response.Body == nil {
		return "", ErrApproval
	}
	defer response.Body.Close()
	if ctx.Err() != nil || response.StatusCode != http.StatusOK {
		return "", ErrApproval
	}
	mediaType, _, err := mime.ParseMediaType(response.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		return "", ErrApproval
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, maxGitHubOIDCTokenResponseBytes+1))
	if ctx.Err() != nil || err != nil || len(body) == 0 || len(body) > maxGitHubOIDCTokenResponseBytes || !uniqueKeys(json.NewDecoder(bytes.NewReader(body))) {
		return "", ErrApproval
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	var tokenResponse struct {
		Value json.RawMessage `json:"value"`
	}
	if decoder.Decode(&tokenResponse) != nil {
		return "", ErrApproval
	}
	var trailing any
	if decoder.Decode(&trailing) != io.EOF {
		return "", ErrApproval
	}
	token, err := decodeGitHubOIDCStringClaim(tokenResponse.Value, maxGitHubOIDCTokenBytes)
	if err != nil || !validGitHubOIDCCompactToken(token) {
		return "", ErrApproval
	}
	return token, nil
}

func validateGitHubActionsOIDCTokenRequestURL(raw string) (*url.URL, error) {
	if len(raw) == 0 || len(raw) > maxGitHubOIDCRequestURLBytes {
		return nil, ErrApproval
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme != "https" || parsed.Opaque != "" || parsed.User != nil || parsed.Hostname() == "" || parsed.Port() != "" || parsed.Path == "" || parsed.Path == "/" || parsed.Fragment != "" || parsed.RawFragment != "" {
		return nil, ErrApproval
	}
	host := strings.ToLower(parsed.Hostname())
	if !strings.HasPrefix(host, "pipelines") || !strings.HasSuffix(host, ".actions.githubusercontent.com") || strings.Count(host, ".") != 3 {
		return nil, ErrApproval
	}
	if _, err := url.ParseQuery(parsed.RawQuery); err != nil {
		return nil, ErrApproval
	}
	return parsed, nil
}

func validGitHubOIDCCompactToken(token string) bool {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return false
	}
	for _, part := range parts {
		if _, ok := decodeGitHubOIDCPart(part, maxGitHubOIDCPartBytes); !ok {
			return false
		}
	}
	return true
}
