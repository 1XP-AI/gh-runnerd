package livecanary

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/1XP-AI/gh-runnerd/experiments/g02-auth/handoff"
	"github.com/actions/scaleset"
	"github.com/google/uuid"
)

func credentials(a Approval) Credentials {
	c := Credentials{ManagementScope: a.ManagementScope, InstallationToken: "synthetic-installation-token", VerificationToken: "synthetic-actions-read-token", AppID: a.AppID, InstallationID: a.InstallationID, Organization: a.Organization, ExpiresAt: time.Now().Add(time.Hour), SelfHostedRunners: "write", Metadata: "read"}
	if a.ManagementScope == organizationOnlyManagementScope {
		c.Metadata = ""
	}
	return c
}

func publicFixtureGroupPolicy(a Approval) handoff.GroupPolicy {
	return handoff.GroupPolicy{
		Version:                          3,
		OrganizationID:                   101,
		Workflow:                         a.Organization + "/" + a.Repository + "/.github/workflows/runner.yml@" + strings.Repeat("d", 40),
		RepositoryVisibility:             "public",
		EnvironmentName:                  "g01-public-canary-approval",
		EnvironmentReviewerID:            74,
		EnvironmentAdditionalReviewerIDs: []int64{75, 76},
		EnvironmentPreventSelfReview:     true,
		EnvironmentProtectedBranches:     true,
		EnvironmentBranchRef:             "refs/heads/main",
	}
}

func TestAuthoritySplitAndPolicyRejection(t *testing.T) {
	for _, fault := range []string{"", "public", "other-repo", "all-repos", "default-group", "public-group", "other-group-repo", "additional-visible-group", "workflow-sha", "workflow-repo", "workflow-event"} {
		t.Run(fault, func(t *testing.T) {
			a := approval()
			c := credentials(a)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				repo := map[string]any{"id": a.RepositoryID, "full_name": a.Organization + "/" + a.Repository, "private": true, "fork": false}
				if fault == "public" {
					repo["private"] = false
				}
				if fault == "other-repo" {
					repo["id"] = 99
				}
				var body any
				wantToken := c.InstallationToken
				switch {
				case r.URL.Path == "/installation/repositories":
					body = map[string]any{"total_count": 1, "repositories": []any{repo}}
				case strings.Contains(r.URL.Path, "/actions/runs/"):
					wantToken = c.VerificationToken
					sha, event := a.WorkflowSHA, "workflow_dispatch"
					if fault == "workflow-sha" {
						sha = strings.Repeat("3", 40)
					}
					if fault == "workflow-event" {
						event = "pull_request"
					}
					if fault == "workflow-repo" {
						repo["id"] = 99
					}
					body = map[string]any{"id": a.WorkflowRunID, "head_sha": sha, "head_branch": "main", "path": a.WorkflowPath + "@main", "event": event, "status": "in_progress", "run_attempt": 1, "actor": map[string]any{"id": a.WorkflowActorID}, "repository": repo, "head_repository": repo}
				case strings.HasSuffix(r.URL.Path, "/repositories"):
					if fault == "other-group-repo" {
						repo["id"] = 99
					}
					body = map[string]any{"total_count": 1, "repositories": []any{repo}}
				case r.URL.Path == "/orgs/"+a.Organization+"/actions/runner-groups" && r.URL.Query().Get("visible_to_repository") == a.Repository:
					groups := []any{map[string]any{"id": a.RunnerGroupID}}
					if fault == "additional-visible-group" {
						groups = append(groups, map[string]any{"id": 1})
					}
					body = map[string]any{"total_count": len(groups), "runner_groups": groups}
				case strings.Contains(r.URL.Path, "/runner-groups/"):
					visibility := "selected"
					if fault == "all-repos" {
						visibility = "all"
					}
					body = map[string]any{"id": a.RunnerGroupID, "visibility": visibility, "default": fault == "default-group", "allows_public_repositories": fault == "public-group", "inherited": false}
				default:
					body = repo
				}
				if r.Method != http.MethodGet || r.Header.Get("Authorization") != "Bearer "+wantToken {
					t.Error("authority crossed endpoint boundary or preflight wrote")
				}
				_ = json.NewEncoder(w).Encode(body)
			}))
			defer server.Close()
			api := &SDKAPI{rest: server.Client(), baseURL: server.URL, approval: a, credentials: c}
			err := api.Preflight(context.Background(), a)
			if strings.HasPrefix(fault, "workflow-") {
				if err != nil {
					t.Fatal(err)
				}
				err = api.VerifyRun(context.Background(), a, a.WorkflowRunID)
			}
			if (err == nil) != (fault == "") {
				t.Fatal("remote approval boundary failed")
			}
		})
	}
}

