package livecanary

import (
	"context"
	"testing"
	"time"
)

func TestSessionReplacementCredentialVerificationRequired(t *testing.T) {
	a := approval()
	a.Phases = []string{"create", replacementPhase}
	if a.Validate(time.Now()) != nil {
		t.Fatal("replacement approval refused")
	}
	c := credentials(a)
	if c.validate(a, time.Now()) != nil {
		t.Fatal("separate verification refused")
	}
	for _, token := range []string{"", c.InstallationToken} {
		bad := c
		bad.VerificationToken = token
		if bad.validate(a, time.Now()) == nil {
			t.Fatal("replacement borrowed management authority for workflow verification")
		}
	}
	a.WorkflowRunID = 0
	if a.Validate(time.Now()) == nil {
		t.Fatal("replacement omitted controlled run")
	}
}

func TestApprovalRequiresActorForWorkflowRun(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(*Approval)
	}{
		{name: "missing actor", mutate: func(a *Approval) { a.WorkflowActorID = 0 }},
		{name: "actor without run", mutate: func(a *Approval) { a.WorkflowRunID, a.WorkflowActorID = 0, 73 }},
		{name: "negative run ID", mutate: func(a *Approval) { a.WorkflowRunID, a.WorkflowActorID, a.Phases = -1, 0, []string{"create"} }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := approval()
			tc.mutate(&a)
			if a.Validate(time.Now()) == nil {
				t.Fatal("approval accepted an invalid workflow run/actor binding")
			}
		})
	}
}

func TestApprovalRejectsMalformedWorkflowBranchRefs(t *testing.T) {
	for _, ref := range []string{
		"refs/heads/a..b",
		"refs/heads/.hidden",
		"refs/heads/release.lock",
		"refs/heads/release/",
		"refs/heads/release//candidate",
		"refs/heads/release/.",
		"refs/heads/release.",
	} {
		t.Run(ref, func(t *testing.T) {
			a := approval()
			a.WorkflowRef = ref
			if a.Validate(time.Now()) == nil {
				t.Fatalf("approval accepted malformed workflow ref %q", ref)
			}
		})
	}
}

func TestSessionReplacementLegacyRunHasNoAuthority(t *testing.T) {
	var d *Driver
	if d.runForTest(context.Background(), replacementPhase) == nil {
		t.Fatal("legacy Run minted replacement authority")
	}
}
