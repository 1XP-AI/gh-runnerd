package livecanary

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/actions/scaleset"
)

const organizationOnlyManagementScope = "organization-only"

// Credentials come only from the trusted controller-side broker on stdin.
// The broker attests issuance identity, permission and expiry; GitHub does not
// expose an installation-token introspection endpoint for those fields.
// Preflight independently checks installation-token use and current target
// policy for the approved scope. It cannot independently prove broker provenance.
type Credentials struct {
	ManagementScope   string                 `json:"management_scope,omitempty"`
	InstallationToken string                 `json:"installation_token"`
	VerificationToken string                 `json:"verification_token"`
	AppID             int64                  `json:"app_id"`
	InstallationID    int64                  `json:"installation_id"`
	Organization      string                 `json:"organization"`
	ExpiresAt         time.Time              `json:"expires_at"`
	SelfHostedRunners string                 `json:"organization_self_hosted_runners"`
	Metadata          string                 `json:"metadata"`
	PairedBinding     *PairedTerminalBinding `json:"paired_binding,omitempty"`
}

// Workflow verification reads normally use their separate read credential.
// The selected public v3 canary already carries a repository-scoped App token
// with Actions write access, so it can perform those reads without forwarding
// a second credential into the controller process.
func workflowReadToken(a Approval, c Credentials) string {
	if c.VerificationToken != "" {
		return c.VerificationToken
	}
	if a.ManagementScope == "" && a.GroupPolicy.AllowsPublicRepositories() && a.GroupPolicy.Valid(a.Organization+"/"+a.Repository, a.WorkflowPath) {
		return c.InstallationToken
	}
	return ""
}

func validWorkflowReadCredential(a Approval, c Credentials) bool {
	token := workflowReadToken(a, c)
	return len(token) >= 20 && len(token) <= 1024 && !strings.ContainsAny(token, "\r\n\x00") && (c.VerificationToken == "" || c.VerificationToken != c.InstallationToken)
}

func (c Credentials) validate(a Approval, now time.Time) error {
	if c.ManagementScope != a.ManagementScope || (c.ManagementScope != "" && c.ManagementScope != organizationOnlyManagementScope) || (c.ManagementScope == "" && c.Metadata != "read") || (c.ManagementScope == organizationOnlyManagementScope && c.Metadata != "") {
		return ErrApproval
	}
	if c.AppID != a.AppID || c.InstallationID != a.InstallationID || c.Organization != a.Organization || c.SelfHostedRunners != "write" || !c.ExpiresAt.After(now.Add(time.Minute)) || c.ExpiresAt.After(now.Add(65*time.Minute)) || len(c.InstallationToken) < 20 || len(c.InstallationToken) > 1024 || strings.ContainsAny(c.InstallationToken, "\r\n\x00") {
		return ErrApproval
	}
	needsVerification := slices.ContainsFunc(a.Phases, func(p string) bool {
		return p == "before-ack" || p == "after-ack" || p == "before-acquire" || p == "acquire-loss" || p == "drain" || p == "session-replacement" || p == "before-jit"
	})
	if needsVerification && !validWorkflowReadCredential(a, c) {
		return ErrApproval
	}
	return nil
}

type SDKAPI struct {
	physical    *http.Transport
	client      *scaleset.Client
	rest        *http.Client
	baseURL     string
	approval    Approval
	credentials Credentials
	options     []scaleset.HTTPOption
	// queueHosts is frozen from Approval.ActionsHosts. It deliberately excludes
	// the API endpoint host, which baselineWireAllowedHosts also permits for
	// runtime API requests but must not authorize for server-provided queues.
	queueHosts []string
	// drainClientFactory is nil in production. Tests use it only to bind the
	// pinned SDK client to an offline loopback transport while still exercising
	// OpenDrainSession and MessageSessionClient together.
	drainClientFactory func(*drainPollHook) (*SDKAPI, error)
}

// NewSDKAPI is network-lazy. It permits only api.github.com and exact approved
// Actions hosts over direct TLS. No proxy, redirect, retry logger, automatic HTTP
// retry, credential environment read or worker process is configured here.
func NewSDKAPI(a Approval, c Credentials) (*SDKAPI, error) {
	return newSDKAPIWithPollHook(a, c, nil)
}

