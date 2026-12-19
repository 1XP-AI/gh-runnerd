package enrollment

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/1XP-AI/gh-runnerd/experiments/g02-auth/handoff"
)

// The observer has only one fixed-origin, read-only operation. It holds neither
// management credentials nor APIs for issuing them.
type workflowRunObserver struct{ client *http.Client }

func newWorkflowRunObserver(fixture http.RoundTripper) *workflowRunObserver {
	return &workflowRunObserver{client: newBrokerHTTPClient(fixture)}
}

type workflowRunObservation struct {
	ID             int64            `json:"id"`
	HeadSHA        string           `json:"head_sha"`
	HeadBranch     string           `json:"head_branch"`
	Event          string           `json:"event"`
	Status         string           `json:"status"`
	Path           string           `json:"path"`
	RunAttempt     int              `json:"run_attempt"`
	Actor          workflowRunActor `json:"actor"`
	Repository     brokerRepository `json:"repository"`
	HeadRepository brokerRepository `json:"head_repository"`
}

type workflowRunActor struct {
	ID int64 `json:"id"`
}

type workflowEnvironmentReviewer struct {
	Type     string `json:"type"`
	Reviewer struct {
		ID int64 `json:"id"`
	} `json:"reviewer"`
}

type workflowEnvironmentProtectionRule struct {
	Type              string                        `json:"type"`
	PreventSelfReview *bool                         `json:"prevent_self_review"`
	Reviewers         []workflowEnvironmentReviewer `json:"reviewers"`
}

type workflowEnvironmentObservation struct {
	ID                     int64                               `json:"id"`
	Name                   string                              `json:"name"`
	ProtectionRules        []workflowEnvironmentProtectionRule `json:"protection_rules"`
	DeploymentBranchPolicy *struct {
		ProtectedBranches    *bool `json:"protected_branches"`
		CustomBranchPolicies *bool `json:"custom_branch_policies"`
	} `json:"deployment_branch_policy"`
}

type workflowApprovalObservation struct {
	State        *string `json:"state"`
	Environments []struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	} `json:"environments"`
	User *struct {
		ID int64 `json:"id"`
	} `json:"user"`
}

