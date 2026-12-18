package livecanary

import (
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/1XP-AI/gh-runnerd/experiments/g02-auth/handoff"
)

var component = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,99}$`)
var nonce = regexp.MustCompile(`^[a-f0-9]{32}$`)
var sha = regexp.MustCompile(`^[a-f0-9]{40}$`)
var actionsHost = regexp.MustCompile(`^[a-z0-9-]+(?:\.[a-z0-9-]+)*\.actions\.githubusercontent\.com$`)
var workflowPath = regexp.MustCompile(`^\.github/workflows/[a-zA-Z0-9_-]+\.ya?ml$`)
var phases = []string{"create", "before-ack", "after-ack", "before-acquire", "acquire-loss", "jit-loss", "drain", "inspect", "cleanup", "session-replacement", "before-jit"}

// GitHub's workflow-run REST path can omit the workflow-definition ref. This
// verifier rejects a bare path because it does not provide that authority
// field. The suffix is a ref, not an immutable workflow-source commit; the
// head fields bind the dispatch ref and commit but do not replace a separate
// caller-source proof.
func workflowRunPathMatches(path, expectedPath string) bool {
	prefix := expectedPath + "@"
	if !strings.HasPrefix(path, prefix) {
		return false
	}
	return validWorkflowRunPathRef(strings.TrimPrefix(path, prefix))
}

func validWorkflowRunPathRef(ref string) bool {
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

// head_branch only identifies branch refs. Tags and pull refs are rejected
// because the REST field cannot disambiguate them from a same-named branch.
func workflowRunHeadBranchMatchesRef(headBranch, approvedRef string) bool {
	const prefix = "refs/heads/"
	if headBranch == "" || !strings.HasPrefix(approvedRef, prefix) || !handoff.ValidWorkflowRef(approvedRef) {
		return false
	}
	return headBranch == strings.TrimPrefix(approvedRef, prefix)
}

func (a Approval) setName() string    { return "g01-" + a.OwnerNonce }
func (a Approval) workerName() string { return a.setName() + "-worker-1" }

func (a Approval) Validate(now time.Time) error {
	if a.RetainScaleSet && ((a.GroupPolicy.Version != 2 && a.GroupPolicy.Version != 3) || a.WorkflowRunID <= 0 || a.WorkflowRef == "") {
		return ErrApproval
	}
	if a.WorkflowRunID > 0 && !strings.HasPrefix(a.WorkflowRef, "refs/heads/") {
		return ErrApproval
	}
	if a.WorkflowRunID < 0 || (a.WorkflowRunID == 0 && a.WorkflowActorID != 0) || (a.WorkflowRunID > 0 && a.WorkflowActorID <= 0) {
		return ErrApproval
	}
	if !a.GroupPolicy.Valid(a.Organization+"/"+a.Repository, a.WorkflowPath) {
		return ErrApproval
	}
	if a.ManagementScope != "" && a.ManagementScope != organizationOnlyManagementScope {
		return ErrApproval
	}
	if a.AppID <= 0 || a.InstallationID <= 0 {
		return ErrApproval
	}
	if a.Organization == ".." {
		return ErrApproval
	}
	if !component.MatchString(a.Organization) || !component.MatchString(a.Repository) || !component.MatchString(a.Controller) || a.Organization == "." || a.Repository == "." || a.Repository == ".." || a.RepositoryID <= 0 || a.RunnerGroupID <= 0 || !nonce.MatchString(a.OwnerNonce) || !sha.MatchString(a.HarnessSHA) || !sha.MatchString(a.WorkflowSHA) || (a.WorkflowRef != "" && !handoff.ValidWorkflowRef(a.WorkflowRef)) || !workflowPath.MatchString(a.WorkflowPath) || !a.ExpiresAt.After(now) || a.ExpiresAt.After(now.Add(24*time.Hour)) || len(a.ActionsHosts) == 0 || len(a.ActionsHosts) > 8 || len(a.Phases) == 0 || len(a.Phases) > len(phases) {
		return ErrApproval
	}
	seen := map[string]bool{}
	for _, h := range a.ActionsHosts {
		if !actionsHost.MatchString(h) || strings.Contains(h, "..") || seen[h] {
			return ErrApproval
		}
		seen[h] = true
	}
	seen = map[string]bool{}
	for _, p := range a.Phases {
		if !slices.Contains(phases, p) || seen[p] {
			return ErrApproval
		}
		seen[p] = true
		if p != "create" && p != "inspect" && p != "cleanup" && p != "jit-loss" && a.WorkflowRunID <= 0 {
			return ErrApproval
		}
	}
	return nil
}