func TestPublicFreePreflightRequiresPublicRepositoryGroupAndApproval(t *testing.T) {
	for _, fault := range []string{"", "app-token-workflow-reads", "private-installation", "private-current", "missing-visibility", "public-group-disabled", "default-group", "private-run", "no-approval", "wrong-reviewer", "self-review-enabled", "unprotected-branch", "additional-reviewer", "multiple-approvers"} {
		t.Run(fault, func(t *testing.T) {
			a := approval()
			calleeSHA := strings.Repeat("d", 40)
			a.GroupPolicy = handoff.GroupPolicy{
				Version: 3, OrganizationID: 101,
				Workflow:             a.Organization + "/" + a.Repository + "/.github/workflows/runner.yml@" + calleeSHA,
				RepositoryVisibility: "public", EnvironmentName: "g01-public-canary-approval", EnvironmentReviewerID: 74, EnvironmentAdditionalReviewerIDs: []int64{75, 76},
				EnvironmentPreventSelfReview: true, EnvironmentProtectedBranches: true, EnvironmentBranchRef: "refs/heads/main",
			}
			c := credentials(a)
			if fault == "app-token-workflow-reads" {
				c.VerificationToken = ""
			}
			groupPath := "/orgs/" + a.Organization + "/actions/runner-groups/" + fmt.Sprint(a.RunnerGroupID)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				verify := strings.Contains(r.URL.Path, "/actions/runs/") || strings.Contains(r.URL.Path, "/environments/")
				wantToken := c.InstallationToken
				if verify && c.VerificationToken != "" {
					wantToken = c.VerificationToken
				}
				if r.Method != http.MethodGet || r.Header.Get("Authorization") != "Bearer "+wantToken {
					t.Errorf("unexpected read authority: %s %s", r.Method, r.URL.Path)
				}
				repo := map[string]any{"id": a.RepositoryID, "full_name": a.Organization + "/" + a.Repository, "private": false, "fork": false}
				if (fault == "private-run" && strings.Contains(r.URL.Path, "/actions/runs/") && !strings.HasSuffix(r.URL.Path, "/approvals")) || (fault == "private-installation" && r.URL.Path == "/installation/repositories") || (fault == "private-current" && r.URL.Path == "/repos/"+a.Organization+"/"+a.Repository) {
					repo["private"] = true
				}
				group := map[string]any{"id": a.RunnerGroupID, "visibility": "selected", "default": fault == "default-group", "allows_public_repositories": fault != "public-group-disabled", "inherited": false, "restricted_to_workflows": true, "selected_workflows": []string{a.GroupPolicy.Workflow}}
				var body any
				switch {
				case r.URL.Path == workflowRunAPIPath(a, a.WorkflowRunID):
					body = map[string]any{"id": a.WorkflowRunID, "head_sha": a.WorkflowSHA, "head_branch": "main", "path": a.WorkflowPath + "@main", "event": "workflow_dispatch", "status": "in_progress", "run_attempt": 1, "actor": map[string]any{"id": a.WorkflowActorID}, "repository": repo, "head_repository": repo, "referenced_workflows": []any{map[string]any{"path": a.GroupPolicy.Workflow, "sha": calleeSHA}}}
				case r.URL.Path == "/repos/"+a.Organization+"/"+a.Repository+"/environments/"+a.GroupPolicy.EnvironmentName:
					preventSelfReview, protected := true, true
					if fault == "self-review-enabled" {
						preventSelfReview = false
					}
					if fault == "unprotected-branch" {
						protected = false
					}
					reviewers := []any{}
					for _, reviewerID := range a.GroupPolicy.RequiredEnvironmentReviewerIDs() {
						reviewers = append(reviewers, map[string]any{"type": "User", "reviewer": map[string]any{"id": reviewerID}})
					}
					body = map[string]any{"id": 1001, "name": a.GroupPolicy.EnvironmentName, "protection_rules": []any{map[string]any{"type": "required_reviewers", "prevent_self_review": preventSelfReview, "reviewers": reviewers}, map[string]any{"type": "branch_policy"}}, "deployment_branch_policy": map[string]any{"protected_branches": protected, "custom_branch_policies": false}}
				case r.URL.Path == workflowRunAPIPath(a, a.WorkflowRunID)+"/approvals":
					if fault == "no-approval" {
						body = []any{}
					} else {
						reviewerID := int64(75)
						if fault == "wrong-reviewer" {
							reviewerID = 77
						}
						approval := map[string]any{"state": "approved", "environments": []any{map[string]any{"id": 1001, "name": a.GroupPolicy.EnvironmentName}}, "user": map[string]any{"id": reviewerID}}
						body = []any{approval}
						if fault == "additional-reviewer" {
							approval["user"] = map[string]any{"id": int64(76)}
						}
						if fault == "multiple-approvers" {
							body = append(body.([]any), map[string]any{"state": "approved", "environments": []any{map[string]any{"id": 1001, "name": a.GroupPolicy.EnvironmentName}}, "user": map[string]any{"id": int64(76)}})
						}
					}
				case r.URL.Path == "/installation/repositories":
					if fault == "missing-visibility" {
						delete(repo, "private")
					}
					body = map[string]any{"total_count": 1, "repositories": []any{repo}}
				case r.URL.Path == "/repos/"+a.Organization+"/"+a.Repository:
					body = repo
				case r.URL.Path == "/orgs/"+a.Organization+"/actions/runner-groups" && r.URL.Query().Get("visible_to_repository") == a.Repository:
					body = map[string]any{"total_count": 1, "runner_groups": []any{map[string]any{"id": a.RunnerGroupID}}}
				case r.URL.Path == groupPath:
					body = group
				case r.URL.Path == groupPath+"/repositories":
					body = map[string]any{"total_count": 1, "repositories": []any{repo}}
				default:
					t.Errorf("unexpected preflight read: %s", r.URL.Path)
					http.NotFound(w, r)
					return
				}
				_ = json.NewEncoder(w).Encode(body)
			}))
			defer server.Close()
			api := &SDKAPI{rest: server.Client(), baseURL: server.URL, approval: a, credentials: c}
			err := api.Preflight(context.Background(), a)
			wantAccepted := fault == "" || fault == "app-token-workflow-reads" || fault == "additional-reviewer" || fault == "multiple-approvers"
			if (err == nil) != wantAccepted {
				t.Fatalf("public preflight accepted=%v want=%v", err == nil, wantAccepted)
			}
		})
	}
}

