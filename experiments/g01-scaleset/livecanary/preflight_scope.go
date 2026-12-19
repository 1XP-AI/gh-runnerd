package livecanary

import (
	"net/url"
	"strconv"
)

func workflowRunAPIPath(approval Approval, id int64) string {
	return "/repos/" + approval.Organization + "/" + approval.Repository + "/actions/runs/" + strconv.FormatInt(id, 10)
}

func scopedWorkflowRunVerificationRequests(approval Approval, baseURL string, credentials Credentials) map[string]string {
	runPath := workflowRunAPIPath(approval, approval.WorkflowRunID)
	paths := []string{runPath}
	if approval.GroupPolicy.Version == 3 {
		paths = append(paths,
			"/repos/"+approval.Organization+"/"+approval.Repository+"/environments/"+url.PathEscape(approval.GroupPolicy.EnvironmentName),
			runPath+"/approvals",
		)
	}
	permitted := make(map[string]string, len(paths))
	token := workflowReadToken(approval, credentials)
	for _, path := range paths {
		permitted["GET "+baseURL+path] = "Bearer " + token
	}
	return permitted
}

// scopedPreflightRequests mirrors SDKAPI.Preflight's complete read set and
// keeps workflow-run verification on its separate read-only token.
func scopedPreflightRequests(approval Approval, baseURL string, credentials Credentials) map[string]string {
	group := "/orgs/" + approval.Organization + "/actions/runner-groups/" + strconv.Itoa(approval.RunnerGroupID)
	paths := []string{visibleRunnerGroupsPath(approval), group, group + "/repositories?per_page=100"}
	if approval.ManagementScope == "" {
		paths = append(paths, "/installation/repositories?per_page=100", "/repos/"+approval.Organization+"/"+approval.Repository)
	}
	permitted := make(map[string]string, len(paths))
	for _, path := range paths {
		permitted["GET "+baseURL+path] = "Bearer " + credentials.InstallationToken
	}
	if approval.GroupPolicy.Version >= 2 {
		for request, authorization := range scopedWorkflowRunVerificationRequests(approval, baseURL, credentials) {
			permitted[request] = authorization
		}
	}
	return permitted
}
