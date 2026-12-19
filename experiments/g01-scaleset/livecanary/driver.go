// Package livecanary is an isolated, explicitly authorized controller experiment.
// Driver.Run remains a controller-only fault harness. The private paired
// experiment connects reviewed worker execution; neither path dispatches workflows.
package livecanary

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/1XP-AI/gh-runnerd/experiments/g02-auth/handoff"
	"github.com/actions/scaleset"
	"github.com/actions/scaleset/listener"
)

var (
	ErrApproval   = errors.New("approval rejected")
	ErrJournal    = errors.New("journal unavailable; stop and retain resources")
	ErrQuarantine = errors.New("state uncertain; quarantine and inspect only")
	ErrRemote     = errors.New("remote operation failed; inspect private state")
	ErrBarrier    = errors.New("planned barrier reached")
	ErrNoMessage  = errors.New("no controlled message observed; phase unresolved")
)

type Approval struct {
	RetainScaleSet  bool                `json:"retain_scale_set,omitempty"`
	GroupPolicy     handoff.GroupPolicy `json:"group_policy,omitzero"`
	ManagementScope string              `json:"management_scope,omitempty"`

	AppID          int64  `json:"app_id"`
	InstallationID int64  `json:"installation_id"`
	Organization   string `json:"organization"`
	Repository     string `json:"repository"`
	RepositoryID   int64  `json:"repository_id"`
	RunnerGroupID  int    `json:"runner_group_id"`
	OwnerNonce     string `json:"owner_nonce"`
	HarnessSHA     string `json:"harness_sha"`
	WorkflowSHA    string `json:"workflow_sha"`
	WorkflowRef    string `json:"workflow_ref,omitempty"`
	WorkflowPath   string `json:"workflow_path"`
	WorkflowRunID  int64  `json:"workflow_run_id"`
	// WorkflowActorID is the expected Actions run actor and is bound by the approval digest.
	WorkflowActorID int64     `json:"workflow_actor_id,omitempty"`
	Controller      string    `json:"controller"`
	ExpiresAt       time.Time `json:"expires_at"`
	ActionsHosts    []string  `json:"actions_hosts"`
	Phases          []string  `json:"phases"`
}

type Event struct {
	JITBoundary        *jitBoundaryRecord            `json:"jit_boundary,omitempty"`
	Replacement        *replacementRecord            `json:"replacement,omitempty"`
	Baseline           *baselineRecord               `json:"baseline,omitempty"`
	ControllerHandoff  *controllerHandoffConsumption `json:"controller_handoff,omitempty"`
	GitHubOIDC         *githubOIDCConsumption        `json:"github_oidc,omitempty"`
	Drain              *drainObservation             `json:"drain,omitempty"`
	DrainSnapshot      *drainSnapshot                `json:"drain_snapshot,omitempty"`
	DrainMarker        string                        `json:"drain_marker,omitempty"`
	DrainSnapshotStage string                        `json:"drain_snapshot_stage,omitempty"`
	Authority          *phaseAuthority               `json:"authority,omitempty"`
	Sequence           int                           `json:"sequence"`
	Kind               string                        `json:"kind"`
	Operation          string                        `json:"operation,omitempty"`
	ID                 int                           `json:"id,omitempty"`
	SessionID          string                        `json:"session_id,omitempty"`
	RequestIDs         []int64                       `json:"request_ids,omitempty"`
	Count              int                           `json:"count,omitempty"`
	Digest             string                        `json:"digest,omitempty"`
	Succeeded          bool                          `json:"succeeded,omitempty"`
	Work               string                        `json:"work,omitempty"`
}

type Journal interface {
	authorize(Approval) (func(), error)
	Events() []Event
	Append(Event) error
	withEventsLocked(func([]Event, func(Event) error) error) error
}

type Session interface {
	listener.Client
	Close(context.Context) error
}