func newSDKAPIWithPollHook(a Approval, c Credentials, hook *drainPollHook) (*SDKAPI, error) {
	a.ActionsHosts = slices.Clone(a.ActionsHosts)
	a.Phases = slices.Clone(a.Phases)
	if a.Validate(time.Now()) != nil || c.validate(a, time.Now()) != nil {
		return nil, ErrApproval
	}
	transport := newSDKTransport(a)
	retry := &http.Client{Transport: http.DefaultTransport.(*http.Transport).Clone()}
	wrappers := []func(http.RoundTripper) http.RoundTripper(nil)
	if hook != nil {
		wrappers = append(wrappers, func(inner http.RoundTripper) http.RoundTripper {
			hook.inner = inner
			return hook
		})
	}
	retry = &http.Client{Transport: withResponseBudget(transport, wrappers...), Timeout: operationTimeout, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	options := []scaleset.HTTPOption{scaleset.WithHTTPClient(retry), scaleset.WithRetry(scaleset.RetryConfig{Max: 0}), scaleset.WithLogger(slog.New(slog.DiscardHandler))}
	client, err := scaleset.NewClientWithPersonalAccessToken(scaleset.NewClientWithPersonalAccessTokenConfig{GitHubConfigURL: "https://github.com/" + a.Organization, PersonalAccessToken: c.InstallationToken}, options...)
	if err != nil {
		return nil, ErrApproval
	}
	return &SDKAPI{physical: transport, client: client, rest: retry, baseURL: "https://api.github.com", approval: a, credentials: c, options: options, queueHosts: slices.Clone(a.ActionsHosts)}, nil
}

// Keep the production transport construction separate so its TLS protocol and
// destination gates can be exercised against a private local TLS fixture.
func newSDKTransport(a Approval) *http.Transport {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	// HTTP/2 GODEBUG traces can print Authorization and response data. Pin the
	// inner credential transport, not just the response wrapper, to HTTP/1.
	transport.Protocols = new(http.Protocols)
	transport.Protocols.SetHTTP1(true)
	// Clone can inherit an already initialized HTTP/2 ALPN advertisement.
	if transport.TLSClientConfig == nil {
		transport.TLSClientConfig = new(tls.Config)
	}
	transport.TLSClientConfig.NextProtos = []string{"http/1.1"}
	transport.Proxy = func(req *http.Request) (*url.URL, error) {
		host := req.URL.Hostname()
		if req.URL.Scheme != "https" || req.URL.User != nil || (req.URL.Port() != "" && req.URL.Port() != "443") || (host != "api.github.com" && !slices.Contains(a.ActionsHosts, host)) {
			return nil, ErrApproval
		}
		return nil, nil
	}
	transport.DialContext = func(ctx context.Context, network, address string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(address)
		if err != nil || port != "443" || (host != "api.github.com" && !slices.Contains(a.ActionsHosts, host)) {
			return nil, ErrApproval
		}
		return (&net.Dialer{Timeout: 10 * time.Second}).DialContext(ctx, network, address)
	}
	return transport
}

func (a *SDKAPI) get(ctx context.Context, path, token string, target any) error {
	if !a.credentials.ExpiresAt.After(time.Now()) {
		return ErrApproval
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.baseURL+path, nil)
	if err != nil {
		return ErrRemote
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	resp, err := a.rest.Do(req)
	if err != nil {
		return ErrRemote
	}
	if resp.StatusCode != http.StatusOK {
		_ = resp.Body.Close()
		return ErrRemote
	}
	data, readErr := io.ReadAll(io.LimitReader(resp.Body, 1<<20+1))
	closeErr := resp.Body.Close()
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if readErr != nil || closeErr != nil || len(data) > 1<<20 || !uniqueKeys(decoder) || json.Unmarshal(data, target) != nil {
		return ErrRemote
	}
	return nil
}

type repository struct {
	ID       int64  `json:"id"`
	FullName string `json:"full_name"`
	Private  bool   `json:"private"`
	Fork     bool   `json:"fork"`
}
type preflightRepository struct {
	ID       int64  `json:"id"`
	FullName string `json:"full_name"`
	Private  *bool  `json:"private"`
	Fork     *bool  `json:"fork"`
}
type repositories struct {
	TotalCount   int                   `json:"total_count"`
	Repositories []preflightRepository `json:"repositories"`
}

func preflightRepositoryMatches(r preflightRepository, approval Approval) bool {
	expectedPrivate := !approval.GroupPolicy.AllowsPublicRepositories()
	return r.ID == approval.RepositoryID && r.FullName == approval.Organization+"/"+approval.Repository && r.Private != nil && *r.Private == expectedPrivate && r.Fork != nil && !*r.Fork
}

type visibleRunnerGroup struct {
	ID int `json:"id"`
}

type visibleRunnerGroups struct {
	TotalCount   int                  `json:"total_count"`
	RunnerGroups []visibleRunnerGroup `json:"runner_groups"`
}

func (g visibleRunnerGroups) containsOnly(groupID int) bool {
	return groupID > 0 && g.TotalCount == 1 && len(g.RunnerGroups) == 1 && g.RunnerGroups[0].ID == groupID
}

func visibleRunnerGroupsPath(approval Approval) string {
	return "/orgs/" + approval.Organization + "/actions/runner-groups?visible_to_repository=" + url.QueryEscape(approval.Repository)
}

func (a *SDKAPI) Preflight(ctx context.Context, approval Approval) error {
	if !approval.GroupPolicy.Valid(approval.Organization+"/"+approval.Repository, approval.WorkflowPath) || a.credentials.validate(approval, time.Now()) != nil {
		return ErrApproval
	}
	// A v2 workflow allowlist pins a reusable callee by SHA. Verify that the
	// exact active dispatch run actually references that callee before any
	// Scale Set create path can proceed.
	if approval.GroupPolicy.Version >= 2 && a.VerifyRun(ctx, approval, approval.WorkflowRunID) != nil {
		return ErrApproval
	}
	if approval.ManagementScope == organizationOnlyManagementScope {
		return a.preflightOrganizationOnly(ctx, approval)
	}
	var installed repositories
	// The broker must narrow this temporary token to the one policy-approved repository.
	if a.get(ctx, "/installation/repositories?per_page=100", a.credentials.InstallationToken, &installed) != nil {
		return ErrApproval
	}
	if installed.TotalCount != 1 || len(installed.Repositories) != 1 {
		return ErrApproval
	}
	r := installed.Repositories[0]
	if !preflightRepositoryMatches(r, approval) {
		return ErrApproval
	}
	var current preflightRepository
	if a.get(ctx, "/repos/"+approval.Organization+"/"+approval.Repository, a.credentials.InstallationToken, &current) != nil || !preflightRepositoryMatches(current, approval) {
		return ErrApproval
	}
	var visibleGroups visibleRunnerGroups
	if a.get(ctx, visibleRunnerGroupsPath(approval), a.credentials.InstallationToken, &visibleGroups) != nil || !visibleGroups.containsOnly(approval.RunnerGroupID) {
		return ErrApproval
	}
	var group struct {
		RestrictedToWorkflows json.RawMessage `json:"restricted_to_workflows"`
		SelectedWorkflows     json.RawMessage `json:"selected_workflows"`
		ID                    int             `json:"id"`
		Visibility            string          `json:"visibility"`
		Default               *bool           `json:"default"`
		AllowsPublic          *bool           `json:"allows_public_repositories"`
		Inherited             *bool           `json:"inherited"`
	}
	prefix := "/orgs/" + approval.Organization + "/actions/runner-groups/" + strconv.Itoa(approval.RunnerGroupID)
	if a.get(ctx, prefix, a.credentials.InstallationToken, &group) != nil || group.ID != approval.RunnerGroupID || group.Visibility != "selected" || (group.Default != nil && *group.Default) || (group.AllowsPublic != nil && *group.AllowsPublic != approval.GroupPolicy.AllowsPublicRepositories()) || (group.Inherited != nil && *group.Inherited) || (approval.GroupPolicy.Version >= 2 && (group.Default == nil || group.AllowsPublic == nil || group.Inherited == nil)) {
		return ErrApproval
	}
	if !approval.GroupPolicy.MatchesObserved(group.RestrictedToWorkflows, group.SelectedWorkflows) {
		return ErrApproval
	}

	var allowed repositories
	if a.get(ctx, prefix+"/repositories?per_page=100", a.credentials.InstallationToken, &allowed) != nil || allowed.TotalCount != 1 || len(allowed.Repositories) != 1 || !preflightRepositoryMatches(allowed.Repositories[0], approval) {
		return ErrApproval
	}
	return nil
}

type workflowRun struct {
	ID             int64         `json:"id"`
	HeadSHA        string        `json:"head_sha"`
	HeadBranch     string        `json:"head_branch"`
	Event          string        `json:"event"`
	Status         string        `json:"status"`
	Path           string        `json:"path"`
	RunAttempt     int           `json:"run_attempt"`
	Actor          workflowActor `json:"actor"`
	Repository     repository    `json:"repository"`
	HeadRepository repository    `json:"head_repository"`
}

type workflowActor struct {
	ID int64 `json:"id"`
}

func matchesApprovedRun(approval Approval, id int64, run workflowRun) bool {
	expectedPrivate := !approval.GroupPolicy.AllowsPublicRepositories()
	return !(run.ID != id || approval.WorkflowActorID <= 0 || run.Actor.ID != approval.WorkflowActorID || run.HeadSHA != approval.WorkflowSHA || !workflowRunHeadBranchMatchesRef(run.HeadBranch, approval.WorkflowRef) || run.Event != "workflow_dispatch" || run.Status != "in_progress" || !workflowRunPathMatches(run.Path, approval.WorkflowPath) || run.RunAttempt != 1 || run.Repository.ID != approval.RepositoryID || run.HeadRepository.ID != approval.RepositoryID || run.Repository.Private != expectedPrivate || run.HeadRepository.Private != expectedPrivate || run.Repository.Fork || run.HeadRepository.Fork)
}

func (a *SDKAPI) VerifyRun(ctx context.Context, approval Approval, id int64) error {
	if id <= 0 || id != approval.WorkflowRunID {
		return ErrApproval
	}
	out, err := a.observeApprovedRunFor(ctx, approval, id)
	if err != nil || out.Outcome == observationNotFound {
		return ErrApproval
	}
	return nil
}

func (a *SDKAPI) Inventory(ctx context.Context) (string, error) {
	digest, _, _, err := a.enumerateRoster(ctx, nil)
	return digest, err
}

// A nil guard preserves the legacy Inventory contract, including its error and
// cancellation semantics. Only observeRoster installs current-authority checks.
func (a *SDKAPI) enumerateRoster(ctx context.Context, guard func() error) (string, int, int, error) {
	var ids []int64
	seen := make(map[int64]bool)
	total, accepted := -1, 0
	check := func() bool { return guard == nil || guard() == nil }
	for page := 1; page <= 10; page++ {
		if !check() {
			return "", 0, accepted, ErrRemote
		}
		var list inventoryPage
		if a.get(ctx, "/orgs/"+a.approval.Organization+"/actions/runners?per_page=100&page="+strconv.Itoa(page), a.credentials.InstallationToken, &list) != nil {
			return "", 0, accepted, ErrRemote
		}
		if page == 1 {
			total = list.count
		}
		if list.count != total || len(ids)+len(list.ids) > total {
			return "", 0, accepted, ErrRemote
		}
		for _, id := range list.ids {
			if seen[id] {
				return "", 0, accepted, ErrRemote
			}
			seen[id] = true
			ids = append(ids, id)
		}
		if len(ids) != total && len(list.ids) == 0 || !check() {
			return "", 0, accepted, ErrRemote
		}
		accepted++
		if len(ids) == total {
			slices.Sort(ids)
			// Preserve sorted-ID encoding, including nil -> null for empty.
			data, _ := json.Marshal(ids)
			digest := sha256.Sum256(data)
			encoded := hex.EncodeToString(digest[:])
			if !check() {
				return "", 0, accepted, ErrRemote
			}
			return encoded, total, accepted, nil
		}
	}
	return "", 0, accepted, ErrRemote
}

func (a *SDKAPI) FindScaleSet(c context.Context, name string, group int) (*scaleset.RunnerScaleSet, error) {
	if a == nil || a.client == nil || c == nil || name == "" || group <= 0 {
		return nil, ErrApproval
	}
	wire, _ := c.Value(baselineWireKey{}).(*baselineWireCapture)
	if wire == nil {
		wire = &baselineWireCapture{stage: "set-discovery", runnerGroupID: group, organization: a.approval.Organization, owner: name, allowedHosts: baselineWireAllowedHosts(a.approval, a.drainEndpointHost())}
		c = wire.context(c)
	} else if wire.stage != "set-discovery" || wire.owner != name || wire.runnerGroupID != group {
		return nil, ErrQuarantine
	}
	set, err := a.client.GetRunnerScaleSet(c, group, name)
	facts, status := wire.setListFacts()
	if err != nil || !wire.observed() || status != http.StatusOK || facts == nil || !facts.matches(set) {
		return nil, ErrRemote
	}
	if set != nil && (set.ID <= 0 || set.Name != name || set.RunnerGroupID != group) {
		return nil, ErrRemote
	}
	return set, nil
}
func (a *SDKAPI) GetScaleSet(c context.Context, id int) (*scaleset.RunnerScaleSet, error) {
	if a == nil || a.client == nil || c == nil || id <= 0 {
		return nil, ErrApproval
	}
	wire, _ := c.Value(baselineWireKey{}).(*baselineWireCapture)
	if wire == nil {
		wire = &baselineWireCapture{stage: "set-observe", setID: id, organization: a.approval.Organization, allowedHosts: baselineWireAllowedHosts(a.approval, a.drainEndpointHost())}
		c = wire.context(c)
	} else if wire.setID != id || !scaleSetReadStage(wire.stage) {
		return nil, ErrQuarantine
	}
	set, err := a.client.GetRunnerScaleSetByID(c, id)
	facts, status := wire.setFacts()
	if err != nil || !wire.observed() || status != http.StatusOK || facts == nil || facts.ID != id || !facts.matchesOwner(a.approval, id) || !facts.matches(set) {
		return nil, ErrRemote
	}
	return set, nil
}

func scaleSetReadStage(stage string) bool {
	switch stage {
	case "set-observe", "terminal-set", "terminal-set-recheck", "terminal-set-absence":
		return true
	default:
		return false
	}
}

func (a *SDKAPI) drainEndpointHost() string {
	if a == nil {
		return ""
	}
	u, err := url.Parse(a.baseURL)
	if err != nil || u.Scheme == "" || u.Host == "" || u.User != nil || u.Fragment != "" {
		return ""
	}
	return u.Host
}

func (a *SDKAPI) drainGetScaleSet(c context.Context, id int, wire *baselineWireCapture) (*scaleset.RunnerScaleSet, error) {
	if wire == nil {
		return nil, ErrQuarantine
	}
	return a.GetScaleSet(wire.context(c), id)
}

func (a *SDKAPI) drainFindRunner(c context.Context, name string, wire *baselineWireCapture) (*scaleset.RunnerReference, error) {
	if a == nil || a.client == nil || wire == nil || name == "" {
		return nil, ErrQuarantine
	}
	wire.runnerName = name
	return a.client.GetRunnerByName(wire.context(c), name)
}

func validDrainQueueURL(value string, approvedHosts []string) bool {
	if value == "" || !baselineText(value, 4096) {
		return false
	}
	u, err := url.Parse(value)
	if err != nil || u.Scheme == "" || u.Host == "" || u.User != nil || u.Fragment != "" || u.EscapedPath() != u.Path || !strings.EqualFold(u.Scheme, "https") || u.Hostname() == "" {
		return false
	}
	queuePort := u.Port()
	if queuePort == "" {
		queuePort = "443"
	}
	if port, err := strconv.Atoi(queuePort); err != nil || port <= 0 || port > 65535 {
		return false
	}
	for _, approved := range approvedHosts {
		approvedHost, approvedPort, ok := drainApprovedHostPort(approved)
		if ok && strings.EqualFold(u.Hostname(), approvedHost) && queuePort == approvedPort {
			return true
		}
	}
	return false
}

func drainApprovedHostPort(value string) (string, string, bool) {
	if value == "" || strings.ContainsAny(value, "/?#@") {
		return "", "", false
	}
	host, port := value, "443"
	if strings.Contains(value, ":") {
		var err error
		host, port, err = net.SplitHostPort(value)
		if err != nil {
			return "", "", false
		}
		parsed, err := strconv.Atoi(port)
		if host == "" || err != nil || parsed <= 0 || parsed > 65535 {
			return "", "", false
		}
	}
	return host, port, true
}

func validDrainSessionWire(a Approval, queueHosts []string, id int, owner string, wire *baselineSessionFacts, session scaleset.RunnerScaleSetSession) bool {
	if wire == nil || session.SessionID == [16]byte{} || wire.SessionID != session.SessionID.String() || wire.Owner != owner || session.OwnerName != owner || !validDrainQueueURL(wire.queueURL, queueHosts) || wire.queueURL != session.MessageQueueURL || !validDrainAuthorizationToken(wire.authorization) || wire.authorization != session.MessageQueueAccessToken || !wire.Statistics.completeDrain() || !wire.NestedSet || wire.SetID != id || wire.SetName != owner || wire.GroupID != a.RunnerGroupID || !wire.NestedStatistics.completeDrain() || !wire.Statistics.matches(session.Statistics) {
		return false
	}
	set := session.RunnerScaleSet
	if set == nil || set.ID != id || set.Name != owner || set.RunnerGroupID != a.RunnerGroupID || !set.RunnerSetting.DisableUpdate || !slices.ContainsFunc(set.Labels, func(label scaleset.Label) bool { return label.Name == owner }) || set.Statistics == nil || !wire.NestedStatistics.matches(set.Statistics) {
		return false
	}
	return true
}

func (a *SDKAPI) sessionQueueHosts() []string {
	if a == nil {
		return nil
	}
	if a.queueHosts != nil {
		return a.queueHosts
	}
	return a.approval.ActionsHosts
}

func (a *SDKAPI) CreateScaleSet(c context.Context, s *scaleset.RunnerScaleSet) (*scaleset.RunnerScaleSet, error) {
	if a == nil || a.client == nil || c == nil || !validBaselineScaleSetCreateInput(a.approval, s) {
		return nil, ErrApproval
	}
	wire := &baselineWireCapture{
		stage:         "set-create",
		runnerGroupID: a.approval.RunnerGroupID,
		organization:  a.approval.Organization,
		owner:         a.approval.setName(),
		allowedHosts:  baselineWireAllowedHosts(a.approval, a.drainEndpointHost()),
	}
	created, err := a.client.CreateRunnerScaleSet(wire.context(c), s)
	facts, status := wire.setFacts()
	if err != nil || !wire.observed() || status != http.StatusOK || facts == nil || facts.ID <= 0 || !facts.matchesOwner(a.approval, facts.ID) || !facts.matches(created) {
		return nil, ErrRemote
	}
	return created, nil
}

// The pinned SDK's DeleteRunnerScaleSet accepts only an ID and exposes no
// server-side ownership/version precondition, so SDKAPI intentionally does not
// expose that deletion method. Cleanup requires ConditionalScaleSetDeleter.

func (a *SDKAPI) OpenSession(c context.Context, id int, owner string) (Session, error) {
	if a == nil || a.client == nil || c == nil || id <= 0 || owner == "" || owner != a.approval.setName() {
		return nil, ErrApproval
	}
	wire, _ := c.Value(baselineWireKey{}).(*baselineWireCapture)
	if wire == nil {
		wire = &baselineWireCapture{stage: "session-open", setID: id, organization: a.approval.Organization, owner: owner, allowedHosts: baselineWireAllowedHosts(a.approval, a.drainEndpointHost())}
		c = wire.context(c)
	} else if wire.stage != "session-open" || wire.setID != id || wire.owner != owner {
		return nil, ErrQuarantine
	}
	session, err := a.client.MessageSessionClient(c, id, owner, a.options...)
	facts, _, _, status := wire.facts()
	origin := wire.requestOrigin()
	_, prefixKnown := wire.requestRuntimePathPrefix()
	_, authorizationKnown := wire.requestAuthorizationValue()
	if err != nil || session == nil || !wire.observed() || status != http.StatusOK || origin == "" || !prefixKnown || !authorizationKnown || !validDrainSessionWire(a.approval, a.sessionQueueHosts(), id, owner, facts, session.Session()) {
		return nil, ErrRemote
	}
	return session, nil
}

func (a *SDKAPI) OpenDrainSession(c context.Context, id int, owner string, hook *drainPollHook) (Session, error) {
	if a == nil || hook == nil {
		return nil, ErrApproval
	}
	var configured *SDKAPI
	var err error
	if a.drainClientFactory != nil {
		configured, err = a.drainClientFactory(hook)
	} else {
		configured, err = newSDKAPIWithPollHook(a.approval, a.credentials, hook)
	}
	if err != nil {
		return nil, err
	}
	if configured == nil || configured.client == nil {
		return nil, ErrRemote
	}
	hook.mu.Lock()
	expectedOrigin := hook.origin
	expectedRuntimePathPrefix := hook.runtimePathPrefix
	expectedRuntimePathPrefixSet := hook.runtimePathPrefixSet
	hook.mu.Unlock()
	wire := &baselineWireCapture{stage: "session-open", setID: id, organization: configured.approval.Organization, owner: owner, origin: expectedOrigin, runtimePathPrefix: expectedRuntimePathPrefix, runtimePathPrefixSet: expectedRuntimePathPrefixSet, allowedHosts: baselineWireAllowedHosts(configured.approval, configured.drainEndpointHost())}
	session, err := configured.client.MessageSessionClient(wire.context(c), id, owner, configured.options...)
	if err != nil {
		return nil, ErrRemote
	}
	sessionFacts, _, _, status := wire.facts()
	sessionOrigin := wire.requestOrigin()
	sessionRuntimePathPrefix, prefixKnown := wire.requestRuntimePathPrefix()
	sessionAuthorization, authorizationKnown := wire.requestAuthorizationValue()
	if session == nil || !wire.observed() || status != http.StatusOK || sessionOrigin == "" || !prefixKnown || !authorizationKnown || !validDrainSessionWire(configured.approval, configured.sessionQueueHosts(), id, owner, sessionFacts, session.Session()) {
		return nil, ErrQuarantine
	}
	hook.mu.Lock()
	if (hook.origin != "" && hook.origin != sessionOrigin) || (hook.runtimePathPrefixSet && hook.runtimePathPrefix != sessionRuntimePathPrefix) {
		hook.invalid = true
		hook.mu.Unlock()
		return nil, ErrQuarantine
	}
	hook.target = sessionFacts.queueURL
	hook.origin = sessionOrigin
	hook.runtimePathPrefix = sessionRuntimePathPrefix
	hook.runtimePathPrefixSet = true
	hook.authorization = sessionFacts.authorization
	hook.closeAuthorization = sessionAuthorization
	hook.mu.Unlock()
	return session, nil
}
func (a *SDKAPI) FindRunner(c context.Context, name string) (*scaleset.RunnerReference, error) {
	if a == nil || a.client == nil || c == nil || name == "" {
		return nil, ErrApproval
	}
	wire, _ := c.Value(baselineWireKey{}).(*baselineWireCapture)
	if wire == nil {
		wire = &baselineWireCapture{stage: "runner-observe", organization: a.approval.Organization, owner: a.approval.setName(), runnerName: name, allowedHosts: baselineWireAllowedHosts(a.approval, a.drainEndpointHost())}
		c = wire.context(c)
	} else if wire.stage != "runner-observe" || wire.runnerName != name {
		return nil, ErrQuarantine
	}
	runner, err := a.client.GetRunnerByName(c, name)
	facts, status := wire.runnerFacts()
	if err != nil || !wire.observed() || status != http.StatusOK || facts == nil || !facts.matches(runner) {
		return nil, ErrRemote
	}
	return runner, nil
}

func (a *SDKAPI) GenerateJIT(c context.Context, id int, name string) (*scaleset.RunnerScaleSetJitRunnerConfig, error) {
	return a.client.GenerateJitRunnerConfig(c, &scaleset.RunnerScaleSetJitRunnerSetting{Name: name, WorkFolder: "_work"}, id)
}
