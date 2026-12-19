package enrollment

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/1XP-AI/gh-runnerd/experiments/g02-auth/handoff"
)

func publicEnvironmentGrant() reviewedWorkflowGrant {
	grant := workflowGrantFixture()
	grant.Request.Version = 2
	grant.Request.Source = handoff.ReusableCalleeSource
	grant.Request.Callee = handoff.CalleeIdentity{Repository: grant.Request.Repository, WorkflowPath: ".github/workflows/callee.yml", SHA: strings.Repeat("d", 40)}
	grant.GroupPolicy = handoff.GroupPolicy{
		Version:                          3,
		OrganizationID:                   grant.OrganizationID,
		Workflow:                         grant.Request.Repository + "/" + grant.Request.Callee.WorkflowPath + "@" + grant.Request.Callee.SHA,
		RepositoryVisibility:             "public",
		EnvironmentName:                  "g01-public-canary-approval",
		EnvironmentReviewerID:            74,
		EnvironmentAdditionalReviewerIDs: []int64{75, 76},
		EnvironmentPreventSelfReview:     true,
		EnvironmentProtectedBranches:     true,
		EnvironmentBranchRef:             "refs/heads/main",
	}
	return grant
}

func publicEnvironmentRunJSON(t *testing.T, grant reviewedWorkflowGrant) string {
	t.Helper()
	owner := strings.Split(grant.Request.Repository, "/")[0]
	repo := map[string]any{"id": grant.RepositoryID, "full_name": grant.Request.Repository, "private": false, "fork": false, "owner": map[string]any{"id": grant.OrganizationID, "login": owner}}
	callee := grant.Request.Callee
	run := map[string]any{
		"id": grant.Request.WorkflowRunID, "head_sha": grant.Request.WorkflowSHA, "head_branch": "main",
		"path": grant.Request.WorkflowPath + "@main", "event": "workflow_dispatch", "status": "in_progress",
		"run_attempt": 1, "actor": map[string]any{"id": grant.WorkflowActorID}, "repository": repo, "head_repository": repo,
		"referenced_workflows": []any{map[string]any{"path": callee.Repository + "/" + callee.WorkflowPath + "@" + callee.SHA, "sha": callee.SHA}},
	}
	data, err := json.Marshal(run)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestPublicFreeWorkflowObserverRequiresExactEnvironmentApproval(t *testing.T) {
	for _, fault := range []string{"", "environment-name", "missing-reviewer", "wrong-reviewer", "duplicate-reviewer", "unlisted-reviewer", "team-reviewer", "self-review-enabled", "extra-rule", "unprotected-branch", "custom-branch", "no-approval", "rejected", "wrong-environment", "wrong-approver", "self-approved", "duplicate-approval", "extra-environment", "reviewers-reordered", "additional-approver", "multiple-valid-approvers"} {
		t.Run(fault, func(t *testing.T) {
			grant := publicEnvironmentGrant()
			var paths []string
			transport := transportFunc(func(r *http.Request) (*http.Response, error) {
				paths = append(paths, r.URL.Path)
				switch r.URL.Path {
				case workflowRunPath(grant.Request.Repository, grant.Request.WorkflowRunID):
					return response(http.StatusOK, publicEnvironmentRunJSON(t, grant)), nil
				case "/repos/" + grant.Request.Repository + "/environments/" + grant.GroupPolicy.EnvironmentName:
					reviewers := []any{
						map[string]any{"type": "User", "reviewer": map[string]any{"id": int64(74)}},
						map[string]any{"type": "User", "reviewer": map[string]any{"id": int64(75)}},
						map[string]any{"type": "User", "reviewer": map[string]any{"id": int64(76)}},
					}
					environment := map[string]any{
						"id": 1001, "name": grant.GroupPolicy.EnvironmentName,
						"protection_rules": []any{
							map[string]any{"type": "required_reviewers", "prevent_self_review": true, "reviewers": reviewers},
							map[string]any{"type": "branch_policy"},
						},
						"deployment_branch_policy": map[string]any{"protected_branches": true, "custom_branch_policies": false},
					}
					if fault == "environment-name" {
						environment["name"] = "other"
					}
					if fault == "missing-reviewer" {
						environment["protection_rules"].([]any)[0].(map[string]any)["reviewers"] = []any{}
					}
					if fault == "wrong-reviewer" {
						environment["protection_rules"].([]any)[0].(map[string]any)["reviewers"] = []any{map[string]any{"type": "User", "reviewer": map[string]any{"id": 77}}}
					}
					if fault == "duplicate-reviewer" {
						environment["protection_rules"].([]any)[0].(map[string]any)["reviewers"] = append(reviewers, map[string]any{"type": "User", "reviewer": map[string]any{"id": int64(76)}})
					}
					if fault == "unlisted-reviewer" {
						environment["protection_rules"].([]any)[0].(map[string]any)["reviewers"] = append(reviewers, map[string]any{"type": "User", "reviewer": map[string]any{"id": int64(77)}})
					}
					if fault == "team-reviewer" {
						reviewers[0].(map[string]any)["type"] = "Team"
					}
					if fault == "reviewers-reordered" {
						reviewers = []any{reviewers[2], reviewers[0], reviewers[1]}
						environment["protection_rules"].([]any)[0].(map[string]any)["reviewers"] = reviewers
					}
					if fault == "self-review-enabled" {
						environment["protection_rules"].([]any)[0].(map[string]any)["prevent_self_review"] = false
					}
					if fault == "extra-rule" {
						environment["protection_rules"] = append(environment["protection_rules"].([]any), map[string]any{"type": "wait_timer"})
					}
					branch := environment["deployment_branch_policy"].(map[string]any)
					if fault == "unprotected-branch" {
						branch["protected_branches"] = false
					}
					if fault == "custom-branch" {
						branch["custom_branch_policies"] = true
					}
					data, _ := json.Marshal(environment)
					return response(http.StatusOK, string(data)), nil
				case "/repos/" + grant.Request.Repository + "/actions/runs/7/approvals":
					approval := map[string]any{"state": "approved", "environments": []any{map[string]any{"id": 1001, "name": grant.GroupPolicy.EnvironmentName}}, "user": map[string]any{"id": int64(75)}}
					approvals := []any{approval}
					switch fault {
					case "no-approval":
						approvals = []any{}
					case "rejected":
						approval["state"] = "rejected"
					case "wrong-environment":
						approval["environments"] = []any{map[string]any{"id": 1002, "name": grant.GroupPolicy.EnvironmentName}}
					case "wrong-approver":
						approval["user"] = map[string]any{"id": 77}
					case "self-approved":
						approval["user"] = map[string]any{"id": grant.WorkflowActorID}
					case "duplicate-approval":
						approvals = append(approvals, approval)
					case "extra-environment":
						approval["environments"] = append(approval["environments"].([]any), map[string]any{"id": 1002, "name": "other"})
					case "additional-approver":
						approval["user"] = map[string]any{"id": int64(76)}
					case "multiple-valid-approvers":
						second := map[string]any{"state": "approved", "environments": []any{map[string]any{"id": 1001, "name": grant.GroupPolicy.EnvironmentName}}, "user": map[string]any{"id": int64(76)}}
						approvals = append(approvals, second)
					}
					data, _ := json.Marshal(approvals)
					return response(http.StatusOK, string(data)), nil
				default:
					return response(http.StatusNotFound, `{"message":"not found"}`), nil
				}
			})
			observer := newWorkflowRunObserver(transport)
			_, err := observer.observe(context.Background(), grant, "synthetic-observation-token")
			wantAccepted := fault == "" || fault == "additional-approver" || fault == "multiple-valid-approvers" || fault == "reviewers-reordered"
			if (err == nil) != wantAccepted {
				t.Fatalf("observation accepted=%v want=%v", err == nil, wantAccepted)
			}
			if wantAccepted && (len(paths) != 3 || paths[1] != "/repos/"+grant.Request.Repository+"/environments/"+grant.GroupPolicy.EnvironmentName || paths[2] != "/repos/"+grant.Request.Repository+"/actions/runs/7/approvals") {
				t.Fatalf("public approval read set = %v", paths)
			}
		})
	}
}