type API interface {
	Preflight(context.Context, Approval) error
	Inventory(context.Context) (string, error)
	FindScaleSet(context.Context, string, int) (*scaleset.RunnerScaleSet, error)
	GetScaleSet(context.Context, int) (*scaleset.RunnerScaleSet, error)
	// CreateScaleSet runs while the journal event mutex is held through the
	// durable result append. Implementations must not synchronously call back
	// into the Driver's Journal from this method.
	CreateScaleSet(context.Context, *scaleset.RunnerScaleSet) (*scaleset.RunnerScaleSet, error)
	OpenSession(context.Context, int, string) (Session, error)
	FindRunner(context.Context, string) (*scaleset.RunnerReference, error)
	GenerateJIT(context.Context, int, string) (*scaleset.RunnerScaleSetJitRunnerConfig, error)
	VerifyRun(context.Context, Approval, int64) error
}

type Driver struct {
	Approval Approval
	Journal  Journal
	API      API
}

const operationTimeout = 30 * time.Second

type state struct {
	setID                        int
	sessionID                    string
	reserved, uncertain, deleted bool
	phaseSeen                    map[string]bool
	drainPhasePending            bool
	drainPhaseSequence           int
	drainPhaseSetID              int
	drainPhase                   drainPhaseIdentity
	drainPhaseIdentityValid      bool
	drainPhaseCompleted          bool
	drainSnapshotCount           int
	drainBeforeSnapshot          drainSnapshot
	drainBeforeSnapshotValid     bool
	drainAfterSnapshot           drainSnapshot
	drainAfterSnapshotValid      bool
	drainAfterSnapshotSequence   int
	observedJobs                 map[int64]bool
	workObserved                 bool
	inventory                    string
}

func replayEventSequence(e Event, index int) int {
	if e.Sequence > 0 {
		return e.Sequence
	}
	return index + 1
}

func sameDrainSnapshotStable(left, right drainSnapshot) bool {
	return left.Set == right.Set && sameDrainRunner(left.Runner, right.Runner) && sameDrainRunnerPartition(left.Statistics, right.Statistics)
}

func validDrainObservationForPhase(e Event, sequence int, s state) bool {
	if !s.drainPhasePending || !s.drainPhaseIdentityValid || e.Drain == nil || !validDrainObservation(e.Drain) || e.Drain.Outcome != drainOutcomeObserved {
		return false
	}
	if s.drainSnapshotCount != 2 || !s.drainBeforeSnapshotValid || !s.drainAfterSnapshotValid || sequence <= s.drainAfterSnapshotSequence {
		return false
	}
	if e.Drain.Sequence != s.drainPhaseSequence || s.setID <= 0 || s.drainPhaseSetID != s.setID {
		return false
	}
	return validDrainSnapshotForPhase(e.Drain.Before, s.drainPhase, nil) && validDrainSnapshotForPhase(e.Drain.After, s.drainPhase, &s.drainBeforeSnapshot) && sameDrainSnapshotStable(e.Drain.Before, s.drainBeforeSnapshot) && sameDrainSnapshotStable(e.Drain.After, s.drainAfterSnapshot)
}

func validDrainSnapshotForPhase(snapshot drainSnapshot, phase drainPhaseIdentity, before *drainSnapshot) bool {
	if !validDrainSnapshotIdentity(snapshot, phase) {
		return false
	}
	if before == nil {
		return validDrainIdlePrerequisite(snapshot)
	}
	return before.Set == snapshot.Set && sameDrainRunner(before.Runner, snapshot.Runner) && sameDrainRunnerPartition(before.Statistics, snapshot.Statistics)
}

func validDrainSnapshotEventIdentity(e Event) bool {
	if e.DrainSnapshot == nil {
		return true
	}
	if e.DrainSnapshot.Runner == nil {
		return e.ID == 0
	}
	return e.ID > 0 && e.ID == e.DrainSnapshot.Runner.ID
}

func validDrainSnapshotIdentity(snapshot drainSnapshot, phase drainPhaseIdentity) bool {
	return validDrainPhaseIdentity(phase) && validDrainSnapshot(snapshot, phase.Set) && snapshot.Runner != nil && snapshot.Runner.Name == phase.RunnerName && snapshot.Runner.ScaleSetID == phase.Set.ID
}

func resetDrainPhase(s *state) {
	s.drainPhasePending = false
	s.drainPhaseSequence = 0
	s.drainPhaseSetID = 0
	s.drainPhase = drainPhaseIdentity{}
	s.drainPhaseIdentityValid = false
	s.drainSnapshotCount = 0
	s.drainBeforeSnapshot = drainSnapshot{}
	s.drainBeforeSnapshotValid = false
	s.drainAfterSnapshot = drainSnapshot{}
	s.drainAfterSnapshotValid = false
	s.drainAfterSnapshotSequence = 0
}

