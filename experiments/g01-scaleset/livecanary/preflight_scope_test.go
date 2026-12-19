package livecanary

import (
	"net/url"
	"reflect"
	"strconv"
	"testing"
)

func TestScopedPreflightRequestsPublicProfileIncludesApprovalReads(t *testing.T) {
	a := approval()
	a.GroupPolicy = publicFixtureGroupPolicy(a)
	c := credentials(a)
	baseURL := "https://api.github.com"
	group := "/orgs/" + a.Organization + "/actions/runner-groups/" + strconv.Itoa(a.RunnerGroupID)
	run := workflowRunAPIPath(a, a.WorkflowRunID)
	environment := "/repos/" + a.Organization + "/" + a.Repository + "/environments/" + url.PathEscape(a.GroupPolicy.EnvironmentName)
	for _, tc := range []struct {
		name          string
		credentials   Credentials
		workflowToken string
	}{
		{name: "separate read credential", credentials: c, workflowToken: c.VerificationToken},
		{name: "installation credential", credentials: func() Credentials { withoutRead := c; withoutRead.VerificationToken = ""; return withoutRead }(), workflowToken: c.InstallationToken},
	} {
		t.Run(tc.name, func(t *testing.T) {
			want := map[string]string{}
			for _, path := range []string{visibleRunnerGroupsPath(a), group, group + "/repositories?per_page=100", "/installation/repositories?per_page=100", "/repos/" + a.Organization + "/" + a.Repository} {
				want["GET "+baseURL+path] = "Bearer " + c.InstallationToken
			}
			for _, path := range []string{run, environment, run + "/approvals"} {
				want["GET "+baseURL+path] = "Bearer " + tc.workflowToken
			}
			if got := scopedPreflightRequests(a, baseURL, tc.credentials); !reflect.DeepEqual(got, want) {
				t.Fatalf("public preflight scope = %#v, want exact reads %#v", got, want)
			}
		})
	}
}
