package enrollment

import (
	"strings"
	"testing"
	"time"
)

func TestControllerApprovalBindsActorToWorkflowRun(t *testing.T) {
	now := time.Now()
	approval := brokerApprovalFixture()
	approval.Mode = "controller"
	approval.Phase = "create"
	approval.GroupPolicy = groupPolicyFixture()
	approval.ControllerHarnessSHA = strings.Repeat("e", 40)

	controller := controllerApproval{
		GroupPolicy:     approval.GroupPolicy,
		AppID:           approval.AppID,
		InstallationID:  approval.InstallationID,
		Organization:    approval.Organization,
		Repository:      approval.Repository,
		RepositoryID:    approval.RepositoryID,
		RunnerGroupID:   approval.RunnerGroupID,
		OwnerNonce:      approval.OwnerNonce,
		HarnessSHA:      approval.ControllerHarnessSHA,
		WorkflowSHA:     strings.Repeat("b", 40),
		WorkflowRef:     "refs/heads/main",
		WorkflowPath:    ".github/workflows/canary.yml",
		WorkflowRunID:   7,
		WorkflowActorID: 73,
		Controller:      "trusted-controller",
		ExpiresAt:       approval.ExpiresAt.Add(time.Minute),
		ActionsHosts:    []string{"fixture.actions.githubusercontent.com"},
		Phases:          []string{"create"},
	}
	if err := controller.validate(approval, now); err != nil {
		t.Fatalf("valid run and actor binding rejected: %v", err)
	}

	for _, tc := range []struct {
		name   string
		mutate func(*controllerApproval)
	}{
		{name: "missing actor for run", mutate: func(c *controllerApproval) { c.WorkflowActorID = 0 }},
		{name: "actor without run", mutate: func(c *controllerApproval) { c.WorkflowRunID = 0 }},
		{name: "negative run ID", mutate: func(c *controllerApproval) { c.WorkflowRunID, c.WorkflowActorID = -1, 0 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			candidate := controller
			tc.mutate(&candidate)
			if err := candidate.validate(approval, now); err == nil {
				t.Fatal("accepted a workflow run and actor ID that were not paired")
			}
		})
	}
}
