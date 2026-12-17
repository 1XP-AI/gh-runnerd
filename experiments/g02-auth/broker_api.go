package enrollment

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type brokerAPI struct {
	github         *GitHubAPI
	client         *http.Client
	now            func() time.Time
	provenance     BrokerProvenanceAdapter
	provenanceRoot BrokerProvenanceTrustRoot
	// Injection-only assembly receives the actual held attempt guard.
	provenanceFactory func(func() error) (BrokerProvenanceAdapter, error)
	// Private dependency injection for synthetic tests only; production selects
	// the fixed native account root and exposes no path override.
	admissionDirectory func() (string, error)
	syncDirectory      func(*os.Root) error
}
type brokerTransport struct{ inner http.RoundTripper }

func (t brokerTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.URL.Scheme != "https" || r.URL.Host != "api.github.com" || r.URL.User != nil || r.URL.Fragment != "" || r.Host != "api.github.com" {
		return nil, errBroker
	}
	res, err := t.inner.RoundTrip(r)
	if err != nil {
		return nil, errBroker
	}
	if res == nil || res.Body == nil {
		return nil, errBroker
	}
	if res.Uncompressed || res.ContentLength > maxResponseBytes || (res.Header.Get("Content-Encoding") != "" && res.Header.Get("Content-Encoding") != "identity") {
		_ = res.Body.Close()
		return nil, errBroker
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, maxResponseBytes+1))
	closeErr := res.Body.Close()
	if err != nil || closeErr != nil || r.Context().Err() != nil || len(data) > maxResponseBytes {
		return nil, errBroker
	}
	// Apply duplicate-key/depth checks to identity responses reused from G02 too.
	if res.StatusCode >= 200 && res.StatusCode < 300 && !(res.StatusCode == http.StatusNoContent && len(data) == 0) {
		var value any
		if decodeBrokerJSON(data, &value, false) != nil {
			return nil, errBroker
		}
	}
	res.Body = io.NopCloser(bytes.NewReader(data))
	return res, nil
}
func newBrokerAPI(now func() time.Time, fixture http.RoundTripper) *brokerAPI {
	return newBrokerAPIWithProvenanceRoot(now, fixture, BrokerProvenanceTrustRoot{})
}

func newBrokerAPIWithProvenanceRoot(now func() time.Time, fixture http.RoundTripper, provenanceRoot BrokerProvenanceTrustRoot) *brokerAPI {
	if now == nil {
		now = time.Now
	}
	client := newBrokerHTTPClient(fixture)
	return &brokerAPI{github: NewGitHubAPI(now, client.Transport), client: client, now: now, provenanceRoot: provenanceRoot, admissionDirectory: brokerAdmissionDirectory, syncDirectory: syncDirectory}
}

