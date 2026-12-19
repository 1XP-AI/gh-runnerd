package livecanary

import (
	"bytes"
	"context"
	"crypto/rsa"
	"crypto/tls"
	"encoding/json"
	"io"
	"mime"
	"net"
	"net/http"
	"strings"
	"time"
)

const (
	githubActionsOIDCDiscoveryURL      = githubActionsOIDCIssuer + "/.well-known/openid-configuration"
	githubActionsOIDCJWKSURL           = githubActionsOIDCIssuer + "/.well-known/jwks"
	maxGitHubActionsOIDCDiscoveryBytes = 16 << 10
	githubActionsOIDCKeyFetchTimeout   = 5 * time.Second
)

// fetchGitHubActionsOIDCVerificationKeys refreshes the issuer metadata and
// signing keys for each admission. It uses fixed HTTPS endpoints and the
// system certificate roots; redirects and stale key fallback are rejected.
func fetchGitHubActionsOIDCVerificationKeys(ctx context.Context) (map[string]*rsa.PublicKey, error) {
	transport := newGitHubOIDCHTTPTransport()
	defer transport.CloseIdleConnections()
	return fetchGitHubActionsOIDCVerificationKeysWithTransport(ctx, transport)
}

func newGitHubOIDCHTTPTransport() *http.Transport {
	transport := &http.Transport{
		Proxy:                  http.ProxyFromEnvironment,
		DialContext:            (&net.Dialer{Timeout: 2 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
		TLSClientConfig:        &tls.Config{MinVersion: tls.VersionTLS12},
		TLSHandshakeTimeout:    2 * time.Second,
		ResponseHeaderTimeout:  2 * time.Second,
		MaxResponseHeaderBytes: 8 << 10,
		MaxIdleConns:           2,
		MaxIdleConnsPerHost:    1,
		MaxConnsPerHost:        2,
		IdleConnTimeout:        30 * time.Second,
	}
	return transport
}

func fetchGitHubActionsOIDCVerificationKeysWithTransport(ctx context.Context, transport http.RoundTripper) (map[string]*rsa.PublicKey, error) {
	if ctx == nil || transport == nil {
		return nil, ErrApproval
	}
	client := &http.Client{
		Transport: transport,
		Timeout:   githubActionsOIDCKeyFetchTimeout,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	metadata, err := getGitHubOIDCJSON(ctx, client, githubActionsOIDCDiscoveryURL, "application/json", maxGitHubActionsOIDCDiscoveryBytes)
	if err != nil {
		return nil, ErrApproval
	}
	issuer, jwksURI, err := parseGitHubActionsOIDCDiscovery(metadata)
	if err != nil || issuer != githubActionsOIDCIssuer || jwksURI != githubActionsOIDCJWKSURL {
		return nil, ErrApproval
	}
	jwks, err := getGitHubOIDCJSON(ctx, client, githubActionsOIDCJWKSURL, "application/jwk-set+json, application/json", maxGitHubActionsOIDCJWKSBytes)
	if err != nil {
		return nil, ErrApproval
	}
	keys, err := parseGitHubActionsOIDCJWKS(jwks)
	if err != nil {
		return nil, ErrApproval
	}
	return keys, nil
}

func getGitHubOIDCJSON(ctx context.Context, client *http.Client, endpoint, acceptedMediaTypes string, maxBytes int) ([]byte, error) {
	if ctx.Err() != nil {
		return nil, ErrApproval
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, ErrApproval
	}
	request.Header.Set("Accept", acceptedMediaTypes)
	response, err := client.Do(request)
	if err != nil || response == nil || response.Body == nil {
		return nil, ErrApproval
	}
	defer response.Body.Close()
	if ctx.Err() != nil || response.StatusCode != http.StatusOK {
		return nil, ErrApproval
	}
	mediaType, _, err := mime.ParseMediaType(response.Header.Get("Content-Type"))
	if err != nil || !acceptedOIDCMediaType(acceptedMediaTypes, mediaType) {
		return nil, ErrApproval
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, int64(maxBytes)+1))
	if ctx.Err() != nil || err != nil || len(body) == 0 || len(body) > maxBytes {
		return nil, ErrApproval
	}
	return body, nil
}

func acceptedOIDCMediaType(accepted, actual string) bool {
	for _, candidate := range strings.Split(accepted, ",") {
		if strings.TrimSpace(candidate) == actual {
			return true
		}
	}
	return false
}

func parseGitHubActionsOIDCDiscovery(data []byte) (string, string, error) {
	if len(data) == 0 || len(data) > maxGitHubActionsOIDCDiscoveryBytes || !uniqueKeys(json.NewDecoder(bytes.NewReader(data))) {
		return "", "", ErrApproval
	}
	var metadata struct {
		Issuer  json.RawMessage `json:"issuer"`
		JWKSURI json.RawMessage `json:"jwks_uri"`
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	if decoder.Decode(&metadata) != nil {
		return "", "", ErrApproval
	}
	var trailing any
	if decoder.Decode(&trailing) != io.EOF {
		return "", "", ErrApproval
	}
	issuer, errIssuer := decodeGitHubOIDCStringClaim(metadata.Issuer, 512)
	jwksURI, errJWKS := decodeGitHubOIDCStringClaim(metadata.JWKSURI, 1024)
	if errIssuer != nil || errJWKS != nil {
		return "", "", ErrApproval
	}
	return issuer, jwksURI, nil
}
