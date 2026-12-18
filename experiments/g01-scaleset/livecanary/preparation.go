package livecanary

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"reflect"
	"slices"
	"syscall"
	"time"

	"github.com/1XP-AI/gh-runnerd/experiments/g02-auth/handoff"
)

// authorizePhase is the canonical local gate shared by preparation and Run.
// It returns a held execution lease. It never records a phase or contacts APIs.
func authorizePhase(a Approval, j Journal, phase string) (state, func(), error) {
	return authorizePhaseWithProof(a, j, phase, context.Background(), nil)
}

func authorizePhaseWithProof(a Approval, j Journal, phase string, ctx context.Context, proof *controllerHandoffProof) (state, func(), error) {
	if a.Validate(time.Now()) != nil || !slices.Contains(a.Phases, phase) {
		return state{}, nil, ErrApproval
	}
	if j == nil {
		return state{}, nil, ErrJournal
	}
	release, e := j.authorize(a)
	if e != nil {
		return state{}, nil, ErrJournal
	}
	events := j.Events()
	if err := validateCreatePrefix(a, j, phase, ctx, proof, false, events); err != nil {
		release()
		return state{}, nil, err
	}
	s := replayWithApproval(events, &a)
	if phase == replacementPhase || jitBoundaryPhase(phase) && proof != nil {
		s = replayWithApproval(events[:7], &a)
	}
	// Every approved phase, including the read-only inspect slot, is consumed
	// by its durable phase record. A second inspect must not become a fresh
	// authority merely because its implementation has no external write. One
	// inspect remains available to examine an uncertain or durably deleted
	// state; its own phase record then prevents another attempt. Deletion still
	// fences every phase that could perform a further effect.
	invalid := (phase != "inspect" && s.uncertain) || s.phaseSeen[phase] || (s.deleted && phase != "inspect")
	// The create prefix has already been checked. A verified handoff is the
	// sole exact one-event exception to the empty legacy prefix.
	invalid = invalid || (phase == "create" && s.setID != 0)
	invalid = invalid || (phase != "create" && phase != "inspect" && (s.setID <= 0 || s.reserved))
	invalid = invalid || (phase == "cleanup" && (s.workObserved || len(s.observedJobs) != 0 || s.inventory == ""))
	if invalid {
		release()
		return state{}, nil, ErrQuarantine
	}
	return s, release, nil
}

// validateCreatePrefix is the exact create-event grammar shared by the
// pre-phase authorization check and Driver's post-phase check.
func validateCreatePrefix(a Approval, j Journal, phase string, ctx context.Context, proof *controllerHandoffProof, post bool, events []Event) error {
	if phase == beforeJITPhase || phase == "jit-loss" && proof != nil {
		fj, ok := j.(*FileJournal)
		if !ok || proof == nil {
			return ErrQuarantine
		}
		return jitBoundaryAdmission(a, fj, proof.RawApprovalSHA256, phase, events, proof, ctx, post)
	}
	if phase == replacementPhase {
		fj, ok := j.(*FileJournal)
		if !ok || proof == nil {
			return ErrQuarantine
		}
		return replacementAdmission(a, fj, proof.RawApprovalSHA256, events, proof, ctx, post)
	}
	if phase != "create" {
		if proof != nil {
			if proof.Phase != phase || !proof.validAt(ctx, a, j, time.Now()) || len(events) != proof.HandoffSequence || !proof.matchesEvent(events[len(events)-1]) {
				return ErrQuarantine
			}
		} else if controllerPhaseConsumed(events, phase) && !replayWithApproval(events, &a).phaseSeen[phase] {
			return ErrQuarantine
		}
		return nil
	}
	if proof == nil {
		if !post && len(events) == 0 {
			return nil
		}
		if post && len(events) == 1 && reflect.DeepEqual(events[0], Event{Sequence: 1, Kind: "phase", Operation: "create"}) {
			return nil
		}
		return ErrQuarantine
	}
	if !proof.validAt(ctx, a, j, time.Now()) {
		return ErrQuarantine
	}
	if !post {
		if len(events) == 1 && proof.matchesEvent(events[0]) {
			return nil
		}
		return ErrQuarantine
	}
	if len(events) == 2 && proof.matchesEvent(events[0]) && reflect.DeepEqual(events[1], Event{Sequence: 2, Kind: "phase", Operation: "create"}) {
		return nil
	}
	return ErrQuarantine
}

