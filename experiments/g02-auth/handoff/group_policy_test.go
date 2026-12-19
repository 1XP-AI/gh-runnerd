package handoff

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestGroupPolicyRequiresSeparateGrantContract(t *testing.T) {
	p := phasePolicyFixture(t)
	p.Grants[0].GroupPolicySHA256 = strings.Repeat("a", 64)
	b, _ := json.Marshal(p)
	if _, _, _, e := DecodePublicPolicy(b, "broker", time.Now()); e == nil {
		t.Fatal("v1 policy accepted v2 group authority")
	}
	p.Version = 2
	b, _ = json.Marshal(p)
	decoded, _, _, e := DecodePublicPolicy(b, "broker", time.Now())
	if e != nil {
		t.Fatal("explicit v2 group policy rejected", e)
	}
	if _, e = decoded.Select("controller", p.Grants[0].Request, time.Now()); e == nil {
		t.Fatal("v2 selected through legacy selector")
	}
}

func TestGroupPolicyStrictLiteralAndDigest(t *testing.T) {
	p := GroupPolicy{Version: 2, OrganizationID: 101, Workflow: "fixture-org/canary/.github/workflows/runner.yml@" + strings.Repeat("d", 40)}
	r := phasePolicyFixture(t).Grants[0].Request
	if !p.Valid(r.Repository, r.WorkflowPath) {
		t.Fatal("synthetic literal rejected")
	}
	d := p.GrantDigest(r, 42, 3, "")
	if len(d) != 64 {
		t.Fatal("missing group authority digest")
	}
	for _, fault := range []string{"workflow", "org-id", "group", "repository-id", "scope", "caller-bytes", "request-phase"} {
		t.Run(fault, func(t *testing.T) {
			x, q, repo, group, scope := p, r, int64(42), int64(3), ""
			switch fault {
			case "workflow":
				x.Workflow = strings.Replace(x.Workflow, "dddd", "eeee", 1)
			case "org-id":
				x.OrganizationID++
			case "group":
				group++
			case "repository-id":
				repo++
			case "scope":
				scope = "organization-only"
			case "caller-bytes":
				q.ControllerApprovalSHA256 = strings.Repeat("f", 64)
			case "request-phase":
				q.Phase = "inspect"
			}
			if x.GrantDigest(q, repo, group, scope) == d {
				t.Fatal("group digest omitted approved field")
			}
		})
	}
	for _, literal := range []string{"", "fixture-org/canary/.github/workflows/runner.yml@main", "fixture-org/canary/.github/workflows/runner.yml@refs/tags/v1", "other/canary/.github/workflows/runner.yml@" + strings.Repeat("d", 40), "fixture-org/canary/../runner.yml@" + strings.Repeat("d", 40), r.Repository + "/" + r.WorkflowPath + "@" + r.WorkflowSHA} {
		x := p
		x.Workflow = literal
		if x.Valid(r.Repository, r.WorkflowPath) {
			t.Fatal("invalid or caller literal accepted")
		}
	}
	b, _ := json.Marshal(p)
	for _, raw := range []string{"null", "{}", strings.Replace(string(b), `"version":2`, `"version":1`, 1), strings.Replace(string(b), `"organization_id":101`, `"organization_id":null`, 1), strings.Replace(string(b), `"version":2`, `"Version":2`, 1), strings.Replace(string(b), `"version":2`, `"version":2,"VERSION":2`, 1)} {
		var x GroupPolicy
		if json.Unmarshal([]byte(raw), &x) == nil {
			t.Fatal("ambiguous or missing group approval accepted")
		}
	}
}