func replayDrainSnapshot(e Event, index int, s *state) {
	if e.DrainSnapshot == nil {
		return
	}
	if !validDrainSnapshotEventIdentity(e) || e.Kind != "result" || e.Operation != "observe-runner" || !s.drainPhasePending || !s.drainPhaseIdentityValid {
		// Drain snapshots are phase-local evidence. A snapshot before the
		// phase, after its final observation, or after an interrupted phase
		// must not be silently reused by a later replay.
		s.uncertain = true
		return
	}
	sequence := replayEventSequence(e, index)
	if sequence <= s.drainPhaseSequence || !validDrainSnapshotIdentity(*e.DrainSnapshot, s.drainPhase) {
		s.uncertain = true
		return
	}
	switch e.DrainSnapshotStage {
	case "before":
		if s.drainSnapshotCount != 0 {
			s.uncertain = true
			return
		}
		s.drainSnapshotCount = 1
		s.drainBeforeSnapshot = *e.DrainSnapshot
		s.drainBeforeSnapshotValid = validDrainSnapshotForPhase(*e.DrainSnapshot, s.drainPhase, nil)
		if !s.drainBeforeSnapshotValid {
			s.uncertain = true
		}
	case "after":
		if s.drainSnapshotCount != 1 || !s.drainBeforeSnapshotValid || !validDrainSnapshotForPhase(*e.DrainSnapshot, s.drainPhase, &s.drainBeforeSnapshot) {
			s.uncertain = true
			return
		}
		s.drainSnapshotCount = 2
		s.drainAfterSnapshot = *e.DrainSnapshot
		s.drainAfterSnapshotValid = true
		s.drainAfterSnapshotSequence = sequence
	default:
		s.uncertain = true
	}
}

func replay(events []Event) state {
	return replayWithApproval(events, nil)
}

