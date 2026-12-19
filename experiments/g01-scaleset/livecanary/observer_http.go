package livecanary

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/1XP-AI/gh-runnerd/experiments/g02-auth/handoff"
)

func unresolvedResponse(endpoint string) observationResponse {
	return observationResponse{Endpoint: endpoint, Outcome: observationUnresolved}
}

func (a *SDKAPI) observationContext(ctx context.Context, verification bool) (context.Context, context.CancelFunc, error) {
	now := time.Now()
	if a.approval.Validate(now) != nil || a.credentials.validate(a.approval, now) != nil || ctx.Err() != nil {
		return nil, nil, ErrApproval
	}
	if verification && (len(a.credentials.VerificationToken) < 20 || len(a.credentials.VerificationToken) > 1024 || a.credentials.VerificationToken == a.credentials.InstallationToken || strings.ContainsAny(a.credentials.VerificationToken, "\r\n\x00")) {
		return nil, nil, ErrApproval
	}
	deadline := now.Add(operationTimeout)
	if a.approval.ExpiresAt.Before(deadline) {
		deadline = a.approval.ExpiresAt
	}
	if a.credentials.ExpiresAt.Before(deadline) {
		deadline = a.credentials.ExpiresAt
	}
	bounded, cancel := context.WithDeadline(ctx, deadline)
	return bounded, cancel, nil
}

// Unlike the existing fault harness get(), this new reader rejects ambiguous
// JSON keys while accepting unrelated forward-compatible GitHub fields.
func (a *SDKAPI) observationGET(ctx context.Context, path, token, endpoint string, target any) (observationResponse, error) {
	out := unresolvedResponse(endpoint)
	if a.rest == nil || ctx.Err() != nil || !a.credentials.ExpiresAt.After(time.Now()) {
		return out, ErrRemote
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.baseURL+path, nil)
	if err != nil {
		return out, ErrRemote
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	resp, err := a.rest.Do(req)
	if err != nil {
		return out, ErrRemote
	}
	out.Status = resp.StatusCode
	data, readErr := io.ReadAll(io.LimitReader(resp.Body, responseBodyLimit+1))
	closeErr := resp.Body.Close()
	if readErr != nil || closeErr != nil || int64(len(data)) > responseBodyLimit || ctx.Err() != nil {
		return out, ErrRemote
	}
	if resp.StatusCode == http.StatusNotFound {
		out.Outcome = observationNotFound
		return out, nil
	}
	if resp.StatusCode != http.StatusOK || len(resp.Header.Values("Link")) != 0 {
		return out, ErrRemote
	}
	if !uniqueKeys(json.NewDecoder(bytes.NewReader(data))) || json.Unmarshal(data, target) != nil {
		return out, ErrRemote
	}
	return out, nil
}

type observedRepository struct {
	ID      int64 `json:"id"`
	Private *bool `json:"private"`
	Fork    *bool `json:"fork"`
}

type observedEnvironmentReviewer struct {
	Type     string `json:"type"`
	Reviewer struct {
		ID int64 `json:"id"`
	} `json:"reviewer"`
}

type observedEnvironmentRule struct {
	Type              string                        `json:"type"`
	PreventSelfReview *bool                         `json:"prevent_self_review"`
	Reviewers         []observedEnvironmentReviewer `json:"reviewers"`
}

type observedEnvironment struct {
	ID              int64                     `json:"id"`
	Name            string                    `json:"name"`
	ProtectionRules []observedEnvironmentRule `json:"protection_rules"`
	BranchPolicy    *struct {
		ProtectedBranches    *bool `json:"protected_branches"`
		CustomBranchPolicies *bool `json:"custom_branch_policies"`
	} `json:"deployment_branch_policy"`
}

type observedEnvironmentApproval struct {
	State        *string `json:"state"`
	Environments []struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	} `json:"environments"`
	User *struct {
		ID int64 `json:"id"`
	} `json:"user"`
}