func TestGroupPolicyV3PublicFreeCanaryPolicy(t *testing.T) {
	raw := []byte(`{"version":3,"organization_id":101,"workflow":"1XP-AI/gh-runnerd-public-canary/.github/workflows/canary-public-runner.yml@aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","repository_visibility":"public","environment_name":"g01-public-canary-approval","environment_reviewer_id":73,"environment_additional_reviewer_ids":[74,75],"environment_prevent_self_review":true,"environment_protected_branches":true,"environment_branch_ref":"refs/heads/main"}`)
	var policy GroupPolicy
	if err := json.Unmarshal(raw, &policy); err != nil {
		t.Fatalf("valid public v3 policy rejected: %v", err)
	}
	if !policy.Valid("1XP-AI/gh-runnerd-public-canary", ".github/workflows/canary-public-caller.yml") {
		t.Fatal("valid public canary policy rejected")
	}
	if got, want := policy.RequiredEnvironmentReviewerIDs(), []int64{73, 74, 75}; !slices.Equal(got, want) {
		t.Fatalf("required reviewer IDs = %v, want %v", got, want)
	}
	for _, reviewerID := range []int64{73, 74, 75} {
		if !policy.AllowsEnvironmentReviewer(reviewerID) {
			t.Fatalf("policy rejected configured reviewer %d", reviewerID)
		}
	}
	if policy.AllowsEnvironmentReviewer(76) {
		t.Fatal("policy accepted an unconfigured reviewer")
	}
	if policy.Valid("1XP-AI/gh-runnerd", ".github/workflows/canary-public-caller.yml") {
		t.Fatal("development repository accepted as the public canary target")
	}
	r := phasePolicyFixture(t).Grants[0].Request
	r.Version, r.Source = 2, ReusableCalleeSource
	r.Repository = "1XP-AI/gh-runnerd-public-canary"
	r.WorkflowPath = ".github/workflows/canary-public-caller.yml"
	r.Callee = CalleeIdentity{Repository: r.Repository, WorkflowPath: ".github/workflows/canary-public-runner.yml", SHA: strings.Repeat("a", 40)}
	if got := policy.GrantDigest(r, 42, 4, ""); len(got) != 64 {
		t.Fatal("public v3 policy did not produce a grant digest")
	}
	policyDigest := policy.GrantDigest(r, 42, 4, "")
	changedReviewers := policy
	changedReviewers.EnvironmentAdditionalReviewerIDs = []int64{74, 76}
	if changedReviewers.GrantDigest(r, 42, 4, "") == policyDigest {
		t.Fatal("public group-policy digest omitted an additional reviewer")
	}

	for name, mutate := range map[string]func(map[string]any){
		"private visibility":            func(m map[string]any) { m["repository_visibility"] = "private" },
		"missing environment":           func(m map[string]any) { delete(m, "environment_name") },
		"missing reviewer":              func(m map[string]any) { delete(m, "environment_reviewer_id") },
		"unsorted additional reviewers": func(m map[string]any) { m["environment_additional_reviewer_ids"] = []int{75, 74} },
		"duplicate additional reviewer": func(m map[string]any) { m["environment_additional_reviewer_ids"] = []int{74, 74} },
		"primary reviewer repeated":     func(m map[string]any) { m["environment_additional_reviewer_ids"] = []int{73, 74} },
		"more than six reviewers":       func(m map[string]any) { m["environment_additional_reviewer_ids"] = []int{74, 75, 76, 77, 78, 79} },
		"self review allowed":           func(m map[string]any) { m["environment_prevent_self_review"] = false },
		"unprotected deployments":       func(m map[string]any) { m["environment_protected_branches"] = false },
		"workflow ref instead of immutable sha": func(m map[string]any) {
			m["workflow"] = "1XP-AI/gh-runnerd-public-canary/.github/workflows/canary-public-runner.yml@main"
		},
	} {
		t.Run(name, func(t *testing.T) {
			var m map[string]any
			if err := json.Unmarshal(raw, &m); err != nil {
				t.Fatal(err)
			}
			mutate(m)
			b, err := json.Marshal(m)
			if err != nil {
				t.Fatal(err)
			}
			var changed GroupPolicy
			if err = json.Unmarshal(b, &changed); err == nil && changed.Valid("1XP-AI/gh-runnerd-public-canary", ".github/workflows/canary-public-caller.yml") {
				t.Fatal("accepted altered public canary policy")
			}
		})
	}
}