func replayWithApproval(events []Event, approval *Approval) state {
	s := state{phaseSeen: make(map[string]bool), observedJobs: make(map[int64]bool)}
	pending := ""
	for index, e := range events {
		switch e.Kind {
		case "controller-handoff-consumed":
			if e.ControllerHandoff != nil && (e.ControllerHandoff.Phase == replacementPhase || jitBoundaryPhase(e.ControllerHandoff.Phase)) {
				s.reserved, s.uncertain, s.workObserved = true, true, true
			}
		case "baseline", "session-replacement", "jit-boundary":
			// This library slice never grants a legacy fault/cleanup phase.
			s.reserved, s.uncertain, s.workObserved = true, true, true
			if e.Replacement != nil && e.Replacement.Work != nil {
				s.observedJobs[e.Replacement.Work.RequestID] = true
			}
		case "phase":
			if e.Operation == replacementPhase || e.Operation == beforeJITPhase {
				s.reserved, s.uncertain, s.workObserved = true, true, true
			}
			if e.Operation == "drain" {
				if s.phaseSeen[e.Operation] || s.drainPhasePending || s.drainPhaseCompleted {
					// A drain observation may discharge exactly one phase. A
					// repeated phase is not collapsed into the same boolean fence.
					s.uncertain = true
					s.drainPhaseCompleted = true
					resetDrainPhase(&s)
					continue
				}
				s.drainPhasePending = true
				s.drainPhaseCompleted = false
				s.drainPhaseSequence = replayEventSequence(e, index)
				s.drainPhaseSetID = 0
				s.drainPhase = drainPhaseIdentity{}
				s.drainPhaseIdentityValid = false
				s.drainSnapshotCount = 0
				s.drainBeforeSnapshot = drainSnapshot{}
				s.drainBeforeSnapshotValid = false
				s.drainAfterSnapshot = drainSnapshot{}
				s.drainAfterSnapshotValid = false
				s.drainAfterSnapshotSequence = 0
				if e.ID > 0 && approval != nil {
					phaseIdentity := approvedDrainPhaseIdentity(*approval, e.ID)
					if !validDrainPhaseIdentity(phaseIdentity) {
						s.uncertain = true
					}
					if s.setID <= 0 || e.ID != s.setID {
						s.uncertain = true
					}
					s.drainPhaseSetID = e.ID
					s.drainPhase = phaseIdentity
					s.drainPhaseIdentityValid = validDrainPhaseIdentity(phaseIdentity)
				} else {
					// A drain phase must have an approved owner context and carry
					// its created SetID. Never infer either from later records.
					s.uncertain = true
				}
			} else if s.drainPhasePending {
				// A different phase interrupts the active drain phase. Keep
				// that history fenced even if a later record looks complete.
				s.uncertain = true
				s.drainPhaseCompleted = true
				resetDrainPhase(&s)
			}
			s.phaseSeen[e.Operation] = true
		case "inventory":
			s.inventory = e.Digest
		case "observation":
			if e.Operation == "poll" || e.Operation == "drain" {
				for _, id := range e.RequestIDs {
					s.observedJobs[id] = true
				}
			}
			if len(e.RequestIDs) > 0 {
				s.reserved = true
				s.workObserved = true
			}
			if e.Operation == "drain" {
				s.workObserved = true
				sequence := replayEventSequence(e, index)
				if !validDrainObservationForPhase(e, sequence, s) {
					s.uncertain = true
				}
				if s.drainPhasePending {
					// A malformed or inconclusive record consumes the active
					// phase without discharging it; a later duplicate cannot
					// turn the same phase into an observed result.
					s.drainPhaseCompleted = true
					resetDrainPhase(&s)
				}
			}
			if e.Operation == "drain-marker" {
				s.uncertain = true
			}
			replayDrainSnapshot(e, index, &s)
		case "intent":
			if pending != "" {
				s.uncertain = true
			}
			pending = e.Operation
			if e.Operation == "acquire" || e.Operation == "jit" {
				s.reserved = true
			}
		case "result":
			if pending != e.Operation {
				s.uncertain = true
			}
			pending = ""
			if e.Work != "" {
				s.workObserved = true
				s.uncertain = s.uncertain || e.Work == workUnresolved
			}
			if len(e.RequestIDs) > 0 {
				s.reserved = true
				s.workObserved = true
				for _, id := range e.RequestIDs {
					s.observedJobs[id] = true
				}
			}
			replayDrainSnapshot(e, index, &s)
			switch e.Operation {
			case "create":
				s.setID = e.ID
			case "session-open":
				s.sessionID = e.SessionID
			case "session-close":
				s.sessionID = ""
			case "delete":
				s.deleted = true
			}
		case "unknown":
			s.uncertain = true
			pending = ""
			if s.drainPhasePending {
				s.drainPhaseCompleted = true
				resetDrainPhase(&s)
			}
		}
	}
	s.uncertain = s.uncertain || pending != "" || s.sessionID != "" || s.drainPhasePending
	return s
}

func (d *Driver) record(e Event) error {
	if d.Journal.Append(e) != nil {
		return ErrJournal
	}
	return nil
}

// cancellationFence prevents a phase effect after cancellation is visible at
// the durable-intent boundary. It cannot revoke bytes already accepted by a
// remote service; the final check immediately before the call only narrows
// the local race and keeps context-insensitive SDK fakes from running after a
// cancellation observed by this process.
func (d *Driver) cancellationFence(ctx context.Context, operation string) error {
	if ctx != nil && ctx.Err() == nil && !controllerHandoffParentCanceled(ctx) {
		return nil
	}
	if d.record(Event{Kind: "unknown", Operation: operation}) != nil {
		return ErrJournal
	}
	return ErrQuarantine
}

// effect persists intent before an effect or work-bearing observation. A read
// result can reveal work that must survive restart, so it has the same ordering.
// A valid create/session identity and its work category share one result record.
func (d *Driver) effect(ctx context.Context, op string, ids []int64, call func(context.Context) (Event, error)) error {
	return d.effectWithIntent(ctx, op, ids, call)
}

func (d *Driver) effectWithIntent(ctx context.Context, op string, ids []int64, call func(context.Context) (Event, error)) error {
	if err := d.cancellationFence(ctx, op); err != nil {
		return err
	}
	if err := d.record(Event{Kind: "intent", Operation: op, RequestIDs: ids}); err != nil {
		return err
	}
	if err := d.cancellationFence(ctx, op); err != nil {
		return err
	}
	bounded, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	if err := d.cancellationFence(bounded, op); err != nil {
		return err
	}
	e, err := call(bounded)
	if err != nil {
		if d.record(Event{Kind: "unknown", Operation: op}) != nil {
			return ErrJournal
		}
		return ErrQuarantine // Never expose SDK URL, response body or error text.
	}
	e.Kind = "result"
	e.Operation = op
	if err := d.record(e); err != nil {
		return err
	}
	if e.Work == workUnresolved {
		return ErrQuarantine
	}
	return nil
}

