package livecanary

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/actions/scaleset"
)

type memoryJournal struct {
	mu     sync.Mutex
	events []Event
	fail   bool
}

func (j *memoryJournal) Events() []Event {
	j.mu.Lock()
	defer j.mu.Unlock()
	events := make([]Event, len(j.events))
	for i, event := range j.events {
		events[i] = cloneEvent(event)
	}
	return events
}

func (j *memoryJournal) Append(e Event) error {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.appendLocked(e)
}

func (j *memoryJournal) withEventsLocked(fn func([]Event, func(Event) error) error) error {
	if fn == nil {
		return ErrJournal
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	events := make([]Event, len(j.events))
	for i, event := range j.events {
		events[i] = cloneEvent(event)
	}
	return fn(events, j.appendLocked)
}

func (j *memoryJournal) appendLocked(e Event) error {
	if j.fail {
		return errors.New("synthetic journal failure")
	}
	e.Sequence = len(j.events) + 1
	j.events = append(j.events, cloneEvent(e))
	return nil
}

type fakeAPI struct {
	API
	createCalls             int
	preflightCalls          int
	failPreflightAt         int
	preflightHook           func(int) error
	set                     *scaleset.RunnerScaleSet
	session                 *fakeSession
	jitCalls, deleteCalls   int
	findRunner              *scaleset.RunnerReference
	verifyErr               error
	preflightErr, createErr error
}

func (f *fakeAPI) Preflight(context.Context, Approval) error {
	f.preflightCalls++
	if f.preflightHook != nil {
		if err := f.preflightHook(f.preflightCalls); err != nil {
			return err
		}
	}
	if f.failPreflightAt > 0 && f.preflightCalls == f.failPreflightAt {
		return errors.New("synthetic preflight policy change")
	}
	return f.preflightErr
}
func (f *fakeAPI) Inventory(context.Context) (string, error) { return "fixture-inventory", nil }
func (f *fakeAPI) FindScaleSet(context.Context, string, int) (*scaleset.RunnerScaleSet, error) {
	return nil, nil
}
func (f *fakeAPI) CreateScaleSet(_ context.Context, s *scaleset.RunnerScaleSet) (*scaleset.RunnerScaleSet, error) {
	f.createCalls++
	if f.createErr != nil {
		return nil, f.createErr
	}
	copy := *s
	copy.ID = 7
	copy.Statistics = &scaleset.RunnerScaleSetStatistic{}
	f.set = &copy
	return &copy, nil
}

func approval() Approval {
	return Approval{AppID: 11, InstallationID: 12, Organization: "fixture-org", Repository: "canary", RepositoryID: 42, RunnerGroupID: 3, OwnerNonce: "0123456789abcdef0123456789abcdef", HarnessSHA: "1111111111111111111111111111111111111111", WorkflowSHA: "2222222222222222222222222222222222222222", WorkflowRef: "refs/heads/main", WorkflowPath: ".github/workflows/canary.yml", WorkflowRunID: 5, WorkflowActorID: 73, Controller: "disposable-controller", ExpiresAt: time.Now().Add(time.Hour), ActionsHosts: []string{"fixture.actions.githubusercontent.com"}, Phases: []string{"create", "inspect", "cleanup", "before-ack", "after-ack", "before-acquire", "acquire-loss", "jit-loss"}}
}

func (d *Driver) runForTest(ctx context.Context, phase string) error {
	return d.run(ctx, phase, nil)
}

func TestExportedDriverRunRejectsLocalApprovalBeforeEffects(t *testing.T) {
	f := &fakeAPI{}
	j := &memoryJournal{}
	d := Driver{approval(), j, f}
	if err := d.Run(context.Background(), "create"); !errors.Is(err, ErrApproval) {
		t.Fatalf("unproven exported execution returned %v, want ErrApproval", err)
	}
	if f.createCalls != 0 || len(j.Events()) != 0 {
		t.Fatalf("unproven exported execution crossed effects: creates=%d journal=%d", f.createCalls, len(j.Events()))
	}
}

func TestJournalFailureStopsBeforeCreate(t *testing.T) {
	f := &fakeAPI{}
	d := Driver{approval(), &memoryJournal{fail: true}, f}
	if d.runForTest(context.Background(), "create") == nil || f.createCalls != 0 {
		t.Fatal("external create ran without durable intent")
	}
}

func TestAmbiguousCreateNeverRetriesAfterRestart(t *testing.T) {
	j := &memoryJournal{}
	f := &fakeAPI{createErr: errors.New("synthetic-token-response-body")}
	d := Driver{approval(), j, f}
	_ = d.runForTest(context.Background(), "create")
	restarted := Driver{d.Approval, j, f}
	err := restarted.runForTest(context.Background(), "create")
	if !errors.Is(err, ErrQuarantine) || f.createCalls != 1 {
		t.Fatal("uncertain side effect was retried across restart")
	}
}

func TestAuthorityMismatchStopsBeforeCreate(t *testing.T) {
	f := &fakeAPI{preflightErr: errors.New("wrong installation or public repository")}
	d := Driver{approval(), &memoryJournal{}, f}
	if d.runForTest(context.Background(), "create") == nil || f.createCalls != 0 {
		t.Fatal("creation bypassed remote authority/policy verification")
	}
}

func TestCreateRechecksPreflightImmediatelyBeforeCreate(t *testing.T) {
	f := &fakeAPI{failPreflightAt: 2}
	d := Driver{approval(), &memoryJournal{}, f}
	if d.runForTest(context.Background(), "create") == nil {
		t.Fatal("create continued after the final authority/policy preflight failed")
	}
	if f.preflightCalls != 2 || f.createCalls != 0 {
		t.Fatalf("final preflight/create calls = %d/%d, want 2/0", f.preflightCalls, f.createCalls)
	}
}

func TestCreateFinalPreflightCanReadJournal(t *testing.T) {
	j := &memoryJournal{}
	f := &fakeAPI{}
	f.preflightHook = func(call int) error {
		if call == 2 {
			_ = j.Events()
		}
		return nil
	}
	d := Driver{approval(), j, f}
	done := make(chan error, 1)
	go func() { done <- d.runForTest(context.Background(), "create") }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("create failed although final preflight could read the journal: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("final preflight deadlocked while trying to read the journal")
	}
	if f.preflightCalls != 2 || f.createCalls != 1 {
		t.Fatalf("preflight/create calls = %d/%d, want 2/1", f.preflightCalls, f.createCalls)
	}
}

func TestCreateFinalPreflightCanAppendJournalAndRejectsChangedHistory(t *testing.T) {
	j := &memoryJournal{}
	f := &fakeAPI{}
	var appendErr error
	f.preflightHook = func(call int) error {
		if call == 2 {
			appendErr = j.Append(Event{Kind: "preflight-observation"})
		}
		return nil
	}
	d := Driver{approval(), j, f}
	done := make(chan error, 1)
	go func() { done <- d.runForTest(context.Background(), "create") }()
	select {
	case err := <-done:
		if appendErr != nil {
			t.Fatalf("final preflight could not append a journal observation: %v", appendErr)
		}
		if !errors.Is(err, ErrQuarantine) {
			t.Fatalf("create continued with journal history changed during preflight: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("final preflight deadlocked while trying to append to the journal")
	}
	if f.preflightCalls != 2 || f.createCalls != 0 {
		t.Fatalf("preflight/create calls = %d/%d, want 2/0", f.preflightCalls, f.createCalls)
	}
}

func (*memoryJournal) authorize(Approval) (func(), error) { return func() {}, nil }
