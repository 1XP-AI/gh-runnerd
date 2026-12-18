package livecanary

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/1XP-AI/gh-runnerd/experiments/g02-auth/handoff"
	"github.com/actions/scaleset"
)

// The only dialable address comes from this private loopback fixture. No flag,
// environment variable or credential can repoint it to a live service.
func observationFixture(t *testing.T, handler http.HandlerFunc, intercept ...func(http.ResponseWriter, *http.Request) bool) *SDKAPI {
	t.Helper()
	a := approval()
	c := credentials(a)
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if len(intercept) != 0 && intercept[0](w, r) {
			return
		}
		switch {
		case strings.HasSuffix(r.URL.Path, "/runners/registration-token"):
			if r.Method != "POST" || r.Header.Get("Authorization") != "Bearer "+c.InstallationToken {
				t.Error("SDK bootstrap authority mismatch")
			}
			w.WriteHeader(201)
			_, _ = w.Write([]byte(`{"token":"synthetic-registration"}`))
		case strings.HasSuffix(r.URL.Path, "/actions/runner-registration"):
			if r.Method != "POST" || r.Header.Get("Authorization") != "RemoteAuth synthetic-registration" {
				t.Error("SDK admin authority mismatch")
			}
			claims, _ := json.Marshal(map[string]int64{"exp": time.Now().Add(time.Hour).Unix()})
			_ = json.NewEncoder(w).Encode(map[string]string{"url": server.URL + "/tenant/", "token": "eyJhbGciOiJub25lIn0." + base64.RawURLEncoding.EncodeToString(claims) + "."})
		default:
			handler(w, r)
		}
	}))
	t.Cleanup(server.Close)
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	transport.Protocols = new(http.Protocols)
	transport.Protocols.SetHTTP1(true)
	transport.DialContext = func(ctx context.Context, network, address string) (net.Conn, error) {
		if address != server.Listener.Addr().String() {
			return nil, errors.New("non-fixture address denied")
		}
		return (&net.Dialer{}).DialContext(ctx, network, address)
	}
	t.Cleanup(transport.CloseIdleConnections)
	httpClient := &http.Client{Transport: withResponseBudget(transport), Timeout: operationTimeout, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	retry := &http.Client{Transport: http.DefaultTransport.(*http.Transport).Clone()}
	retry = httpClient
	options := []scaleset.HTTPOption{scaleset.WithHTTPClient(retry), scaleset.WithRetry(scaleset.RetryConfig{Max: 0}), scaleset.WithLogger(slog.New(slog.DiscardHandler))}
	client, err := scaleset.NewClientWithPersonalAccessToken(scaleset.NewClientWithPersonalAccessTokenConfig{GitHubConfigURL: server.URL + "/" + a.Organization, PersonalAccessToken: c.InstallationToken}, options...)
	if err != nil {
		t.Fatal("fixture SDK construction failed")
	}
	return &SDKAPI{client: client, rest: httpClient, baseURL: server.URL, approval: a, credentials: c, options: options}
}