func newBrokerHTTPClient(fixture http.RoundTripper) *http.Client {
	if fixture == nil {
		transport := http.DefaultTransport.(*http.Transport).Clone()
		transport.Protocols = new(http.Protocols)
		transport.Protocols.SetHTTP1(true)
		if transport.TLSClientConfig == nil {
			transport.TLSClientConfig = new(tls.Config)
		}
		transport.TLSClientConfig.NextProtos = []string{"http/1.1"}
		transport.Proxy = nil
		transport.DisableCompression = true
		transport.DialContext = func(ctx context.Context, network, address string) (net.Conn, error) {
			if address != "api.github.com:443" {
				return nil, errBroker
			}
			return (&net.Dialer{Timeout: 10 * time.Second}).DialContext(ctx, network, address)
		}
		fixture = transport
	}
	transport := brokerTransport{fixture}
	return &http.Client{Transport: transport, Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}
func (a *brokerAPI) call(ctx context.Context, method, path, authorization string, body any, status int, out any) error {
	return a.callWithBeforeRequest(ctx, method, path, authorization, body, status, out, nil)
}

func (a *brokerAPI) callWithBeforeRequest(ctx context.Context, method, path, authorization string, body any, status int, out any, beforeRequest func() error) error {
	var data []byte
	var err error
	if body != nil {
		data, err = json.Marshal(body)
		if err != nil {
			return errBroker
		}
	}
	r, err := http.NewRequestWithContext(ctx, method, "https://api.github.com"+path, bytes.NewReader(data))
	if err != nil {
		return errBroker
	}
	r.Header.Set("Authorization", authorization)
	r.Header.Set("Accept", "application/vnd.github+json")
	r.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Accept-Encoding", "identity")
	r.Header.Set("User-Agent", "gh-runnerd-g01-broker-evidence")
	if beforeRequest != nil && beforeRequest() != nil {
		return errBroker
	}
	res, err := a.client.Do(r)
	if err != nil {
		return errBroker
	}
	defer res.Body.Close()
	if res.ContentLength > maxResponseBytes || (res.Header.Get("Content-Encoding") != "" && res.Header.Get("Content-Encoding") != "identity") {
		return errBroker
	}
	data, err = io.ReadAll(io.LimitReader(res.Body, maxResponseBytes+1))
	if err != nil || len(data) > maxResponseBytes || res.StatusCode != status {
		return errBroker
	}
	if out == nil {
		if len(data) != 0 {
			return errBroker
		}
		return nil
	}
	if decodeBrokerJSON(data, out, false) != nil {
		return errBroker
	}
	return nil
}

type brokerRepository struct {
	ID       int64  `json:"id"`
	FullName string `json:"full_name"`
	Private  *bool  `json:"private"`
	Fork     *bool  `json:"fork"`
	Owner    struct {
		ID    int64  `json:"id"`
		Login string `json:"login"`
	} `json:"owner"`
}

func (r brokerRepository) matches(a BrokerApproval) bool {
	expectedPrivate := !a.GroupPolicy.AllowsPublicRepositories()
	return r.ID == a.RepositoryID && r.FullName == a.Organization+"/"+a.Repository && r.Private != nil && *r.Private == expectedPrivate && r.Fork != nil && !*r.Fork && r.Owner.ID == a.OrganizationID && r.Owner.Login == a.Organization
}

type brokerRepositories struct {
	TotalCount   int                `json:"total_count"`
	Repositories []brokerRepository `json:"repositories"`
}

func (r brokerRepositories) matches(a BrokerApproval) bool {
	return r.TotalCount == 1 && len(r.Repositories) == 1 && r.Repositories[0].matches(a)
}

type brokerIssued struct {
	Token               string             `json:"token"`
	ExpiresAt           time.Time          `json:"expires_at"`
	Permissions         map[string]string  `json:"permissions"`
	RepositorySelection string             `json:"repository_selection"`
	Repositories        []brokerRepository `json:"repositories"`
}

func (brokerIssued) String() string   { return "[redacted issuance]" }
func (brokerIssued) GoString() string { return "[redacted issuance]" }

func (r brokerIssued) matchesScope(a BrokerApproval) bool {
	if a.ManagementScope == organizationOnlyManagementScope {
		return len(r.Permissions) == 1 && r.Permissions["organization_self_hosted_runners"] == "write" && len(r.Repositories) == 0 && (r.RepositorySelection == "" || r.RepositorySelection == "all" || r.RepositorySelection == "selected")
	}
	return a.ManagementScope == "" && len(r.Permissions) == 2 && r.Permissions["metadata"] == "read" && minimalPermissions(r.Permissions) && r.RepositorySelection == "selected" && len(r.Repositories) == 1 && r.Repositories[0].matches(a)
}

func (r brokerIssued) matchesReadOnlyScope(a BrokerApproval) bool {
	if a.ManagementScope == organizationOnlyManagementScope {
		return len(r.Permissions) == 1 && r.Permissions["organization_self_hosted_runners"] == "read" && len(r.Repositories) == 0 && (r.RepositorySelection == "" || r.RepositorySelection == "all" || r.RepositorySelection == "selected")
	}
	return a.ManagementScope == "" && len(r.Permissions) == 2 && r.Permissions["organization_self_hosted_runners"] == "read" && r.Permissions["metadata"] == "read" && r.RepositorySelection == "selected" && len(r.Repositories) == 1 && r.Repositories[0].matches(a)
}

func (a *brokerAPI) mint(ctx context.Context, approval BrokerApproval, cred Credential) (brokerIssued, error) {
	return a.mintWithPermissions(ctx, approval, cred, false, nil, false)
}

func (a *brokerAPI) mintReadOnlyWithIntent(ctx context.Context, approval BrokerApproval, cred Credential, beforeRequest func() error) (brokerIssued, error) {
	if beforeRequest == nil || (approval.GroupPolicy.Version != 2 && approval.GroupPolicy.Version != 3) || !approval.GroupPolicy.Valid(approval.Organization+"/"+approval.Repository, "") || approval.GroupPolicy.OrganizationID != approval.OrganizationID {
		return brokerIssued{}, errBroker
	}
	return a.mintWithPermissions(ctx, approval, cred, true, beforeRequest, true)
}

func (a *brokerAPI) mintManagementWithIntent(ctx context.Context, approval BrokerApproval, cred Credential, beforeRequest func() error) (brokerIssued, error) {
	if beforeRequest == nil {
		return brokerIssued{}, errBroker
	}
	return a.mintWithPermissions(ctx, approval, cred, false, beforeRequest, true)
}

func (a *brokerAPI) revokeInstallationToken(ctx context.Context, token string) error {
	if !validBrokerToken(token) || len(token) > 1024 {
		return errBroker
	}
	return a.call(ctx, http.MethodDelete, "/installation/token", "Bearer "+token, nil, http.StatusNoContent, nil)
}

func (a *brokerAPI) mintWithPermissions(ctx context.Context, approval BrokerApproval, cred Credential, readOnly bool, beforeRequest func() error, retainRevocationCandidate bool) (brokerIssued, error) {
	if !approval.GroupPolicy.Valid(approval.Organization+"/"+approval.Repository, "") || (approval.GroupPolicy.Version >= 2 && approval.GroupPolicy.OrganizationID != approval.OrganizationID) || (approval.ManagementScope != "" && approval.ManagementScope != organizationOnlyManagementScope) {
		return brokerIssued{}, errBroker
	}
	jwt, err := a.github.jwt(cred)
	if err != nil {
		return brokerIssued{}, errBroker
	}
	runnerPermission := "write"
	if readOnly {
		runnerPermission = "read"
	}
	permissions := map[string]string{"organization_self_hosted_runners": runnerPermission, "metadata": "read"}
	repositories := []int64{approval.RepositoryID}
	if approval.ManagementScope == organizationOnlyManagementScope {
		permissions = map[string]string{"organization_self_hosted_runners": runnerPermission}
		repositories = nil
	}
	body := struct {
		RepositoryIDs []int64           `json:"repository_ids,omitempty"`
		Permissions   map[string]string `json:"permissions"`
	}{repositories, permissions}
	var result brokerIssued
	path := "/app/installations/" + strconv.FormatInt(approval.InstallationID, 10) + "/access_tokens"
	if beforeRequest != nil {
		err = a.callWithBeforeRequest(ctx, "POST", path, "Bearer "+jwt, body, 201, &result, beforeRequest)
	} else {
		err = a.call(ctx, "POST", path, "Bearer "+jwt, body, 201, &result)
	}
	if err != nil {
		return brokerTokenRevocationCandidate(result, retainRevocationCandidate), errBroker
	}
	if !validBrokerToken(result.Token) || len(result.Token) > 1024 {
		return brokerIssued{}, errBroker
	}
	if !result.ExpiresAt.After(a.now().Add(time.Minute)) || result.ExpiresAt.After(a.now().Add(65*time.Minute)) ||
		(readOnly && !result.matchesReadOnlyScope(approval)) || (!readOnly && !result.matchesScope(approval)) {
		return brokerTokenRevocationCandidate(result, retainRevocationCandidate), errBroker
	}
	return result, nil
}

// Only broker paths with a durable lifecycle intent retain a bounded token
// candidate for in-memory self-revocation after response or scope validation
// fails. The candidate is never serialized or returned to callers.
func brokerTokenRevocationCandidate(result brokerIssued, retain bool) brokerIssued {
	if !retain || !validBrokerToken(result.Token) || len(result.Token) > 1024 {
		return brokerIssued{}
	}
	return brokerIssued{Token: result.Token}
}
func (a *brokerAPI) preflight(ctx context.Context, approval BrokerApproval, token string) error {
	if approval.ManagementScope != "" && approval.ManagementScope != organizationOnlyManagementScope {
		return errBroker
	}
	auth := "Bearer " + token
	if approval.ManagementScope == "" {
		var installed brokerRepositories
		if a.call(ctx, "GET", "/installation/repositories?per_page=100", auth, nil, 200, &installed) != nil || !installed.matches(approval) {
			return errBroker
		}
		var current brokerRepository
		if a.call(ctx, "GET", "/repos/"+approval.Organization+"/"+approval.Repository, auth, nil, 200, &current) != nil || !current.matches(approval) {
			return errBroker
		}
	}
	var group struct {
		RestrictedToWorkflows json.RawMessage `json:"restricted_to_workflows"`
		SelectedWorkflows     json.RawMessage `json:"selected_workflows"`
		ID                    int64           `json:"id"`
		Name                  string          `json:"name"`
		Visibility            string          `json:"visibility"`
		Default               *bool           `json:"default"`
		Inherited             *bool           `json:"inherited"`
		AllowsPublic          *bool           `json:"allows_public_repositories"`
	}
	prefix := "/orgs/" + approval.Organization + "/actions/runner-groups/" + strconv.FormatInt(approval.RunnerGroupID, 10)
	if a.call(ctx, "GET", prefix, auth, nil, 200, &group) != nil || group.ID != approval.RunnerGroupID || group.Name != approval.RunnerGroupName || group.Visibility != "selected" || group.Default == nil || *group.Default || group.Inherited == nil || *group.Inherited || group.AllowsPublic == nil || *group.AllowsPublic != approval.GroupPolicy.AllowsPublicRepositories() {
		return errBroker
	}
	if !approval.GroupPolicy.MatchesObserved(group.RestrictedToWorkflows, group.SelectedWorkflows) {
		return errBroker
	}

	var selected brokerRepositories
	if a.call(ctx, "GET", prefix+"/repositories?per_page=100", auth, nil, 200, &selected) != nil || !selected.matches(approval) {
		return errBroker
	}
	return nil
}

var brokerDNSLabel = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$`)

func brokerActionsHost(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.Opaque != "" || (u.Port() != "" && u.Port() != "443") {
		return "", errBroker
	}
	host := u.Hostname()
	if len(host) > 253 || !strings.HasSuffix(host, ".actions.githubusercontent.com") {
		return "", errBroker
	}
	for _, label := range strings.Split(host, ".") {
		if !brokerDNSLabel.MatchString(label) {
			return "", errBroker
		}
	}
	return host, nil
}
func (a *brokerAPI) discover(ctx context.Context, approval BrokerApproval, token string, j *brokerJournal) (string, error) {
	if j.append("registration_auth_started", nil) != nil {
		return "", errBroker
	}
	var registration struct {
		Token     string    `json:"token"`
		ExpiresAt time.Time `json:"expires_at"`
	}
	if a.call(ctx, "POST", "/orgs/"+approval.Organization+"/actions/runners/registration-token", "Bearer "+token, nil, 201, &registration) != nil || !validBrokerToken(registration.Token) || len(registration.Token) > 1024 || !registration.ExpiresAt.After(a.now().Add(time.Minute)) || registration.ExpiresAt.After(a.now().Add(65*time.Minute)) {
		return "", errBroker
	}
	if j.append("tenant_auth_started", nil) != nil {
		return "", errBroker
	}
	var connection struct {
		URL   string `json:"url"`
		Token string `json:"token"`
	}
	body := map[string]string{"url": "https://github.com/" + approval.Organization, "runner_event": "register"}
	if a.call(ctx, "POST", "/actions/runner-registration", "RemoteAuth "+registration.Token, body, 200, &connection) != nil || !validBrokerToken(connection.Token) {
		return "", errBroker
	}
	// The tenant is never contacted in discovery; only this validated hostname
	// crosses the result boundary. Registration/admin credentials are discarded.
	return brokerActionsHost(connection.URL)
}

type brokerGuardTransport struct {
	inner http.RoundTripper
	guard func() error
}

func (t brokerGuardTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	if t.guard == nil || t.guard() != nil {
		return nil, errBroker
	}
	return t.inner.RoundTrip(r)
}