// effectWithLockedHistory serializes the final exact-history check, the
// external create call, and its durable result against every journal append.
// A concurrent append is therefore either visible to the check and rejected,
// or ordered after the create result; it cannot slip between a snapshot and
// the API boundary.

func (d *Driver) createEffectWithLockedHistory(ctx context.Context, preCall func([]Event) error, call func(context.Context) (Event, error)) error {
	const op = "create"
	if err := d.cancellationFence(ctx, op); err != nil {
		return err
	}
	if err := d.record(Event{Kind: "intent", Operation: op}); err != nil {
		return err
	}
	if err := d.cancellationFence(ctx, op); err != nil {
		return err
	}
	bounded, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	if err := d.cancellationFence(bounded, op); err != nil {
		return err
	}
	return d.Journal.withEventsLocked(func(events []Event, appendLocked func(Event) error) error {
		if err := preCall(events); err != nil {
			return err
		}
		if bounded.Err() != nil || controllerHandoffParentCanceled(ctx) {
			if appendLocked(Event{Kind: "unknown", Operation: op}) != nil {
				return ErrJournal
			}
			return ErrQuarantine
		}
		e, err := call(bounded)
		if err != nil {
			if appendLocked(Event{Kind: "unknown", Operation: op}) != nil {
				return ErrJournal
			}
			return ErrQuarantine
		}
		e.Kind = "result"
		e.Operation = op
		if appendLocked(e) != nil {
			return ErrJournal
		}
		if e.Work == workUnresolved {
			return ErrQuarantine
		}
		return nil
	})
}

func boundedRead[T any](ctx context.Context, read func(context.Context) (T, error)) (T, error) {
	bounded, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	result, err := read(bounded)
	if err != nil {
		var zero T
		return zero, ErrRemote
	}
	return result, nil
}

func (d *Driver) owned(ctx context.Context, id int) (*scaleset.RunnerScaleSet, error) {
	var s *scaleset.RunnerScaleSet
	err := d.effect(ctx, "observe-owned", nil, func(c context.Context) (Event, error) {
		var err error
		s, err = d.API.GetScaleSet(c, id)
		if err != nil {
			return Event{}, err
		}
		// Ownership validation is part of the durable observation result.
		// A later matching zero must not erase an earlier loss of this proof.
		if s == nil || s.ID != id || s.Name != d.Approval.setName() || s.RunnerGroupID != d.Approval.RunnerGroupID || !slices.ContainsFunc(s.Labels, func(l scaleset.Label) bool { return l.Name == d.Approval.setName() }) {
			return Event{Work: workUnresolved}, nil
		}
		return Event{Work: statisticsWork(s.Statistics)}, nil
	})
	if err != nil {
		return nil, err
	}
	return s, nil
}

// Run is disabled because this API has no verified controller handoff input.
// Production execution enters through controllerHandoffEntry instead.
func (d *Driver) Run(ctx context.Context, phase string) error {
	return ErrApproval
}

func (d *Driver) runWithHandoff(ctx context.Context, phase string, proof *controllerHandoffProof) error {
	if d == nil || proof == nil {
		return ErrApproval
	}
	return d.run(ctx, phase, proof)
}