func matchesPublicEnvironmentPolicy(observed workflowEnvironmentObservation, policy handoff.GroupPolicy) bool {
	expectedReviewerIDs := policy.RequiredEnvironmentReviewerIDs()
	if policy.Version != 3 || !policy.AllowsPublicRepositories() || len(expectedReviewerIDs) == 0 || observed.ID < 1 || observed.Name != policy.EnvironmentName || len(observed.ProtectionRules) != 2 || observed.DeploymentBranchPolicy == nil || observed.DeploymentBranchPolicy.ProtectedBranches == nil || !*observed.DeploymentBranchPolicy.ProtectedBranches || observed.DeploymentBranchPolicy.CustomBranchPolicies == nil || *observed.DeploymentBranchPolicy.CustomBranchPolicies {
		return false
	}
	var reviewerRule, branchRule bool
	for _, rule := range observed.ProtectionRules {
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

func matchesPublicEnvironmentApproval(observed []workflowApprovalObservation, environmentID int64, policy handoff.GroupPolicy, actorID int64) bool {
	if policy.Version != 3 || !policy.AllowsPublicRepositories() || environmentID < 1 || len(policy.RequiredEnvironmentReviewerIDs()) == 0 || actorID < 1 || len(observed) == 0 {
		return false
	}
	seen := make(map[int64]struct{}, len(observed))
	for _, approval := range observed {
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

func workflowRunPath(repository string, runID int64) string {
	return "/repos/" + repository + "/actions/runs/" + strconv.FormatInt(runID, 10)
}

// The REST path includes the workflow-definition ref after '@'. It can differ
// from the dispatched branch, which is bound independently through head_branch.
func brokerWorkflowRunPathMatches(observedPath, expectedPath string) bool {
	prefix := expectedPath + "@"
	if !strings.HasPrefix(observedPath, prefix) {
		return false
	}
	return validBrokerWorkflowRunPathRef(strings.TrimPrefix(observedPath, prefix))
}

func validBrokerWorkflowRunPathRef(ref string) bool {
	if ref == "" || ref == "@" || strings.Contains(ref, "..") || strings.Contains(ref, "@{") || strings.Contains(ref, "//") || strings.HasPrefix(ref, "/") || strings.HasSuffix(ref, "/") || strings.HasSuffix(ref, ".") {
		return false
	}
	for _, char := range ref {
		if char <= 0x20 || char == 0x7f || strings.ContainsRune("~^:?*[\\", char) {
			return false
		}
	}
	for _, component := range strings.Split(ref, "/") {
		if component == "" || strings.HasPrefix(component, ".") || strings.HasSuffix(component, ".lock") {
			return false
		}
	}
	return true
}

// Both observed grants and controller verification require an exact approved
// branch; an empty or unsupported ref must not disable branch binding.
func (r workflowRunObservation) matches(a BrokerApproval, runID int64, sha, path, ref string, actorID int64) bool {
	return actorID > 0 && r.Actor.ID == actorID && r.ID == runID && r.HeadSHA == sha && brokerWorkflowRunPathMatches(r.Path, path) && r.Event == "workflow_dispatch" && r.Status == "in_progress" && r.RunAttempt == 1 && r.Repository.matches(a) && r.HeadRepository.matches(a) && brokerWorkflowRunHeadBranchMatchesRef(r.HeadBranch, ref)
}

func (o *workflowRunObserver) observe(ctx context.Context, grant reviewedWorkflowGrant, token string) (workflowRunObservation, error) {
	var run workflowRunObservation
	if ctx == nil || ctx.Err() != nil || o == nil || o.client == nil || !grant.valid() || !validBrokerToken(token) || len(token) > 1024 {
		return run, errBroker
	}
	parts := strings.Split(grant.Request.Repository, "/")
	a := BrokerApproval{Organization: parts[0], Repository: parts[1], OrganizationID: grant.OrganizationID, RepositoryID: grant.RepositoryID, GroupPolicy: grant.GroupPolicy}
	api := brokerAPI{client: o.client}
	var target any = &run
	var raw json.RawMessage
	if grant.Request.Version == 2 {
		target = &raw
	}
	if api.call(ctx, "GET", workflowRunPath(grant.Request.Repository, grant.Request.WorkflowRunID), "Bearer "+token, nil, 200, target) != nil || ctx.Err() != nil {
		return workflowRunObservation{}, errBroker
	}
	if grant.Request.Version == 2 && (decodeBrokerJSON(raw, &run, false) != nil || !exactWorkflowAuthorityKeys(raw) || !matchesReusableReference(raw, grant)) {
		return workflowRunObservation{}, errBroker
	}
	if !run.matches(a, grant.Request.WorkflowRunID, grant.Request.WorkflowSHA, grant.Request.WorkflowPath, grant.Request.WorkflowRef, grant.WorkflowActorID) {
		return workflowRunObservation{}, errBroker
	}
	if grant.GroupPolicy.Version == 3 {
		if ctx.Err() != nil {
			return workflowRunObservation{}, errBroker
		}
		environmentPath := "/repos/" + grant.Request.Repository + "/environments/" + url.PathEscape(grant.GroupPolicy.EnvironmentName)
		var environment workflowEnvironmentObservation
		if api.call(ctx, "GET", environmentPath, "Bearer "+token, nil, 200, &environment) != nil || !matchesPublicEnvironmentPolicy(environment, grant.GroupPolicy) {
			return workflowRunObservation{}, errBroker
		}
		var approvals []workflowApprovalObservation
		approvalPath := workflowRunPath(grant.Request.Repository, grant.Request.WorkflowRunID) + "/approvals"
		if api.call(ctx, "GET", approvalPath, "Bearer "+token, nil, 200, &approvals) != nil || !matchesPublicEnvironmentApproval(approvals, environment.ID, grant.GroupPolicy, grant.WorkflowActorID) {
			return workflowRunObservation{}, errBroker
		}
	}
	return run, nil
}

// Require each authority field by its exact JSON spelling before using the
// decoded values. decodeBrokerJSON already rejects folded duplicates; this
// check also rejects a singleton alias and null values, including false fields.
func exactWorkflowAuthorityKeys(raw json.RawMessage) bool {
	object := func(data json.RawMessage, keys ...string) (map[string]json.RawMessage, bool) {
		var fields map[string]json.RawMessage
		if json.Unmarshal(data, &fields) != nil || fields == nil {
			return nil, false
		}
		for _, key := range keys {
			value, ok := fields[key]
			if !ok || string(value) == "null" {
				return nil, false
			}
		}
		return fields, true
	}
	run, ok := object(raw, "id", "head_sha", "head_branch", "event", "status", "path", "run_attempt", "actor", "repository", "head_repository")
	if !ok {
		return false
	}
	if _, ok := object(run["actor"], "id"); !ok {
		return false
	}
	for _, key := range []string{"repository", "head_repository"} {
		repo, ok := object(run[key], "id", "full_name", "private", "fork", "owner")
		if !ok {
			return false
		}
		if _, ok := object(repo["owner"], "id", "login"); !ok {
			return false
		}
	}
	return true
}

// The only reviewed referenced entry is the exact same-repository immutable callee.
// A ref, even if apparently equivalent, has not been reviewed.
func matchesReusableReference(raw json.RawMessage, grant reviewedWorkflowGrant) bool {
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil {
		return false
	}
	for key := range fields {
		if strings.EqualFold(key, "referenced_workflows") && key != "referenced_workflows" {
			return false
		}
	}
	var entries []json.RawMessage
	value, ok := fields["referenced_workflows"]
	if !ok || json.Unmarshal(value, &entries) != nil || len(entries) != 1 {
		return false
	}
	var entry map[string]json.RawMessage
	if json.Unmarshal(entries[0], &entry) != nil || len(entry) != 2 {
		return false
	}
	var path, sha string
	if json.Unmarshal(entry["path"], &path) != nil || json.Unmarshal(entry["sha"], &sha) != nil {
		return false
	}
	callee := grant.Request.Callee
	return path == callee.Repository+"/"+callee.WorkflowPath+"@"+callee.SHA && sha == callee.SHA
}
