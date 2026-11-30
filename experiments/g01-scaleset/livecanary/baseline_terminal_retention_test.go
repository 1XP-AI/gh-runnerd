//go:build g01_pair_fixture && !g01_live && !g01_worker

package livecanary

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/1XP-AI/gh-runnerd/experiments/g02-auth/handoff"
)

func retentionApproval(a Approval) Approval {
	a.RetainScaleSet = true
	a.WorkflowRef = "refs/heads/main"
	a.GroupPolicy = handoff.GroupPolicy{Version: 2, OrganizationID: 101, Workflow: "fixture-org/canary/.github/workflows/runner.yml@" + strings.Repeat("d", 40)}
	return a
}

func TestPairedTerminalRetainsOwnedScaleSet(t *testing.T) {
	f := newConfiguredTerminalFixture(t, pairedFixtureConfiguration{retainScaleSet: true, workerPhases: []string{"create", "start", "inspect", "cleanup"}})
	out, err := f.run()
	if err != nil || out.Terminal != "scale-set-retained" || f.sessionDeletes.Load() != 1 || f.workerDeletes.Load() != 1 || f.setDeletes.Load() != 0 {
		t.Fatalf("retention: outcome=%q err=%v session=%d worker=%d set=%d", out.Terminal, err, f.sessionDeletes.Load(), f.workerDeletes.Load(), f.setDeletes.Load())
	}
	facts := out.Collection.Terminal
	if facts == nil || !refPresent(facts.SessionCloseResult) || facts.WorkerDeletion == nil || facts.WorkerDeletion.AbsenceResult == nil || refPresent(facts.SetDeleteIntent) || refPresent(facts.SetDeleteResult) || refPresent(facts.SetAbsenceResult) {
		t.Fatal("retention summary lost cleanup evidence or claimed set deletion")
	}
	events := f.c.j.Events()
	id, err := f.c.j.controllerIdentity()
	if err != nil {
		t.Fatal(err)
	}
	last := cloneEvent(events[len(events)-1])
	last.Baseline.Collection.Terminal.Outcome = terminalComplete
	forged := append(append([]Event(nil), events[:len(events)-1]...), last)
	if _, err := replayBaseline(forged, id, f.c.a); err == nil {
		t.Fatal("retained history accepted a delete-complete summary")
	}
	fixture := newExportedPairedFixture(t, f)
	if err := runPairedTerminalForTest(context.Background(), fixture.files, fixture.credentials); !errors.Is(err, ErrQuarantine) || f.sessionDeletes.Load() != 1 || f.workerDeletes.Load() != 1 || f.setDeletes.Load() != 0 {
		t.Fatal("reopened terminal repeated effects")
	}
}

func TestPairedTerminalRetentionRechecksOwnedSet(t *testing.T) {
	for _, observation := range []string{"present", "missing"} {
		t.Run(observation, func(t *testing.T) {
			lost := observation == "missing"
			f := newConfiguredTerminalFixture(t, pairedFixtureConfiguration{retainScaleSet: true, workerPhases: []string{"create", "start", "inspect", "cleanup"}})
			f.controllerResponse = func(stage string, value any) any {
				if lost && stage == "set" && f.workerDeletes.Load() > 0 {
					return baselineReply{status: 404}
				}
				return value
			}
			x := newExportedPairedFixture(t, f)
			err := runPairedTerminalForTest(context.Background(), x.files, x.credentials)
			if (err != nil) != lost || f.sessionDeletes.Load() != 1 || f.workerDeletes.Load() != 1 || f.setDeletes.Load() != 0 {
				t.Fatalf("post-worker observation: missing=%t err=%v session=%d worker=%d set=%d", lost, err, f.sessionDeletes.Load(), f.workerDeletes.Load(), f.setDeletes.Load())
			}
		})
	}
}

func TestPairedTerminalRetentionSurvivesApprovalRenewal(t *testing.T) {
	a := retentionApproval(approval())
	dir := privateDir(t)
	j, err := openTestJournal(t, dir, a)
	if err != nil {
		t.Fatal(err)
	}
	if err = j.Close(); err != nil {
		t.Fatal(err)
	}
	renewed := a
	renewed.Phases = []string{"inspect", "cleanup"}
	renewed.ExpiresAt = a.ExpiresAt.Add(time.Hour)
	changed := renewed
	changed.RetainScaleSet = false
	if j, err = openTestJournal(t, dir, changed); err == nil {
		j.Close()
		t.Fatal("renewal changed retention policy")
	}
	j, err = openTestJournal(t, dir, renewed)
	if err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	api := &cleanupFenceAPI{fakeAPI: &fakeAPI{}, approval: renewed}
	d := Driver{renewed, j, api}
	before := len(j.Events())
	if err := d.runForTest(context.Background(), "cleanup"); !errors.Is(err, ErrQuarantine) || len(j.Events()) != before || api.prepareCalls != 0 || api.conditionalCalls != 0 {
		t.Fatal("standalone cleanup admitted retention approval")
	}
}