func TestObserveSDKRunnerIdentityAndProvenance(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		status     int
		outcome    observationOutcome
		good       bool
	}{
		{"exact", `{"id":8,"name":"fixture-runner","runnerScaleSetId":7}`, 200, observationPresent, true},
		{"not-found", `{"typeName":"AgentNotFoundException","message":"synthetic-secret"}`, 404, observationNotFound, true},
		{"forbidden-category", `{"typeName":"AgentNotFoundException","message":"synthetic-secret"}`, 403, observationUnresolved, false},
		{"server-category", `{"typeName":"AgentNotFoundException","message":"synthetic-secret"}`, 500, observationUnresolved, false},
		{"generic404", `{"message":"AgentNotFoundException synthetic-secret"}`, 404, observationUnresolved, false},
		{"nil", `null`, 200, observationUnresolved, false},
		{"wrong-id", `{"id":9,"name":"fixture-runner","runnerScaleSetId":7}`, 200, observationUnresolved, false},
		{"wrong-name", `{"id":8,"name":"other","runnerScaleSetId":7}`, 200, observationUnresolved, false},
		{"wrong-set", `{"id":8,"name":"fixture-runner","runnerScaleSetId":9}`, 200, observationUnresolved, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			api := observationFixture(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "GET" || r.URL.Path != "/tenant/_apis/distributedtask/pools/0/agents/8" || r.URL.Query().Get("api-version") != "6.0-preview" {
					t.Error("wrong SDK target or name fallback")
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			})
			got, err := api.observeSDKRunner(context.Background(), 8, "fixture-runner", 7)
			if (err == nil) != tc.good || got.Response.Outcome != tc.outcome || got.Response.Status != tc.status {
				t.Fatalf("observation mismatch: outcome=%q status=%d error=%v", got.Response.Outcome, got.Response.Status, err)
			}
			if tc.name == "exact" && (got.ID != 8 || got.Name != "fixture-runner" || got.ScaleSetID != 7) {
				t.Fatal("SDK facts lost")
			}
			assertObservationSecretSafe(t, got, err)
		})
	}
}
func assertObservationSecretSafe(t *testing.T, got any, err error) {
	t.Helper()
	data, _ := json.Marshal(got)
	if strings.Contains(string(data), "synthetic-secret") || (err != nil && strings.Contains(err.Error(), "synthetic-secret")) {
		t.Fatal("raw remote data escaped")
	}
}
func observationRun(a Approval) map[string]any {
	private := !a.GroupPolicy.AllowsPublicRepositories()
	repo := map[string]any{"id": a.RepositoryID, "private": private, "fork": false}
	head := map[string]any{"id": a.RepositoryID, "private": private, "fork": false}
	return map[string]any{"id": a.WorkflowRunID, "head_sha": a.WorkflowSHA, "head_branch": "main", "event": "workflow_dispatch", "status": "in_progress", "path": a.WorkflowPath + "@main", "run_attempt": 1, "actor": map[string]any{"id": a.WorkflowActorID}, "repository": repo, "head_repository": head}
}
func approvedReusableWorkflowRun(a Approval) map[string]any {
	run := observationRun(a)
	if a.GroupPolicy.Version >= 2 {
		parts := strings.Split(a.GroupPolicy.Workflow, "@")
		if len(parts) == 2 {
			run["referenced_workflows"] = []any{map[string]any{"path": a.GroupPolicy.Workflow, "sha": parts[1]}}
		}
	}
	return run
}
func observationJob(a Approval) map[string]any {
	return map[string]any{"id": int64(9007199254740995), "run_id": a.WorkflowRunID, "run_attempt": 1, "head_sha": a.WorkflowSHA, "status": "completed", "conclusion": "success", "runner_id": int64(9007199254740993), "runner_name": "fixture-runner", "runner_group_id": a.RunnerGroupID}
}
func TestObserveRESTExactFacts(t *testing.T) {
	a := approval()
	api := observationFixture(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Error("REST observation wrote")
		}
		var body any
		token := credentials(a).VerificationToken
		switch r.URL.Path {
		case "/orgs/fixture-org/actions/runners/9007199254740993":
			token = credentials(a).InstallationToken
			body = map[string]any{"id": int64(9007199254740993), "name": "fixture-runner", "status": "online", "busy": false}
		case "/repos/fixture-org/canary/actions/runs/5":
			body = observationRun(a)
		case "/repos/fixture-org/canary/actions/runs/5/attempts/1/jobs":
			if r.URL.Query().Get("per_page") != "2" || r.URL.Query().Get("page") != "1" {
				t.Error("unbounded attempt lookup")
			}
			body = map[string]any{"total_count": 1, "jobs": []any{observationJob(a)}}
		case "/repos/fixture-org/canary/actions/jobs/9007199254740995":
			body = observationJob(a)
		default:
			t.Error("unexpected REST endpoint")
			w.WriteHeader(500)
			return
		}
		if r.Header.Get("Authorization") != "Bearer "+token || r.Header.Get("X-GitHub-Api-Version") != "2022-11-28" {
			t.Error("REST authority/version mismatch")
		}
		_ = json.NewEncoder(w).Encode(body)
	})
	runner, err := api.observeRESTRunner(context.Background(), 9007199254740993, "fixture-runner")
	if err != nil || runner.ID != 9007199254740993 || runner.Busy == nil || *runner.Busy || runner.Response.Outcome != observationPresent {
		t.Error("REST runner facts unavailable")
	}
	job, err := api.observeRESTJob(context.Background(), 1, 0)
	if err != nil || job.ID != 9007199254740995 || job.RunnerID == nil || *job.RunnerID != 9007199254740993 || job.Attempt != 1 || job.Conclusion == nil || *job.Conclusion != "success" {
		t.Error("exact attempt/job facts unavailable or conflated")
	}
}