// run is the journal/API implementation. Production callers must pass through
// runWithHandoff; package tests exercise this core with synthetic adapters.
func (d *Driver) run(ctx context.Context, phase string, proof *controllerHandoffProof) error {
	if phase == beforeJITPhase || phase == "jit-loss" && proof != nil {
		return d.runJITBoundary(ctx, phase, proof)
	}
	if phase == replacementPhase {
		return d.runSessionReplacement(ctx, proof)
	}
	if ctx == nil {
		return ErrApproval
	}
	// Cleanup is never allowed to reach the journal or API unless the concrete
	// adapter advertises the conditional-delete contract. The pinned SDK's
	// unfenced ID-only delete is intentionally absent from the driver's API.
	if phase == "cleanup" {
		if d == nil || d.API == nil || d.Approval.RetainScaleSet {
			return ErrQuarantine
		}
		if _, ok := d.API.(ConditionalScaleSetDeleter); !ok {
			return ErrQuarantine
		}
	}
	s, release, err := authorizePhaseWithProof(d.Approval, d.Journal, phase, ctx, proof)
	if err != nil {
		return err
	}
	defer release()
	deadline := time.Now().Add(10 * time.Minute)
	if d.Approval.ExpiresAt.Before(deadline) {
		deadline = d.Approval.ExpiresAt
	}
	if proof != nil && proof.EffectiveDeadline.Before(deadline) {
		deadline = proof.EffectiveDeadline
	}
	ctx, cancel := context.WithDeadline(ctx, deadline)
	defer cancel()
	if proof != nil {
		stopParent := context.AfterFunc(proof.parent, cancel)
		defer stopParent()
		ctx = context.WithValue(ctx, controllerHandoffParentContextKey{}, proof.parent)
	}
	phaseEvent := Event{Kind: "phase", Operation: phase}
	if phase == "drain" {
		// The phase carries the already-created set identity. The journal
		// sequence assigned to this event is the only sequence a later drain
		// observation may use to discharge its phase-local fence.
		phaseEvent.ID = s.setID
	}
	if phase == "inspect" {
		// Consume the singleton inspect slot before preflight as well as before
		// the read. A failed preflight must not authorize a second attempt.
		if err := d.record(phaseEvent); err != nil {
			return err
		}
	}
	_, err = boundedRead(ctx, func(c context.Context) (bool, error) { return true, d.API.Preflight(c, d.Approval) })
	if err != nil {
		return ErrApproval
	}
	if phase == "inspect" {
		return d.inspect(ctx, s)
	}
	if err := d.record(phaseEvent); err != nil {
		return err
	}
	if phase == "create" {
		if validateCreatePrefix(d.Approval, d.Journal, phase, ctx, proof, true, d.Journal.Events()) != nil {
			return ErrQuarantine
		}
		inventory, err := boundedRead(ctx, d.API.Inventory)
		if err != nil {
			return err
		}
		if err = d.record(Event{Kind: "inventory", Digest: inventory}); err != nil {
			return err
		}
		existing, err := d.discover(ctx)
		if err != nil {
			return err
		}
		if existing != nil {
			return ErrQuarantine
		}
		if validateCreatePreEffectHistory(d.Approval, d.Journal, ctx, proof, inventory, false, d.Journal.Events()) != nil {
			return ErrQuarantine
		}
		// Runner-group visibility is mutable outside this process. Recheck the
		// complete remote authority after discovery, before durable create intent.
		// Keep this read outside the journal lock because adapters may inspect or
		// append observations to the journal while preflighting.
		if _, err := boundedRead(ctx, func(c context.Context) (bool, error) {
			return true, d.API.Preflight(c, d.Approval)
		}); err != nil {
			return ErrApproval
		}
		return d.createEffectWithLockedHistory(ctx, func(events []Event) error {
			return validateCreatePreEffectHistory(d.Approval, d.Journal, ctx, proof, inventory, true, events)
		}, func(c context.Context) (Event, error) {
			set, err := d.API.CreateScaleSet(c, &scaleset.RunnerScaleSet{Name: d.Approval.setName(), RunnerGroupID: d.Approval.RunnerGroupID, Labels: []scaleset.Label{{Name: d.Approval.setName(), Type: "System"}}, RunnerSetting: scaleset.RunnerSetting{DisableUpdate: true}})
			if err != nil || set == nil || set.ID <= 0 || set.Name != d.Approval.setName() || set.RunnerGroupID != d.Approval.RunnerGroupID || !set.RunnerSetting.DisableUpdate {
				return Event{}, ErrRemote
			}
			return Event{ID: set.ID, Work: statisticsWork(set.Statistics)}, nil
		})
	}
	if s.setID <= 0 || s.reserved {
		return ErrQuarantine
	}
	if phase == "drain" {
		if s.workObserved || len(s.observedJobs) != 0 {
			return ErrQuarantine
		}
		return d.drain(ctx, s.setID)
	}
	set, err := d.owned(ctx, s.setID)
	if err != nil {
		return err
	}
	if phase == "cleanup" {
		s = replayWithApproval(d.Journal.Events(), &d.Approval) // Includes the just-completed owned read.
		// Aggregate zero alone never authorizes deletion. This scope has never
		// issued JIT/acquired a job, has no unresolved session, and must match
		// its original runner inventory as well as its immutable create receipt.
		// No terminal-job reconciliation exists in this bounded harness.
		// A closed session or aggregate zero never clears observed requests.
		if s.uncertain || s.workObserved || len(s.observedJobs) != 0 || set.Statistics == nil || *set.Statistics != (scaleset.RunnerScaleSetStatistic{}) {
			return ErrQuarantine
		}
		inventory, err := boundedRead(ctx, d.API.Inventory)
		if err != nil {
			return err
		}
		if s.inventory == "" || inventory != s.inventory {
			return ErrQuarantine
		}
		deleter, ok := d.API.(ConditionalScaleSetDeleter)
		if !ok {
			return ErrQuarantine
		}
		expectation := ScaleSetDeletionExpectation{ScaleSetID: s.setID, ScaleSetName: set.Name, RunnerGroupID: set.RunnerGroupID, OwnerNonce: d.Approval.OwnerNonce, OwnershipLabel: d.Approval.setName(), Statistics: *set.Statistics, InventoryDigest: inventory}
		if !expectation.matches(d.Approval, set) {
			return ErrQuarantine
		}
		if err := d.effect(ctx, "delete", nil, func(c context.Context) (Event, error) {
			fence, err := deleter.PrepareScaleSetDeletion(c, expectation)
			if err != nil || !fence.matches(expectation) {
				return Event{}, ErrRemote
			}
			if err := c.Err(); err != nil {
				return Event{}, err
			}
			return Event{}, deleter.DeleteScaleSetIfOwned(c, fence)
		}); err != nil {
			return err
		}
		after, err := boundedRead(ctx, d.API.Inventory)
		if err != nil {
			return err
		}
		if after != s.inventory {
			return ErrQuarantine
		}
		return d.record(Event{Kind: "observation", Operation: "inventory", Digest: after})
	}
	// A pinned container does not pin the listener if GitHub can request an
	// update. Recheck server state before session/JIT effects; observation and
	// otherwise verified empty cleanup remain possible after setting drift.
	if !set.RunnerSetting.DisableUpdate {
		return ErrQuarantine
	}
	if phase == "jit-loss" {
		ref, err := d.runner(ctx, s.setID)
		if err != nil {
			return err
		}
		if ref != nil {
			return ErrQuarantine
		}
		return d.effect(ctx, "jit", nil, func(c context.Context) (Event, error) {
			result, err := d.API.GenerateJIT(c, s.setID, d.Approval.workerName())
			// Deliberately suppress the response, including JIT and runner ID.
			// Both remote failure and response suppression retain one reservation.
			if result != nil {
				result.EncodedJITConfig = ""
			}
			if d.record(Event{Kind: "response", Operation: "jit", Succeeded: err == nil}) != nil {
				return Event{}, ErrJournal
			}
			return Event{}, ErrBarrier
		})
	}
	return d.probe(ctx, phase, s.setID)
}

func (d *Driver) inspect(ctx context.Context, s state) error {
	if s.setID == 0 { // Discovery is evidence only; never adopt an ambiguous create.
		_, err := d.discover(ctx)
		return err
	}
	set, err := d.owned(ctx, s.setID)
	if err != nil {
		return err
	}
	if s.deleted && set != nil {
		// A durable delete result contradicts a surviving owned set. Keep the
		// owned read receipt, but never record the set as safe inspection.
		return ErrQuarantine
	}
	ref, err := d.runner(ctx, s.setID)
	if err != nil {
		return err
	}
	if ref != nil && (ref.Name != d.Approval.workerName() || ref.RunnerScaleSetID != s.setID || ref.ID <= 0) {
		return ErrQuarantine
	}
	e := Event{Kind: "observation", Operation: "inspect"}
	if set.Statistics != nil {
		e.Count = set.Statistics.TotalAssignedJobs
	}
	if ref != nil {
		e.ID = ref.ID
	}
	return d.record(e) // Observation never releases the reservation or uncertainty.
}
