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
	want := map[string]string{}
	for _, path := range []string{visibleRunnerGroupsPath(a), group, group + "/repositories?per_page=100", "/installation/repositories?per_page=100", "/repos/" + a.Organization + "/" + a.Repository} {
		want["GET "+baseURL+path] = "Bearer " + c.InstallationToken
	}
	for _, path := range []string{run, environment, run + "/approvals"} {
		want["GET "+baseURL+path] = "Bearer " + c.VerificationToken
	}
	if got := scopedPreflightRequests(a, baseURL, c); !reflect.DeepEqual(got, want) {
		t.Fatalf("public preflight scope = %#v, want exact reads %#v", got, want)
	}
}