func TestVerifyRunRequiresExactApprovedActor(t *testing.T) {
	a := approval()
	a.WorkflowRef = "refs/heads/main"
	for _, tc := range []struct {
		name   string
		mutate func(map[string]any)
	}{
		{name: "mismatched actor", mutate: func(run map[string]any) { run["actor"].(map[string]any)["id"] = int64(74) }},
		{name: "missing actor", mutate: func(run map[string]any) { delete(run, "actor") }},
		{name: "zero actor", mutate: func(run map[string]any) { run["actor"].(map[string]any)["id"] = int64(0) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := observationRun(a)
			tc.mutate(body)
			api := observationFixture(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.URL.Path != "/repos/fixture-org/canary/actions/runs/5" {
					t.Errorf("unexpected verification request: %s %s", r.Method, r.URL.Path)
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(body)
			})
			if err := api.VerifyRun(context.Background(), a, a.WorkflowRunID); err == nil {
				t.Fatal("accepted a workflow run without the exact approved actor")
			}
		})
	}
}

func TestVerifyRunAcceptsGitHubWorkflowRunResponseShape(t *testing.T) {
	a := approval()
	a.WorkflowRef = "refs/heads/release/v1"
	run := observationRun(a)
	run["path"] = a.WorkflowPath + "@main"
	run["head_branch"] = "release/v1"
	run["status"] = "in_progress"
	api := observationFixture(t, func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(run)
	})
	if err := api.VerifyRun(context.Background(), a, a.WorkflowRunID); err != nil {
		t.Fatalf("valid GitHub workflow-run response was rejected: %v", err)
	}
}

func TestVerifyRunRejectsBareWorkflowPathWithoutDefinitionRef(t *testing.T) {
	a := approval()
	a.WorkflowRef = "refs/heads/main"
	run := observationRun(a)
	run["path"] = a.WorkflowPath
	api := observationFixture(t, func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(run)
	})
	if err := api.VerifyRun(context.Background(), a, a.WorkflowRunID); err == nil {
		t.Fatal("accepted a workflow run with no workflow-definition ref")
	}
}