func matchesObservedPublicEnvironment(environment observedEnvironment, policy handoff.GroupPolicy) bool {
	expectedReviewerIDs := policy.RequiredEnvironmentReviewerIDs()
	if policy.Version != 3 || !policy.AllowsPublicRepositories() || len(expectedReviewerIDs) == 0 || environment.ID < 1 || environment.Name != policy.EnvironmentName || len(environment.ProtectionRules) != 2 || environment.BranchPolicy == nil || environment.BranchPolicy.ProtectedBranches == nil || !*environment.BranchPolicy.ProtectedBranches || environment.BranchPolicy.CustomBranchPolicies == nil || *environment.BranchPolicy.CustomBranchPolicies {
		return false
	}
	var reviewerRule, branchRule bool
	for _, rule := range environment.ProtectionRules {
		switch rule.Type {
		case "required_reviewers":
			if reviewerRule || rule.PreventSelfReview == nil || !*rule.PreventSelfReview || len(rule.Reviewers) != len(expectedReviewerIDs) {
				return false
			}
			observedReviewerIDs := make([]int64, 0, len(rule.Reviewers))
			seen := make(map[int64]struct{}, len(rule.Reviewers))
			for _, reviewer := range rule.Reviewers {
				id := reviewer.Reviewer.ID
				if reviewer.Type != "User" || id < 1 {
					return false
				}
				if _, duplicate := seen[id]; duplicate {
					return false
				}
				seen[id] = struct{}{}
				observedReviewerIDs = append(observedReviewerIDs, id)
			}
			slices.Sort(observedReviewerIDs)
			if !slices.Equal(observedReviewerIDs, expectedReviewerIDs) {
				return false
			}
			reviewerRule = true
		case "branch_policy":
			if branchRule {
				return false
			}
			branchRule = true
		default:
			return false
		}
	}
	return reviewerRule && branchRule
}

func matchesObservedPublicApproval(approvals []observedEnvironmentApproval, environmentID int64, policy handoff.GroupPolicy, actorID int64) bool {
	if policy.Version != 3 || !policy.AllowsPublicRepositories() || environmentID < 1 || len(policy.RequiredEnvironmentReviewerIDs()) == 0 || actorID < 1 || len(approvals) == 0 {
		return false
	}
	seen := make(map[int64]struct{}, len(approvals))
	for _, approval := range approvals {
		if approval.State == nil || *approval.State != "approved" || approval.User == nil || !policy.AllowsEnvironmentReviewer(approval.User.ID) || approval.User.ID == actorID || len(approval.Environments) != 1 || approval.Environments[0].ID != environmentID || approval.Environments[0].Name != policy.EnvironmentName {
			return false
		}
		if _, duplicate := seen[approval.User.ID]; duplicate {
			return false
		}
		seen[approval.User.ID] = struct{}{}
	}
	return true
}

func (r observedRepository) policyValue() repository {
	return repository{ID: r.ID, Private: r.Private != nil && *r.Private, Fork: r.Fork != nil && *r.Fork}
}
func (a *SDKAPI) observeApprovedRun(ctx context.Context) (observationResponse, error) {
	return a.observeApprovedRunFor(ctx, a.approval, a.approval.WorkflowRunID)
}