func TestCredentialValidationAllowsInstallationTokenForPublicV3WorkflowReadsOnly(t *testing.T) {
	a := approval()
	a.Phases = []string{"before-ack"}
	c := credentials(a)
	c.VerificationToken = ""
	if err := c.validate(a, time.Now()); err == nil {
		t.Fatal("private profile accepted missing workflow verification credential")
	}
	a.GroupPolicy = publicFixtureGroupPolicy(a)
	c = credentials(a)
	c.VerificationToken = ""
	if err := c.validate(a, time.Now()); err != nil {
		t.Fatalf("public v3 profile rejected installation-token workflow reads: %v", err)
	}
}

func TestPreflightRejectsAdditionalVisibleRunnerGroups(t *testing.T) {
	for _, scope := range []string{"", organizationOnlyManagementScope} {
		t.Run(scope, func(t *testing.T) {
			a := approval()
			a.ManagementScope = scope
			c := credentials(a)
			var visibleGroupReads, targetGroupReads int
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.Header.Get("Authorization") != "Bearer "+c.InstallationToken {
					t.Errorf("preflight request crossed read-only management boundary: %s %s", r.Method, r.URL.Path)
				}
				repo := map[string]any{"id": a.RepositoryID, "full_name": a.Organization + "/" + a.Repository, "private": true, "fork": false, "owner": map[string]any{"login": a.Organization}}
				switch {
				case r.URL.Path == "/installation/repositories":
					_ = json.NewEncoder(w).Encode(map[string]any{"total_count": 1, "repositories": []any{repo}})
				case r.URL.Path == "/repos/"+a.Organization+"/"+a.Repository:
					_ = json.NewEncoder(w).Encode(repo)
				case r.URL.Path == "/orgs/"+a.Organization+"/actions/runner-groups" && r.URL.Query().Get("visible_to_repository") == a.Repository:
					visibleGroupReads++
					_ = json.NewEncoder(w).Encode(map[string]any{"total_count": 2, "runner_groups": []any{map[string]any{"id": 1}, map[string]any{"id": a.RunnerGroupID}}})
				case r.URL.Path == "/orgs/"+a.Organization+"/actions/runner-groups/"+fmt.Sprint(a.RunnerGroupID):
					targetGroupReads++
					_ = json.NewEncoder(w).Encode(map[string]any{"id": a.RunnerGroupID, "visibility": "selected", "default": false, "allows_public_repositories": false, "inherited": false, "restricted_to_workflows": true, "selected_workflows": []string{a.GroupPolicy.Workflow}})
				case strings.HasSuffix(r.URL.Path, "/repositories"):
					_ = json.NewEncoder(w).Encode(map[string]any{"total_count": 1, "repositories": []any{repo}})
				default:
					t.Errorf("unexpected preflight read: %s", r.URL.Path)
					http.NotFound(w, r)
				}
			}))
			defer server.Close()
			api := &SDKAPI{rest: server.Client(), baseURL: server.URL, approval: a, credentials: c}
			if err := api.Preflight(context.Background(), a); err == nil {
				t.Fatal("preflight accepted a repository-visible runner group outside the approved group")
			}
			if visibleGroupReads != 1 {
				t.Fatalf("visible runner-group reads = %d, want 1", visibleGroupReads)
			}
			if targetGroupReads != 0 {
				t.Fatalf("continued into approved-group checks after finding extra visible groups: reads=%d", targetGroupReads)
			}
		})
	}
}