// validateCreatePreEffectHistory fences observations made after the phase
// gate. It is checked before and after the durable create intent so an
// unrelated or uncertain event cannot be hidden by inventory/discovery.
func validateCreatePreEffectHistory(a Approval, j Journal, ctx context.Context, proof *controllerHandoffProof, inventory string, createIntentRecorded bool, events []Event) error {
	offset := 0
	if proof != nil {
		if !proof.validAt(ctx, a, j, time.Now()) || len(events) == 0 || !proof.matchesEvent(events[0]) {
			return ErrQuarantine
		}
		offset = 1
	}
	expected := []Event{
		{Sequence: offset + 1, Kind: "phase", Operation: "create"},
		{Sequence: offset + 2, Kind: "inventory", Digest: inventory},
		{Sequence: offset + 3, Kind: "intent", Operation: "observe-discovery"},
		{Sequence: offset + 4, Kind: "result", Operation: "observe-discovery"},
	}
	if createIntentRecorded {
		expected = append(expected, Event{Sequence: offset + 5, Kind: "intent", Operation: "create"})
	}
	if len(events) != offset+len(expected) {
		return ErrQuarantine
	}
	for index, event := range expected {
		if !reflect.DeepEqual(events[offset+index], event) {
			return ErrQuarantine
		}
	}
	return nil
}

type PreparedIdentity struct {
	Device uint64 `json:"device"`
	Inode  uint64 `json:"inode"`
}
type PreparationReceipt struct {
	Version            int                  `json:"version"`
	Status             string               `json:"status"`
	Phase              string               `json:"phase"`
	ApprovalDigest     string               `json:"approval_digest"`
	State              PreparedIdentity     `json:"state"`
	Journal            PreparedIdentity     `json:"journal"`
	Claim              PreparedIdentity     `json:"claim"`
	AdmissionDirectory PreparedIdentity     `json:"admission_directory"`
	JournalDigest      string               `json:"journal_digest"`
	ClaimDigest        string               `json:"claim_digest"`
	RootBinding        *handoff.RootBinding `json:"root_binding,omitempty"`
}

const pairedPreparationPhase = "paired-terminal"