func TestVerifyRunRequiresExactPinnedReusableWorkflowReference(t *testing.T) {
	a := approval()
	calleeSHA := strings.Repeat("d", 40)
	a.GroupPolicy = handoff.GroupPolicy{
		Version:        2,
		OrganizationID: 101,
		Workflow:       a.Organization + "/" + a.Repository + "/.github/workflows/runner.yml@" + calleeSHA,
	}
	for _, tc := range []struct {
		name   string
		mutate func(map[string]any)
	}{
		{name: "exact pinned callee", mutate: func(run map[string]any) {
			run["referenced_workflows"] = []any{map[string]any{"path": a.GroupPolicy.Workflow, "sha": calleeSHA}}
		}},
		{name: "missing references", mutate: func(map[string]any) {}},
		{name: "empty references", mutate: func(run map[string]any) { run["referenced_workflows"] = []any{} }},
		{name: "mutable callee ref", mutate: func(run map[string]any) {
			run["referenced_workflows"] = []any{map[string]any{"path": strings.Split(a.GroupPolicy.Workflow, "@")[0] + "@main", "sha": calleeSHA}}
		}},
		{name: "wrong callee sha", mutate: func(run map[string]any) {
			run["referenced_workflows"] = []any{map[string]any{"path": a.GroupPolicy.Workflow, "sha": strings.Repeat("e", 40)}}
		}},
		{name: "extra workflow", mutate: func(run map[string]any) {
			run["referenced_workflows"] = []any{
				map[string]any{"path": a.GroupPolicy.Workflow, "sha": calleeSHA},
				map[string]any{"path": a.GroupPolicy.Workflow, "sha": calleeSHA},
			}
		}},
		{name: "unknown reference field", mutate: func(run map[string]any) {
			run["referenced_workflows"] = []any{map[string]any{"path": a.GroupPolicy.Workflow, "sha": calleeSHA, "source": "fixture"}}
		}},
		{name: "present ref field", mutate: func(run map[string]any) {
			run["referenced_workflows"] = []any{map[string]any{"path": a.GroupPolicy.Workflow, "sha": calleeSHA, "ref": "refs/heads/main"}}
		}},
		{name: "case alias", mutate: func(run map[string]any) {
			run["referenced_workflows"] = []any{map[string]any{"path": a.GroupPolicy.Workflow, "sha": calleeSHA}}
			run["Referenced_Workflows"] = []any{map[string]any{"path": a.GroupPolicy.Workflow, "sha": calleeSHA}}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			run := observationRun(a)
			tc.mutate(run)
			api := observationFixture(t, func(w http.ResponseWriter, r *http.Request) {
				_ = json.NewEncoder(w).Encode(run)
			})
			err := api.VerifyRun(context.Background(), a, a.WorkflowRunID)
			if tc.name == "exact pinned callee" {
				if err != nil {
					t.Fatalf("exact pinned callee was rejected: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatal("accepted an absent, mutable, mismatched or ambiguous reusable-workflow reference")
			}
		})
	}
}

func TestVerifyRunRejectsUnboundRefAndInactiveRun(t *testing.T) {
	for _, tc := range []struct {
		name        string
		workflowRef string
		mutate      func(map[string]any)
	}{
		{name: "wrong branch", workflowRef: "refs/heads/main", mutate: func(run map[string]any) { run["head_branch"] = "release" }},
		{name: "missing branch", workflowRef: "refs/heads/main", mutate: func(run map[string]any) { delete(run, "head_branch") }},
		{name: "queued", workflowRef: "refs/heads/main", mutate: func(run map[string]any) { run["status"] = "queued" }},
		{name: "completed", workflowRef: "refs/heads/main", mutate: func(run map[string]any) { run["status"] = "completed" }},
		{name: "cancelled", workflowRef: "refs/heads/main", mutate: func(run map[string]any) { run["status"] = "cancelled" }},
		{name: "missing status", workflowRef: "refs/heads/main", mutate: func(run map[string]any) { delete(run, "status") }},
		{name: "branch tag collision", workflowRef: "refs/tags/main", mutate: func(map[string]any) {}},
		{name: "pull ref", workflowRef: "refs/pull/17/merge", mutate: func(map[string]any) {}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := approval()
			a.WorkflowRef = tc.workflowRef
			run := observationRun(a)
			run["head_branch"] = "main"
			run["status"] = "in_progress"
			tc.mutate(run)
			api := observationFixture(t, func(w http.ResponseWriter, r *http.Request) {
				_ = json.NewEncoder(w).Encode(run)
			})
			if err := api.VerifyRun(context.Background(), a, a.WorkflowRunID); err == nil {
				t.Fatal("accepted a workflow run with unbound ref or inactive status")
			}
		})
	}
}

func TestVerifyRunRejectsMalformedWorkflowPathSuffix(t *testing.T) {
	for _, tc := range []struct {
		name string
		path string
	}{
		{name: "missing suffix", path: ".github/workflows/canary.yml"},
		{name: "empty suffix", path: ".github/workflows/canary.yml@"},
		{name: "forbidden character", path: ".github/workflows/canary.yml@main?other"},
		{name: "double dot", path: ".github/workflows/canary.yml@release/../main"},
		{name: "empty component", path: ".github/workflows/canary.yml@release//main"},
		{name: "hidden component", path: ".github/workflows/canary.yml@.hidden"},
		{name: "lock suffix", path: ".github/workflows/canary.yml@main.lock"},
		{name: "control character", path: ".github/workflows/canary.yml@main\x00other"},
		{name: "wrong file", path: ".github/workflows/other.yml@main"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := approval()
			a.WorkflowRef = "refs/heads/main"
			run := observationRun(a)
			run["path"] = tc.path
			run["head_branch"] = "main"
			run["status"] = "in_progress"
			api := observationFixture(t, func(w http.ResponseWriter, r *http.Request) {
				_ = json.NewEncoder(w).Encode(run)
			})
			if err := api.VerifyRun(context.Background(), a, a.WorkflowRunID); err == nil {
				t.Fatalf("accepted malformed or mismatched workflow path %q", tc.path)
			}
		})
	}
}

func TestApprovalRequiresBranchRefForWorkflowRun(t *testing.T) {
	for _, ref := range []string{"", "refs/tags/main", "refs/pull/17/merge"} {
		t.Run(ref, func(t *testing.T) {
			a := approval()
			a.WorkflowRef = ref
			if err := a.Validate(time.Now()); err == nil {
				t.Fatalf("accepted unsupported workflow run ref %q", ref)
			}
		})
	}
}