func TestPreflightRejectsDuplicateKeysAtEachAuthorityRead(t *testing.T) {
	a := approval()
	prefix := "/orgs/" + a.Organization + "/actions/runner-groups/" + fmt.Sprint(a.RunnerGroupID)
	visiblePath := "/orgs/" + a.Organization + "/actions/runner-groups"
	repoPath := "/repos/" + a.Organization + "/" + a.Repository
	repo := fmt.Sprintf(`{"id":%d,"full_name":%q,"private":true,"fork":false,"future":{"large":1e999}}`, a.RepositoryID, a.Organization+"/"+a.Repository)
	group := fmt.Sprintf(`{"id":%d,"visibility":"selected","default":false,"allows_public_repositories":false,"inherited":false}`, a.RunnerGroupID)
	visibleGroups := fmt.Sprintf(`{"total_count":1,"runner_groups":[{"id":%d}]}`, a.RunnerGroupID)
	for _, tc := range []struct {
		name      string
		path      string
		body      string
		wantCalls int
	}{
		{name: "installation repository", path: "/installation/repositories", body: fmt.Sprintf(`{"total_count":1,"repositories":[{"id":%d,"id":%d,"full_name":%q,"private":true,"fork":false}]}`, a.RepositoryID, a.RepositoryID, a.Organization+"/"+a.Repository), wantCalls: 1},
		{name: "repository details", path: repoPath, body: strings.Replace(repo, `"private":true`, `"private":true,"private":true`, 1), wantCalls: 2},
		{name: "visible runner groups", path: visiblePath, body: strings.Replace(visibleGroups, `"total_count":1`, `"total_count":1,"total_count":1`, 1), wantCalls: 3},
		{name: "runner group policy", path: prefix, body: strings.Replace(group, `"visibility":"selected"`, `"visibility":"selected","visibility":"selected"`, 1), wantCalls: 4},
		{name: "group repository membership", path: prefix + "/repositories", body: fmt.Sprintf(`{"total_count":1,"repositories":[{"id":%d,"id":%d,"full_name":%q,"private":true,"fork":false}]}`, a.RepositoryID, a.RepositoryID, a.Organization+"/"+a.Repository), wantCalls: 5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := credentials(a)
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				if r.Method != http.MethodGet || r.Header.Get("Authorization") != "Bearer "+c.InstallationToken {
					t.Error("preflight crossed the read-only installation-token boundary")
				}
				switch r.URL.Path {
				case "/installation/repositories":
					if tc.path == r.URL.Path {
						_, _ = io.WriteString(w, tc.body)
						return
					}
					_, _ = io.WriteString(w, fmt.Sprintf(`{"total_count":1,"repositories":[%s]}`, repo))
				case repoPath:
					if tc.path == r.URL.Path {
						_, _ = io.WriteString(w, tc.body)
						return
					}
					_, _ = io.WriteString(w, repo)
				case visiblePath:
					if tc.path == r.URL.Path {
						_, _ = io.WriteString(w, tc.body)
						return
					}
					_, _ = io.WriteString(w, visibleGroups)
				case prefix:
					if tc.path == r.URL.Path {
						_, _ = io.WriteString(w, tc.body)
						return
					}
					_, _ = io.WriteString(w, group)
				case prefix + "/repositories":
					if tc.path == r.URL.Path {
						_, _ = io.WriteString(w, tc.body)
						return
					}
					_, _ = io.WriteString(w, fmt.Sprintf(`{"total_count":1,"repositories":[%s]}`, repo))
				default:
					http.NotFound(w, r)
				}
			}))
			defer server.Close()
			api := &SDKAPI{rest: server.Client(), baseURL: server.URL, approval: a, credentials: c}
			if err := api.Preflight(context.Background(), a); err == nil {
				t.Fatal("ambiguous authority response was accepted")
			}
			if calls != tc.wantCalls {
				t.Fatalf("preflight continued after ambiguous %s response: calls=%d want=%d", tc.name, calls, tc.wantCalls)
			}
		})
	}
}

