package livecanary

import (
	"strconv"
)

func workflowRunAPIPath(approval Approval, id int64) string {
	return "/repos/" + approval.Organization + "/" + approval.Repository + "/actions/runs/" + strconv.FormatInt(id, 10)
}

// scopedPreflightRequests mirrors SDKAPI.Preflight's complete read set and
// keeps workflow-run verification on its separate read-only token.
func scopedPreflightRequests(approval Approval, baseURL string, credentials Credentials) map[string]string {
	group := "/orgs/" + approval.Organization + "/actions/runner-groups/" + strconv.Itoa(approval.RunnerGroupID)
	paths := []string{visibleRunnerGroupsPath(approval), group, group + "/repositories?per_page=100"}
	if approval.ManagementScope == "" {
		paths = append(paths, "/installation/repositories?per_page=100", "/repos/"+approval.Organization+"/"+approval.Repository)
	}
	runPath := workflowRunAPIPath(approval, approval.WorkflowRunID)
	if approval.GroupPolicy.Version == 2 {
		paths = append(paths, runPath)
	}
	permitted := make(map[string]string, len(paths))
	for _, path := range paths {
		token := credentials.InstallationToken
		if approval.GroupPolicy.Version == 2 && path == runPath {
			token = credentials.VerificationToken
		}
		permitted["GET "+baseURL+path] = "Bearer " + token
	}
	return permitted
}
