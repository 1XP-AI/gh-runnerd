//go:build !g01_pair_fixture

package livecanary

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/1XP-AI/gh-runnerd/experiments/g02-auth/handoff"
)

func TestPinnedSDKDoesNotAdvertiseConditionalCleanupWithoutFence(t *testing.T) {
	var api API = &SDKAPI{}
	if _, ok := api.(ConditionalScaleSetDeleter); ok {
		t.Fatal("pinned SDK advertised conditional cleanup without a version/ETag API")
	}
}

func TestSDKAPIDoesNotExposeUnconditionalScaleSetDelete(t *testing.T) {
	type idOnlyDeleter interface {
		DeleteScaleSet(context.Context, int) error
	}
	var api API = &SDKAPI{}
	if _, ok := api.(idOnlyDeleter); ok {
		t.Fatal("SDKAPI exposes the unfenced ID-only Scale Set delete")
	}
}

func TestProductionApprovalRejectsUnboundScaleSetRetention(t *testing.T) {
	a := approval()
	now := time.Now()
	if err := a.Validate(now); err != nil {
		t.Fatal(err)
	}
	a.RetainScaleSet = true
	if err := a.Validate(now); err != ErrApproval {
		t.Fatalf("production retention approval: %v", err)
	}
}

func TestRetentionRequiresExactReusableHandoff(t *testing.T) {
	a := approval()
	a.WorkflowRef = "refs/heads/main"
	a.GroupPolicy = handoff.GroupPolicy{Version: 2, OrganizationID: 101, Workflow: "fixture-org/canary/.github/workflows/runner.yml@" + a.HarnessSHA}
	a.RetainScaleSet = true
	raw, err := json.Marshal(a)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	for _, phase := range []string{"inspect", "before-ack", "cleanup"} {
		if _, _, err := controllerHandoffRequest(raw, phase, "github-rest-workflow-v1", now); err == nil {
			t.Fatalf("retention admitted standalone %s", phase)
		}
	}
	for _, phase := range []string{"create", pairedPreparationPhase} {
		_, caller, err := controllerHandoffRequest(raw, phase, "github-rest-workflow-v1", now)
		if err != nil {
			t.Fatalf("prepare retention %s: %v", phase, err)
		}
		if _, _, err := controllerHandoffRequestForExpected(raw, phase, caller.Source, nil, now); err == nil {
			t.Fatal("legacy retention admitted")
		}
		caller.Version, caller.Source = 2, handoff.ReusableCalleeSource
		caller.Callee = handoff.CalleeIdentity{Repository: caller.Repository, WorkflowPath: ".github/workflows/runner.yml", SHA: a.HarnessSHA}
		if _, _, err := controllerHandoffRequestForExpected(raw, phase, caller.Source, &caller, now); err != nil {
			t.Fatal(err)
		}
		changed := a
		changed.RetainScaleSet = false
		other, _ := json.Marshal(changed)
		if _, _, err := controllerHandoffRequestForExpected(other, phase, caller.Source, &caller, now); err == nil {
			t.Fatal("changed disposition admitted")
		}
		caller.ControllerApprovalSHA256 = handoff.Digest(other)
		if _, _, err := controllerHandoffRequestForExpected(raw, phase, caller.Source, &caller, now); err == nil {
			t.Fatal("delete grant admitted retention")
		}
	}
}