type preflightDrainProbe struct {
	*SDKAPI
	drainCalls int
}

func (p *preflightDrainProbe) drainGetScaleSet(context.Context, int, *baselineWireCapture) (*scaleset.RunnerScaleSet, error) {
	p.drainCalls++
	return nil, ErrRemote
}

func TestPreflightRejectsCompleteResponseWhenBodyCloseFailsBeforeDrain(t *testing.T) {
	a := approval()
	a.Phases = append(a.Phases, "drain")
	c := credentials(a)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		repo := map[string]any{"id": a.RepositoryID, "full_name": a.Organization + "/" + a.Repository, "private": true, "fork": false}
		var body any
		switch {
		case r.URL.Path == "/installation/repositories":
			body = map[string]any{"total_count": 1, "repositories": []any{repo}}
		case strings.HasSuffix(r.URL.Path, "/repositories"):
			body = map[string]any{"total_count": 1, "repositories": []any{repo}}
		case strings.Contains(r.URL.Path, "/runner-groups/"):
			body = map[string]any{"id": a.RunnerGroupID, "visibility": "selected", "default": false, "allows_public_repositories": false, "inherited": false}
		default:
			body = repo
		}
		if r.Method != http.MethodGet || r.Header.Get("Authorization") != "Bearer "+c.InstallationToken {
			t.Error("authority crossed endpoint boundary or preflight wrote")
		}
		_ = json.NewEncoder(w).Encode(body)
	}))
	defer server.Close()

	client := server.Client()
	client.Transport = sdkResponseBodyFaultRoundTripper{
		inner:    client.Transport,
		path:     "/installation/repositories",
		closeErr: io.ErrClosedPipe,
	}
	api := &preflightDrainProbe{
		SDKAPI: &SDKAPI{rest: client, baseURL: server.URL, approval: a, credentials: c},
	}
	j := &memoryJournal{events: append([]Event(nil), drainReplayPrefix()[:3]...)}
	d := Driver{Approval: a, Journal: j, API: api}
	if err := d.runForTest(context.Background(), "drain"); !errors.Is(err, ErrApproval) {
		t.Fatalf("preflight body close error = %v, want approval rejection", err)
	}
	if api.drainCalls != 0 {
		t.Fatalf("body close error entered drain snapshot: calls=%d", api.drainCalls)
	}
	if len(j.Events()) != 3 {
		t.Fatalf("body close error appended drain phase: events=%d, want 3", len(j.Events()))
	}
}