func preparedIdentity(i os.FileInfo) PreparedIdentity {
	s := i.Sys().(*syscall.Stat_t)
	return PreparedIdentity{uint64(s.Dev), s.Ino}
}
func preparedDigest(f *os.File, limit int64) (string, error) {
	i, e := f.Stat()
	if e != nil || i.Size() < 1 || i.Size() > limit {
		return "", ErrJournal
	}
	h := sha256.New()
	n, e := io.Copy(h, io.NewSectionReader(f, 0, limit+1))
	if e != nil || n != i.Size() {
		return "", ErrJournal
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// PrepareJournal performs local state preparation only. OpenJournal may create
// and pin a journal or append an explicitly permitted authority renewal. It
// never reads credentials, constructs APIs, or records a phase/remote intent.
// The receipt is captured under the canonical lease, which is released before
// return. Consumers must compare these exact receipts before subsequent effects.
func PrepareJournal(directory string, a Approval, phase string) (PreparationReceipt, error) {
	return prepareJournal(directory, a, phase, OpenJournal)
}

// controllerExperimentRootBinding derives the credential-free identity from
// the independently selected controller roots. Caller-supplied bindings are
// compared with this value, never used as the source of the receipt.
func controllerExperimentRootBinding() (handoff.RootBinding, error) {
	policy, workflow, issuer, err := handoff.DecodePublicPolicy([]byte(controllerExperimentPolicyJSON), "controller", time.Now())
	if err != nil || (policy.Version != 3 && policy.Version != 4) || policy.Source != handoff.ReusableCalleeSource {
		return handoff.RootBinding{}, ErrApproval
	}
	actual, err := handoff.NewRootBinding(workflow, issuer)
	if err != nil {
		return handoff.RootBinding{}, ErrApproval
	}
	return actual, nil
}

// VerifyControllerExperimentRootBinding checks the independently compiled
// controller policy before preparation can create or inspect local state.
// The binding is public identity evidence only; it never carries credentials
// or selects a root.
func VerifyControllerExperimentRootBinding(expected handoff.RootBinding) error {
	if !expected.Valid() {
		return ErrApproval
	}
	actual, err := controllerExperimentRootBinding()
	if err != nil || !actual.Equal(expected) {
		return ErrApproval
	}
	return nil
}

// PrepareJournalWithRootBinding is the reusable-callee preparation contract.
// The selected controller roots are checked before journal preparation and the
// resulting credential-free identity is returned for broker comparison.
func PrepareJournalWithRootBinding(directory string, a Approval, phase string, expected handoff.RootBinding) (PreparationReceipt, error) {
	return prepareJournalWithRootBinding(directory, a, phase, expected, OpenJournal)
}

func prepareWithControllerRootBinding(expected handoff.RootBinding, prepare func() (PreparationReceipt, error)) (PreparationReceipt, error) {
	actual, err := controllerExperimentRootBinding()
	if err != nil || !expected.Equal(actual) {
		return PreparationReceipt{}, ErrApproval
	}
	receipt, err := prepare()
	if err != nil {
		return PreparationReceipt{}, err
	}
	receipt.RootBinding = &actual
	return receipt, nil
}

func prepareJournalWithRootBinding(directory string, a Approval, phase string, expected handoff.RootBinding, open func(string, Approval) (*FileJournal, error)) (PreparationReceipt, error) {
	return prepareWithControllerRootBinding(expected, func() (PreparationReceipt, error) {
		return prepareJournal(directory, a, phase, open)
	})
}

// PreparePairedJournal is the paired terminal's explicit local preparation
// contract. It proves the already-completed controller create prerequisite and
// its admission claim under controller authority; it does not borrow cleanup
// authority and never reads credentials, worker input or contacts a remote
// service.
func PreparePairedJournal(directory string, a Approval) (PreparationReceipt, error) {
	return preparePairedJournal(directory, a, OpenJournal)
}

func pairedPreparationReady(a Approval, now time.Time) bool {
	if a.Validate(now) != nil || a.WorkflowRunID <= 0 {
		return false
	}
	want := map[string]bool{"create": false, "inspect": false, "cleanup": false}
	verification := false
	for _, phase := range a.Phases {
		if _, ok := want[phase]; ok {
			want[phase] = true
		}
		if phase == "before-ack" || phase == "after-ack" || phase == "before-acquire" || phase == "acquire-loss" || phase == "drain" {
			verification = true
		}
	}
	return verification && want["create"] && want["inspect"] && want["cleanup"]
}

func preparePairedJournal(directory string, a Approval, open func(string, Approval) (*FileJournal, error)) (receipt PreparationReceipt, err error) {
	if !pairedPreparationReady(a, time.Now()) || open == nil {
		return receipt, ErrApproval
	}
	j, e := open(directory, a)
	if e != nil {
		return receipt, ErrJournal
	}
	defer func() {
		if j.Close() != nil {
			receipt = PreparationReceipt{}
			err = ErrJournal
		}
	}()
	release, e := j.authorize(a)
	if e != nil {
		return receipt, ErrJournal
	}
	defer release()
	if _, e = parseCompletedCreateHistory(j.Events()); e != nil {
		return receipt, ErrQuarantine
	}
	jd, e := preparedDigest(j.file, 1<<20)
	if e != nil {
		return receipt, e
	}
	cd, e := preparedDigest(j.claim.file, 4096)
	if e != nil {
		return receipt, e
	}
	ji, e := j.file.Stat()
	if e != nil {
		return receipt, ErrJournal
	}
	ci, e := j.claim.file.Stat()
	if e != nil || !j.ownsCurrentJournal() || !j.claim.matches(j) {
		return receipt, ErrJournal
	}
	receipt = PreparationReceipt{Version: 1, Status: "controller_journal_prepared", Phase: pairedPreparationPhase, ApprovalDigest: approvalDigest(a), State: preparedIdentity(j.directoryInfo), Journal: preparedIdentity(ji), Claim: preparedIdentity(ci), AdmissionDirectory: preparedIdentity(j.claim.rootInfo), JournalDigest: jd, ClaimDigest: cd}
	return receipt, nil
}

func prepareJournal(directory string, a Approval, phase string, open func(string, Approval) (*FileJournal, error)) (receipt PreparationReceipt, err error) {
	return prepareJournalSnapshot(directory, a, phase, open, "")
}
func prepareJournalSnapshot(directory string, a Approval, phase string, open func(string, Approval) (*FileJournal, error), raw string) (receipt PreparationReceipt, err error) {
	if a.Validate(time.Now()) != nil || !slices.Contains(a.Phases, phase) || open == nil {
		return receipt, ErrApproval
	}
	j, e := open(directory, a)
	if e != nil {
		return receipt, ErrJournal
	}
	defer func() {
		if j.Close() != nil {
			receipt = PreparationReceipt{}
			err = ErrJournal
		}
	}()
	var release func()
	if jitBoundaryPhase(phase) {
		release, e = j.authorize(a)
		if e == nil {
			e = jitBoundaryAdmission(a, j, raw, phase, j.Events(), nil, context.Background(), false)
		}
		if e != nil && release != nil {
			release()
			release = nil
		}
	} else if phase == replacementPhase {
		release, e = j.authorize(a)
		if e == nil {
			e = replacementAdmission(a, j, raw, j.Events(), nil, context.Background(), false)
		}
		if e != nil && release != nil {
			release()
			release = nil
		}
	} else {
		_, release, e = authorizePhase(a, j, phase)
	}
	if e != nil {
		return receipt, e
	}
	defer release()
	if jitBoundaryPhase(phase) {
		j.mu.Lock()
		defer j.mu.Unlock()
		if _, err := jitBoundaryCreatePrefix(a, j, raw, phase, j.events); err != nil || !j.jitBoundaryPhysicalLocked() {
			return receipt, ErrQuarantine
		}
	}
	jd, e := preparedDigest(j.file, 1<<20)
	if e != nil {
		return receipt, e
	}
	cd, e := preparedDigest(j.claim.file, 4096)
	if e != nil {
		return receipt, e
	}
	ji, e := j.file.Stat()
	if e != nil {
		return receipt, ErrJournal
	}
	ci, e := j.claim.file.Stat()
	if e != nil || !j.ownsCurrentJournal() || !j.claim.matches(j) {
		return receipt, ErrJournal
	}
	receipt = PreparationReceipt{Version: 1, Status: "controller_journal_prepared", Phase: phase, ApprovalDigest: approvalDigest(a), State: preparedIdentity(j.directoryInfo), Journal: preparedIdentity(ji), Claim: preparedIdentity(ci), AdmissionDirectory: preparedIdentity(j.claim.rootInfo), JournalDigest: jd, ClaimDigest: cd}
	if jitBoundaryPhase(phase) && (!j.authorityHeld(a) || !j.jitBoundaryPhysicalLocked()) {
		return PreparationReceipt{}, ErrJournal
	}
	return receipt, nil
}