func (a *SDKAPI) observeApprovedRunFor(ctx context.Context, approval Approval, id int64) (observationResponse, error) {
	var wire struct {
		ID                  int64              `json:"id"`
		HeadSHA             string             `json:"head_sha"`
		HeadBranch          string             `json:"head_branch"`
		Event               string             `json:"event"`
		Status              string             `json:"status"`
		Path                string             `json:"path"`
		ReferencedWorkflows json.RawMessage    `json:"referenced_workflows"`
		RunAttempt          int                `json:"run_attempt"`
		Actor               workflowActor      `json:"actor"`
		Repository          observedRepository `json:"repository"`
		HeadRepository      observedRepository `json:"head_repository"`
	}
	out, err := a.observationGET(ctx, workflowRunAPIPath(approval, id), a.credentials.VerificationToken, "rest_run", &wire)
	if err != nil || out.Outcome == observationNotFound {
		return out, err
	}
	run := workflowRun{ID: wire.ID, HeadSHA: wire.HeadSHA, HeadBranch: wire.HeadBranch, Event: wire.Event, Status: wire.Status, Path: wire.Path, RunAttempt: wire.RunAttempt, Actor: wire.Actor, Repository: wire.Repository.policyValue(), HeadRepository: wire.HeadRepository.policyValue()}
	if wire.Repository.Private == nil || wire.Repository.Fork == nil || wire.HeadRepository.Private == nil || wire.HeadRepository.Fork == nil ||
		!matchesApprovedRun(approval, id, run) ||
		(approval.GroupPolicy.Version >= 2 && !matchesApprovedReusableWorkflowReference(wire.ReferencedWorkflows, approval)) {
		return out, ErrRemote
	}
	if approval.GroupPolicy.Version == 3 {
		environmentPath := "/repos/" + approval.Organization + "/" + approval.Repository + "/environments/" + url.PathEscape(approval.GroupPolicy.EnvironmentName)
		var environment observedEnvironment
		environmentResult, err := a.observationGET(ctx, environmentPath, a.credentials.VerificationToken, "rest_environment", &environment)
		if err != nil || environmentResult.Status != http.StatusOK || !matchesObservedPublicEnvironment(environment, approval.GroupPolicy) {
			return out, ErrRemote
		}
		var approvals []observedEnvironmentApproval
		approvalPath := workflowRunAPIPath(approval, id) + "/approvals"
		approvalResult, err := a.observationGET(ctx, approvalPath, a.credentials.VerificationToken, "rest_environment_approvals", &approvals)
		if err != nil || approvalResult.Status != http.StatusOK || !matchesObservedPublicApproval(approvals, environment.ID, approval.GroupPolicy, approval.WorkflowActorID) {
			return out, ErrRemote
		}
	}
	return out, nil
}

// A v2 group policy pins a reusable callee by full commit SHA. The workflow-run
// response must contain exactly that immutable reference before the controller
// may admit the run; a mutable ref or an omitted/ambiguous array is not proof.
func matchesApprovedReusableWorkflowReference(raw json.RawMessage, approval Approval) bool {
	if (approval.GroupPolicy.Version != 2 && approval.GroupPolicy.Version != 3) || len(raw) == 0 || !uniqueKeys(json.NewDecoder(bytes.NewReader(raw))) {
		return false
	}
	var entries []json.RawMessage
	if json.Unmarshal(raw, &entries) != nil || len(entries) != 1 {
		return false
	}
	var reference map[string]json.RawMessage
	if !uniqueKeys(json.NewDecoder(bytes.NewReader(entries[0]))) || json.Unmarshal(entries[0], &reference) != nil || len(reference) != 2 {
		return false
	}
	for key := range reference {
		if key != "path" && key != "sha" {
			return false
		}
	}
	var path, observedSHA string
	if json.Unmarshal(reference["path"], &path) != nil || json.Unmarshal(reference["sha"], &observedSHA) != nil {
		return false
	}
	expected := approval.GroupPolicy.Workflow
	parts := strings.Split(expected, "@")
	return len(parts) == 2 && sha.MatchString(parts[1]) && path == expected && observedSHA == parts[1]
}

// A context-local collector sees only this exact SDK target GET, not its token
// bootstrap or another invocation. It retains no URL, body or header values.
type runnerResponseKey struct{}
type runnerResponseCapture struct {
	suffix        string
	mu            sync.Mutex
	count, status int
}

func captureRunnerResponse(req *http.Request, status int) {
	c, _ := req.Context().Value(runnerResponseKey{}).(*runnerResponseCapture)
	if c == nil || req.Method != http.MethodGet || !strings.HasSuffix(req.URL.Path, c.suffix) || req.URL.EscapedPath() != req.URL.Path || req.URL.Fragment != "" {
		return
	}
	q := req.URL.Query()
	if len(q) != 1 || len(q["api-version"]) != 1 || q.Get("api-version") != "6.0-preview" {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.count++
	c.status = status
}
func (c *runnerResponseCapture) result() (int, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.status, c.count == 1
}