func TestCredentialAttestationMismatchAndExpiredTokenRejected(t *testing.T) {
	for _, fault := range []string{"app", "installation", "org", "permission", "expiry", "same-token"} {
		t.Run(fault, func(t *testing.T) {
			a := approval()
			c := credentials(a)
			switch fault {
			case "app":
				c.AppID++
			case "installation":
				c.InstallationID++
			case "org":
				c.Organization = "other"
			case "permission":
				c.SelfHostedRunners = "read"
			case "expiry":
				c.ExpiresAt = time.Now()
			case "same-token":
				c.VerificationToken = c.InstallationToken
			}
			if _, err := NewSDKAPI(a, c); err == nil {
				t.Fatal("wrong broker authority accepted")
			}
		})
	}
}

func TestValidDrainSessionWireRequiresExactQueueAuthorization(t *testing.T) {
	a := approval()
	token := strings.Repeat("q", 24)
	other := strings.Repeat("w", 24)
	zero, one := 0, 1
	wireStats := &baselineStatistics{Available: &zero, Acquired: &zero, Assigned: &zero, Running: &zero, Registered: &one, Busy: &zero, Idle: &one}
	sdkStats := &scaleset.RunnerScaleSetStatistic{TotalAvailableJobs: 0, TotalAcquiredJobs: 0, TotalAssignedJobs: 0, TotalRunningJobs: 0, TotalRegisteredRunners: 1, TotalBusyRunners: 0, TotalIdleRunners: 1}
	set := &scaleset.RunnerScaleSet{
		ID: 7, Name: a.setName(), RunnerGroupID: a.RunnerGroupID,
		Labels:        []scaleset.Label{{Name: a.setName()}},
		RunnerSetting: scaleset.RunnerSetting{DisableUpdate: true}, Statistics: sdkStats,
	}
	sessionID := uuid.MustParse("00000000-0000-4000-8000-000000000031")
	session := scaleset.RunnerScaleSetSession{
		SessionID: sessionID, OwnerName: a.setName(), MessageQueueURL: "https://fixture.actions.githubusercontent.com/queue",
		MessageQueueAccessToken: token, RunnerScaleSet: set, Statistics: sdkStats,
	}
	wire := &baselineSessionFacts{
		SessionID: sessionID.String(), Owner: a.setName(), Statistics: wireStats, NestedStatistics: wireStats,
		NestedSet: true, SetID: 7, SetName: a.setName(), GroupID: a.RunnerGroupID,
		queueURL: session.MessageQueueURL, authorization: token,
	}
	if !validDrainSessionWire(a, a.ActionsHosts, 7, a.setName(), wire, session) {
		t.Fatal("matching queue authorization rejected")
	}
	wire.authorization = other
	if validDrainSessionWire(a, a.ActionsHosts, 7, a.setName(), wire, session) {
		t.Fatal("different queue authorization accepted")
	}
	wire.authorization = ""
	if validDrainSessionWire(a, a.ActionsHosts, 7, a.setName(), wire, session) {
		t.Fatal("missing queue authorization accepted")
	}
}

