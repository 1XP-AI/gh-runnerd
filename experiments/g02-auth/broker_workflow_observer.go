package enrollment

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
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

// An empty ref retains the pre-existing unattested verification behavior.
// Observation and attested corroboration always supply an exact branch ref.
func (r workflowRunObservation) matches(a BrokerApproval, runID int64, sha, path, ref string, actorID int64) bool {
	return actorID > 0 && r.Actor.ID == actorID && r.ID == runID && r.HeadSHA == sha && brokerWorkflowRunPathMatches(r.Path, path) && r.Event == "workflow_dispatch" && r.Status == "in_progress" && r.RunAttempt == 1 && r.Repository.matches(a) && r.HeadRepository.matches(a) && (ref == "" || brokerWorkflowRunHeadBranchMatchesRef(r.HeadBranch, ref))
}

func (o *workflowRunObserver) observe(ctx context.Context, grant reviewedWorkflowGrant, token string) (workflowRunObservation, error) {
	var run workflowRunObservation
	if ctx == nil || ctx.Err() != nil || o == nil || o.client == nil || !grant.valid() || !validBrokerToken(token) || len(token) > 1024 {
		return run, errBroker
	}
	parts := strings.Split(grant.Request.Repository, "/")
	a := BrokerApproval{Organization: parts[0], Repository: parts[1], OrganizationID: grant.OrganizationID, RepositoryID: grant.RepositoryID}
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