func TestTransportRejectsPlaintextOffHostAndProxyBeforeNetwork(t *testing.T) {
	a := approval()
	api, err := NewSDKAPI(a, credentials(a))
	if err != nil {
		t.Fatal(err)
	}
	transport := api.rest.Transport.(*http.Transport)
	for _, target := range []string{"http://api.github.com:443/path", "https://evil.example/path", "https://api.github.com:444/path", "https://user:password@api.github.com/path"} {
		req, _ := http.NewRequest(http.MethodGet, target, nil)
		if _, err := transport.Proxy(req); err == nil {
			t.Fatal("unsafe authenticated destination accepted")
		}
	}
	for _, address := range []string{"evil.example:443", "127.0.0.1:443", "api.github.com:80"} {
		if conn, err := transport.DialContext(context.Background(), "tcp", address); err == nil {
			conn.Close()
			t.Fatal("unsafe network destination accepted")
		}
	}
	req, _ := http.NewRequest(http.MethodGet, "https://api.github.com/path", nil)
	if proxy, err := transport.Proxy(req); err != nil || proxy != nil {
		t.Fatal("direct approved HTTPS refused or proxy used")
	}
	if api.rest.CheckRedirect(req, nil) != http.ErrUseLastResponse {
		t.Fatal("redirect may forward credentials")
	}
}

func TestNewSDKAPIFreezesApprovalHostSlices(t *testing.T) {
	a := approval()
	api, err := NewSDKAPI(a, credentials(a))
	if err != nil {
		t.Fatal("SDK construction failed")
	}
	approvedHost := a.ActionsHosts[0]
	a.ActionsHosts[0] = "attacker.example"
	a.Phases[0] = "unexpected-phase"

	if api.approval.ActionsHosts[0] != approvedHost || api.approval.Phases[0] != "create" {
		t.Fatal("SDK API retained caller-owned approval slices")
	}
	if got := api.sessionQueueHosts(); len(got) != 1 || got[0] != approvedHost {
		t.Fatal("session queue allowlist changed with caller-owned approval")
	}
	for _, tc := range []struct {
		host string
		want bool
	}{
		{host: approvedHost, want: true},
		{host: "attacker.example", want: false},
	} {
		req, _ := http.NewRequest(http.MethodGet, "https://"+tc.host+"/path", nil)
		_, err := api.physical.Proxy(req)
		if (err == nil) != tc.want {
			t.Fatalf("transport proxy decision for %q: err=%v, want allowed=%t", tc.host, err, tc.want)
		}
	}
}

func TestHTTPErrorsDoNotReturnSecretResponseBody(t *testing.T) {
	for _, status := range []int{401, 403, 429, 500} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				w.WriteHeader(status)
				_, _ = w.Write([]byte("synthetic-secret-body"))
			}))
			defer server.Close()
			a := approval()
			api := &SDKAPI{rest: server.Client(), baseURL: server.URL, approval: a, credentials: credentials(a)}
			err := api.Preflight(context.Background(), a)
			if err == nil || strings.Contains(err.Error(), "synthetic-secret") || calls != 1 {
				t.Fatal("unsafe error output or automatic HTTP retry")
			}
		})
	}
}
