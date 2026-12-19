package enrollment

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"regexp"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/1XP-AI/gh-runnerd/experiments/g02-auth/handoff"
)

// BrokerFiles are private paths only. Credentials are accepted exclusively from
// the supplied owned stdin descriptor, never flags, environment or these files.
type controllerApproval struct {
	RetainScaleSet  bool                `json:"retain_scale_set,omitempty"`
	GroupPolicy     handoff.GroupPolicy `json:"group_policy,omitzero"`
	ManagementScope string              `json:"management_scope,omitempty"`

	AppID          int64  `json:"app_id"`
	InstallationID int64  `json:"installation_id"`
	Organization   string `json:"organization"`
	Repository     string `json:"repository"`
	RepositoryID   int64  `json:"repository_id"`
	RunnerGroupID  int64  `json:"runner_group_id"`
	OwnerNonce     string `json:"owner_nonce"`
	HarnessSHA     string `json:"harness_sha"`
	WorkflowSHA    string `json:"workflow_sha"`
	WorkflowRef    string `json:"workflow_ref"`
	WorkflowPath   string `json:"workflow_path"`
	WorkflowRunID  int64  `json:"workflow_run_id"`
	// WorkflowActorID is checked against the observed Actions run before provenance admission.
	WorkflowActorID int64     `json:"workflow_actor_id,omitempty"`
	Controller      string    `json:"controller"`
	ExpiresAt       time.Time `json:"expires_at"`
	ActionsHosts    []string  `json:"actions_hosts"`
	Phases          []string  `json:"phases"`
}

var brokerNonce = regexp.MustCompile(`^[a-f0-9]{32}$`)
var brokerWorkflow = regexp.MustCompile(`^\.github/workflows/[a-zA-Z0-9_-]+\.ya?ml$`)

func (c controllerApproval) needsVerification() bool {
	return slices.ContainsFunc(c.Phases, func(phase string) bool {
		return phase == "before-ack" || phase == "after-ack" || phase == "before-acquire" || phase == "acquire-loss" || phase == "drain" || phase == "session-replacement" || phase == "before-jit"
	})
}
func (c controllerApproval) validate(a BrokerApproval, now time.Time) error {
	if c.WorkflowRunID < 0 || (c.WorkflowRunID == 0 && c.WorkflowActorID != 0) || (c.WorkflowRunID > 0 && c.WorkflowActorID <= 0) {
		return errBroker
	}
	if c.RetainScaleSet && ((c.GroupPolicy.Version != 2 && c.GroupPolicy.Version != 3) || c.WorkflowRunID <= 0 || c.WorkflowRef == "" || (a.Phase != "create" && a.Phase != "paired-terminal")) {
		return errBroker
	}
	if !c.GroupPolicy.Equal(a.GroupPolicy) || !c.GroupPolicy.Valid(c.Organization+"/"+c.Repository, c.WorkflowPath) {
		return errBroker
	}
	if c.ManagementScope != a.ManagementScope || (c.ManagementScope != "" && c.ManagementScope != organizationOnlyManagementScope) {
		return errBroker
	}
	if c.OwnerNonce != a.OwnerNonce || c.AppID != a.AppID || c.InstallationID != a.InstallationID || c.Organization != a.Organization || c.Repository != a.Repository || c.RepositoryID != a.RepositoryID || c.RunnerGroupID != a.RunnerGroupID || c.HarnessSHA != a.ControllerHarnessSHA || !brokerSHA40.MatchString(c.HarnessSHA) || !brokerSHA40.MatchString(c.WorkflowSHA) || !brokerNonce.MatchString(c.OwnerNonce) || !brokerWorkflow.MatchString(c.WorkflowPath) || !brokerComponent.MatchString(c.Controller) || !c.ExpiresAt.After(now.Add(time.Minute)) || c.ExpiresAt.After(now.Add(24*time.Hour)) || c.ExpiresAt.Before(a.ExpiresAt) || len(c.ActionsHosts) < 1 || len(c.ActionsHosts) > 8 || len(c.Phases) < 1 || len(c.Phases) > len(brokerPhases) || c.needsVerification() != a.AllowVerificationAuthority || (c.needsVerification() && c.WorkflowRunID < 1) {
		return errBroker
	}
	if a.Mode == "paired-terminal" {
		if !a.AllowVerificationAuthority || !c.needsVerification() || c.WorkflowRunID < 1 {
			return errBroker
		}
		for _, phase := range []string{"create", "inspect", "cleanup"} {
			if !slices.Contains(c.Phases, phase) {
				return errBroker
			}
		}
	} else if !slices.Contains(c.Phases, a.Phase) {
		return errBroker
	}
	seen := map[string]bool{}
	for _, host := range c.ActionsHosts {
		validated, err := brokerActionsHost("https://" + host)
		if err != nil || validated != host || seen[host] {
			return errBroker
		}
		seen[host] = true
	}
	seen = map[string]bool{}
	for _, phase := range c.Phases {
		if !brokerPhases[phase] || seen[phase] {
			return errBroker
		}
		seen[phase] = true
	}
	return nil
}

// A controller approval carries one stable, reviewed authority whose phase set
// may cover successive controller invocations. This is only a structural
// shape guard: it requires the requested outer phase to be included, but does
// not attest that workflow input selected that phase; that capability remains
// an explicit gate. Paired-terminal intentionally has its own fixed
// multi-step sequence.
func controllerApprovalShapeMatchesPhase(a BrokerApproval, c controllerApproval) bool {
	if a.Mode != "controller" {
		return true
	}
	return slices.Contains(c.Phases, a.Phase)
}

func readBrokerPrivateJSON(path string, target any) ([]byte, error) {
	file, err := openBrokerPrivateFile(path, 0600, 16384)
	if err != nil {
		return nil, errBroker
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, 16385))
	if err != nil || len(data) > 16384 || decodeBrokerJSON(data, target, true) != nil {
		return nil, errBroker
	}
	return data, nil
}
func readBrokerInput(parent context.Context, input *os.File) (brokerInput, error) {
	if input == nil {
		return brokerInput{}, errBroker
	}
	defer input.Close()
	info, err := input.Stat()
	if err != nil {
		return brokerInput{}, errBroker
	}
	s, ok := info.Sys().(*syscall.Stat_t)
	if !ok || s.Uid != uint32(os.Getuid()) || info.Mode().Perm()&0077 != 0 || !((info.Mode().IsRegular() && s.Nlink == 1) || info.Mode()&os.ModeNamedPipe != 0) {
		return brokerInput{}, errBroker
	}
	ctx, cancel := context.WithTimeout(parent, 30*time.Second)
	defer cancel()
	data, err := readPrivateInput(ctx, input, 65536)
	defer clear(data)
	var result brokerInput
	if err != nil || len(data) > 65536 || ctx.Err() != nil || decodeBrokerJSON(data, &result, true) != nil || len(result.PEM) > 32768 || len(result.VerificationToken) > 1024 {
		return brokerInput{}, errBroker
	}
	return result, nil
}

const brokerProvenanceMaximumDuration = 10 * time.Minute

func brokerProvenanceContext(parent context.Context, a BrokerApproval, c controllerApproval, now time.Time) (context.Context, context.CancelFunc, error) {
	if parent == nil || parent.Err() != nil || now.IsZero() || a.ExpiresAt.IsZero() || c.ExpiresAt.IsZero() || !a.ExpiresAt.After(now) || !c.ExpiresAt.After(now) {
		return nil, nil, errBroker
	}
	deadline := now.Add(brokerProvenanceMaximumDuration)
	deadline = minTime(deadline, a.ExpiresAt)
	deadline = minTime(deadline, c.ExpiresAt)
	if parentDeadline, ok := parent.Deadline(); ok {
		deadline = minTime(deadline, parentDeadline)
	}
	if !deadline.After(now) {
		return nil, nil, errBroker
	}
	ctx, cancel := context.WithDeadline(parent, deadline)
	return ctx, cancel, nil
}

func brokerWorkflowReceipt(ctx context.Context, api *brokerAPI, a BrokerApproval, c controllerApproval, controllerDigest string, claimed ...*brokerJournal) (*BrokerProvenanceReceipt, error) {
	return brokerWorkflowReceiptForRequest(ctx, api, a, c, controllerDigest, nil, claimed...)
}

func brokerWorkflowReceiptForRequest(ctx context.Context, api *brokerAPI, a BrokerApproval, c controllerApproval, controllerDigest string, selected *BrokerProvenanceRequest, claimed ...*brokerJournal) (*BrokerProvenanceReceipt, error) {
	if ctx == nil || ctx.Err() != nil || api == nil || (api.provenance == nil && api.provenanceFactory == nil) || (api.provenance != nil && api.provenanceFactory != nil) {
		return nil, errBroker
	}
	root := api.provenanceRoot
	if !root.Valid() {
		return nil, errBroker
	}
	if len(claimed) > 1 || (len(claimed) == 1 && (claimed[0] == nil || claimed[0].check() != nil)) {
		return nil, errBroker
	}
	claimCheck := func() error {
		if len(claimed) == 1 {
			return claimed[0].check()
		}
		return nil
	}
	adapter := api.provenance
	var err error
	if api.provenanceFactory != nil {
		if len(claimed) != 1 {
			return nil, errBroker
		}
		adapter, err = api.provenanceFactory(claimCheck)
		if err != nil || adapter == nil || ctx.Err() != nil || claimCheck() != nil {
			return nil, errBroker
		}
	}
	var request BrokerProvenanceRequest
	if selected == nil {
		request, err = brokerProvenanceRequest(a, c, adapter.Source())
	} else {
		request = *selected
		if !selectedBrokerRequestMatchesApproval(a, c, request, adapter.Source()) {
			err = errBroker
		}
	}
	if err != nil || request.ControllerApprovalSHA256 != controllerDigest {
		return nil, errBroker
	}
	var provenanceLedger *brokerAdmission
	var provenanceEvent brokerWorkflowProvenanceEvent
	dispatchState := brokerWorkflowProvenanceDispatchState{attempted: true}
	_, accountWorkflowGET := adapter.(*workflowProvenanceAdapter)
	recordNoDispatch := func() {
		if provenanceLedger == nil {
			return
		}
		provenanceEvent.Kind = "workflow_provenance_get_not_dispatched"
		if claimed[0].append("workflow_provenance_get_not_dispatched", brokerWorkflowProvenanceMetadata(provenanceEvent)) == nil && provenanceLedger.recordWorkflowProvenanceNotDispatched(provenanceEvent) == nil {
			return
		}
		// A failed no-dispatch record must not release the account-wide
		// intent. If no start was durable yet, retain one now so replay
		// remains fenced rather than guessing that no request happened.
		provenanceEvent.Kind = "workflow_provenance_get_started"
		if provenanceLedger.workflowProvenancePending == nil {
			_ = provenanceLedger.beginWorkflowProvenance(provenanceEvent)
		}
	}
	if len(claimed) == 1 && accountWorkflowGET {
		if api.admissionDirectory == nil || api.syncDirectory == nil {
			return nil, errBroker
		}
		directory, e := api.admissionDirectory()
		if e != nil {
			return nil, errBroker
		}
		provenanceLedger, e = openBrokerAdmissionLedger(directory, a, claimed[0], api.syncDirectory)
		if e != nil {
			return nil, errBroker
		}
		defer provenanceLedger.close()
		provenanceEvent, e = brokerWorkflowProvenanceEventFor(a, c, claimed[0], adapter.Source())
		if e != nil {
			return nil, errBroker
		}
		// The attempt journal is already held and records the non-secret GET
		// intent. The account-wide start follows while its fixed lock is held;
		// either durable record precedes the HTTP boundary.
		if claimed[0].append("workflow_provenance_get_started", brokerWorkflowProvenanceMetadata(provenanceEvent)) != nil {
			recordNoDispatch()
			return nil, errBroker
		}
		if provenanceLedger.beginWorkflowProvenance(provenanceEvent) != nil {
			recordNoDispatch()
			return nil, errBroker
		}
	}
	provenanceCtx, cancel, err := brokerProvenanceContext(ctx, a, c, api.now())
	if err != nil {
		recordNoDispatch()
		return nil, errBroker
	}
	defer cancel()
	if claimCheck() != nil {
		recordNoDispatch()
		return nil, errBroker
	}
	// Once the account start is durable, a timeout, transport failure or lost
	// response is ambiguous and intentionally remains pending. The adapter only
	// clears that ambiguity when it proves failure before entering observation.
	provenanceCtx = context.WithValue(provenanceCtx, brokerWorkflowProvenanceDispatchStateKey{}, &dispatchState)
	receipt, err := adapter.Attest(provenanceCtx, request)
	if err != nil || provenanceCtx.Err() != nil || claimCheck() != nil || receipt.Validate(request, api.now()) != nil || receipt.ExpiresAt.Before(a.ExpiresAt) {
		if provenanceLedger != nil && !dispatchState.attempted {
			recordNoDispatch()
		}
		return nil, errBroker
	}
	if provenanceCtx.Err() != nil || claimCheck() != nil || root.Verify(request, receipt, api.now()) != nil || adapter.Verify(provenanceCtx, request, receipt) != nil || provenanceCtx.Err() != nil || claimCheck() != nil {
		return nil, errBroker
	}
	if provenanceLedger != nil {
		if claimed[0].append("workflow_provenance_get_observed", brokerWorkflowProvenanceMetadata(provenanceEvent)) != nil {
			return nil, errBroker
		}
		provenanceEvent.Kind = "workflow_provenance_get_confirmed"
		if provenanceLedger.confirmWorkflowProvenance(provenanceEvent) != nil {
			return nil, errBroker
		}
	}
	return &receipt, nil
}

func brokerWorkflowProvenanceMetadata(event brokerWorkflowProvenanceEvent) map[string]any {
	return map[string]any{
		"controller_approval_sha256": event.ControllerApprovalSHA256,
		"source":                     event.Source,
		"workflow_run_id":            event.WorkflowRunID,
		"workflow_ref":               event.WorkflowRef,
		"workflow_sha":               event.WorkflowSHA,
		"workflow_path":              event.WorkflowPath,
	}
}

// runBrokerWithAPI is a test seam for the shared broker phases. The public
// command entrypoint uses RunBrokerExperiment and its sealed v3 grant selection.
// RunBroker is an inert compatibility stub. Live-capable G01 issuance must
// enter through RunBrokerExperiment, which requires the sealed v3 reusable-
// callee grant and nonzero GroupPolicy v2 before effects.
func RunBroker(ctx context.Context, files BrokerFiles, input *os.File) (BrokerResult, error) {
	return BrokerResult{}, errBroker
}

func runBrokerWithAPI(ctx context.Context, files BrokerFiles, input *os.File, api *brokerAPI) (BrokerResult, error) {
	return runBrokerWithPrivateHandoff(ctx, files, input, api, nil)
}

// runBrokerWithPrivateHandoff is internal; public execution supplies the exact
// selected experimental assembly before reaching this shared implementation.
func runBrokerWithPrivateHandoff(ctx context.Context, files BrokerFiles, input *os.File, api *brokerAPI, assembly *brokerHandoffAssembly) (BrokerResult, error) {
	if ctx == nil || api == nil || !brokerCanonicalPath(files.StateDirectory) {
		return BrokerResult{}, errBroker
	}
	var approval BrokerApproval
	if _, err := readBrokerPrivateJSON(files.ApprovalPath, &approval); err != nil || approval.validate(api.now()) != nil {
		return BrokerResult{}, errBroker
	}
	if approval.GroupPolicy.Version >= 2 && (assembly == nil || !assembly.experimental) {
		return BrokerResult{}, errBroker
	}
	if approval.Mode != "paired-terminal" && (files.WorkerApproval != "" || files.WorkerStateDirectory != "") {
		return BrokerResult{}, errBroker
	}
	if approval.Mode == "paired-terminal" && (files.WorkerApproval == "" || files.WorkerStateDirectory == "") {
		return BrokerResult{}, errBroker
	}
	if approval.Mode == "paired-terminal" && (!brokerCanonicalPath(files.ControllerStateDirectory) || !brokerCanonicalPath(files.WorkerApproval) || !brokerCanonicalPath(files.WorkerStateDirectory)) {
		return BrokerResult{}, errBroker
	}
	if assembly != nil && ((!assembly.experimental && (approval.Mode != "controller" || approval.Phase != "create")) || !assembly.valid(api.provenanceRoot)) {
		return BrokerResult{}, errBroker
	}
	var binary *verifiedBrokerBinary
	var controller controllerApproval
	var controllerData []byte
	var controllerRoot *os.Root
	var workerPlan *brokerWorkerPlan
	var provenance *BrokerProvenanceReceipt
	if approval.Mode == "controller" || approval.Mode == "paired-terminal" {
		if !brokerSHA256.MatchString(approval.ControllerBinarySHA256) || !brokerSHA256.MatchString(approval.ControllerApprovalSHA256) || !brokerSHA40.MatchString(approval.ControllerHarnessSHA) {
			return BrokerResult{}, errBroker
		}
		var err error
		controllerData, err = readBrokerPrivateJSON(files.ControllerApproval, &controller)
		digest := sha256.Sum256(controllerData)
		if err != nil || hex.EncodeToString(digest[:]) != approval.ControllerApprovalSHA256 || controller.validate(approval, api.now()) != nil || !controllerApprovalShapeMatchesPhase(approval, controller) {
			return BrokerResult{}, errBroker
		}
		binary, err = brokerBinaryOpener(files.ControllerBinary, approval)
		if err != nil {
			return BrokerResult{}, errBroker
		}
		defer binary.file.Close()
		controllerRoot, err = openBrokerPrivateDirectory(files.ControllerStateDirectory)
		if err != nil {
			return BrokerResult{}, errBroker
		}
		defer controllerRoot.Close()
		if approval.Mode == "paired-terminal" {
			workerPlan, err = openBrokerWorkerPlan(files.WorkerApproval, files.WorkerStateDirectory, files.ControllerStateDirectory, approval, controller)
			if err != nil {
				return BrokerResult{}, errBroker
			}
			defer workerPlan.close()
		}
	} else if files.ControllerBinary != "" || files.ControllerApproval != "" || files.ControllerStateDirectory != "" || files.WorkerApproval != "" || files.WorkerStateDirectory != "" || approval.ControllerBinarySHA256 != "" || approval.ControllerApprovalSHA256 != "" || approval.ControllerHarnessSHA != "" {
		return BrokerResult{}, errBroker
	}
	attempt, err := openBrokerJournalForExecution(ctx, files.StateDirectory, approval)
	if err != nil {
		return BrokerResult{}, errBroker
	}
	defer attempt.close()
	if approval.Mode == "controller" || approval.Mode == "paired-terminal" {
		if attempt.check() != nil {
			return BrokerResult{}, errBroker
		}
		if assembly != nil && assembly.experimental {
			request := assembly.request
			provenance, err = brokerWorkflowReceiptForRequest(ctx, api, approval, controller, approval.ControllerApprovalSHA256, &request, attempt)
		} else {
			provenance, err = brokerWorkflowReceipt(ctx, api, approval, controller, approval.ControllerApprovalSHA256, attempt)
		}
		if err != nil || attempt.check() != nil {
			return BrokerResult{}, errBroker
		}
	}
	var receiptRaw []byte
	if assembly != nil {
		if provenance == nil || provenance.Source != assembly.source {
			return BrokerResult{}, errBroker
		}
		receiptRaw, err = json.Marshal(provenance)
		if err != nil {
			return BrokerResult{}, errBroker
		}
	}
	if attempt.check() != nil {
		return BrokerResult{}, errBroker
	}
	// Only the controller reusable-callee v3 assembly has independently
	// selected roots bound by preparation. Legacy controller/paired paths must
	// consume and validate management input before persistent broker admission.
	deferInput := approval.Mode == "controller" && assembly != nil && assembly.experimental && assembly.request.Version == 2 && assembly.request.Source == handoff.ReusableCalleeSource
	var credentialInput brokerInput
	if !deferInput {
		if assembly != nil && assembly.experimental {
			credentialInput, err = readBrokerExperimentalInput(ctx, input)
		} else {
			credentialInput, err = readBrokerInput(ctx, input)
		}
		if err != nil {
			return BrokerResult{}, errBroker
		}
		if attempt.check() != nil {
			return BrokerResult{}, errBroker
		}
	}
	var plan *brokerControllerPlan
	if approval.Mode == "controller" || approval.Mode == "paired-terminal" {
		plan, err = newBrokerControllerPlan(approval, controller, controllerData, controllerRoot, files.ControllerStateDirectory, binary.check, func(ctx context.Context, data []byte, snapshotPath string) error {
			if plan.check() != nil {
				return errBroker
			}
			if approval.Mode == "paired-terminal" {
				binding, err := plan.pairedBinding()
				if err != nil {
					return errBroker
				}
				return invokeBrokerPairedTerminal(ctx, binary, files.StateDirectory, snapshotPath, files.ControllerStateDirectory, files.WorkerApproval, files.WorkerStateDirectory, binding, data)
			}
			return invokeBrokerController(ctx, binary, files.StateDirectory, snapshotPath, files.ControllerStateDirectory, approval.Phase, data)
		})
		if err != nil {
			return BrokerResult{}, errBroker
		}
		plan.provenance = provenance
		if assembly != nil {
			selected := *assembly
			selected.launch = func(ctx context.Context, h *issuedControllerHandoff, snapshotPath string) error {
				if plan.check() != nil {
					return errBroker
				}
				if selected.fixtureTransform != nil {
					if selected.fixtureTransform(h) != nil {
						return errBroker
					}
				}
				if selected.experimental {
					h.mode = approval.Mode
					h.phase = approval.Phase
					h.oidcAdmission = brokerHandoffNeedsGitHubOIDCAdmission(approval, &selected)
					if h.mode == "paired-terminal" {
						h.phase = h.mode
						h.workerApproval = files.WorkerApproval
						h.workerState = files.WorkerStateDirectory
					}
				}
				return invokeBrokerControllerHandoff(ctx, binary, files.StateDirectory, snapshotPath, files.ControllerStateDirectory, h)
			}
			plan.handoff = &selected
			plan.receiptRaw = receiptRaw
			if approval.Mode == "controller" && selected.experimental && selected.request.Version == 2 && selected.request.Source == handoff.ReusableCalleeSource {
				binding, e := handoff.NewRootBinding(selected.workflow, selected.issuer)
				if e != nil {
					return BrokerResult{}, errBroker
				}
				plan.preparationRootBinding = &binding
			}
		}
		plan.localPrepare = func(ctx context.Context, snapshotPath string) (brokerPreparationReceipt, error) {
			if approval.Mode == "paired-terminal" {
				return invokeBrokerPairedPreparation(ctx, binary, files.StateDirectory, snapshotPath, files.ControllerStateDirectory)
			}
			if plan.preparationRootBinding != nil {
				return invokeBrokerPreparation(ctx, binary, files.StateDirectory, snapshotPath, files.ControllerStateDirectory, approval.Phase, plan.preparationRootBinding)
			}
			return invokeBrokerPreparation(ctx, binary, files.StateDirectory, snapshotPath, files.ControllerStateDirectory, approval.Phase)
		}
		if deferInput {
			plan.inputSource = func(ctx context.Context) (brokerInput, error) {
				return readBrokerExperimentalInput(ctx, input)
			}
		}
		plan.worker = workerPlan
		if approval.Mode == "paired-terminal" {
			workerPlan.prepare = func(ctx context.Context) (brokerPreparationReceipt, error) {
				return invokeBrokerPairedWorkerPreparation(ctx, binary, files.StateDirectory, files.WorkerApproval, files.WorkerStateDirectory)
			}
		}
	}
	return brokerExecuteWithProvenance(ctx, approval, credentialInput, files.StateDirectory, api, plan, provenance, attempt)
}

func brokerHandoffNeedsGitHubOIDCAdmission(approval BrokerApproval, assembly *brokerHandoffAssembly) bool {
	// The selected reusable-callee route carries a broker-signed receipt from
	// the exact App REST observer; its target runner cannot supply a bootstrap
	// OIDC token before the controller creates the Scale Set.
	return assembly != nil && assembly.experimental && approval.Mode == "controller" && approval.GroupPolicy.AllowsPublicRepositories() && assembly.request.Version == 2 && assembly.request.Source != handoff.ReusableCalleeSource && assembly.source == assembly.request.Source && assembly.request.WorkflowRunID > 0 && assembly.grant.WorkflowActorID > 0
}
func (a *brokerAPI) verifyWorkflow(ctx context.Context, approval BrokerApproval, controller controllerApproval, token string) error {
	return a.verifyWorkflowWithReceipt(ctx, approval, controller, token, nil)
}

// GitHub's workflow-run response exposes the selected branch or tag as
// head_branch. It does not expose enough information in that field to rebuild
// a refs/pull/<number>/{head,merge} identity, so pull refs remain unsupported
// and fail closed here.
func brokerWorkflowRunHeadBranchMatchesRef(headBranch, workflowRef string) bool {
	if headBranch == "" || !handoff.ValidWorkflowRef(workflowRef) {
		return false
	}
	const branchPrefix = "refs/heads/"
	if !strings.HasPrefix(workflowRef, branchPrefix) {
		return false
	}
	return headBranch == strings.TrimPrefix(workflowRef, branchPrefix)
}

func (a *brokerAPI) verifyWorkflowWithReceipt(ctx context.Context, approval BrokerApproval, controller controllerApproval, token string, provenance *BrokerProvenanceReceipt) error {
	var run workflowRunObservation
	ref := controller.WorkflowRef
	if !brokerWorkflowRunHeadBranchMatchesRef(strings.TrimPrefix(ref, "refs/heads/"), ref) || (provenance != nil && provenance.WorkflowRef != ref) {
		return errBroker
	}
	if controller.WorkflowActorID <= 0 || a.call(ctx, "GET", workflowRunPath(approval.Organization+"/"+approval.Repository, controller.WorkflowRunID), "Bearer "+token, nil, 200, &run) != nil || !run.matches(approval, controller.WorkflowRunID, controller.WorkflowSHA, controller.WorkflowPath, ref, controller.WorkflowActorID) {
		return errBroker
	}
	return nil
}

// verifyFinalReusableWorkflow is the final offline reusable-callee GET. The
// caller supplies an independently selected grant; neither the receipt nor the
// provider response can select or rewrite its expected callee identity.
func (a *brokerAPI) verifyFinalReusableWorkflow(ctx context.Context, approval BrokerApproval, controller controllerApproval, token string, grant reviewedWorkflowGrant) error {
	if a == nil || a.client == nil || a.now == nil || ctx == nil || ctx.Err() != nil || !grant.valid() || grant.Request.Version != 2 || grant.WorkflowActorID != controller.WorkflowActorID || !grant.ExpiresAt.After(a.now()) || grant.Request.Repository != approval.Organization+"/"+approval.Repository || grant.OrganizationID != approval.OrganizationID || grant.RepositoryID != approval.RepositoryID || grant.Request.WorkflowRunID != controller.WorkflowRunID || grant.Request.WorkflowSHA != controller.WorkflowSHA || grant.Request.WorkflowRef != controller.WorkflowRef || grant.Request.WorkflowPath != controller.WorkflowPath {
		return errBroker
	}
	observer := workflowRunObserver{client: a.client}
	if _, err := observer.observe(ctx, grant, token); err != nil {
		return errBroker
	}
	if ctx.Err() != nil || !grant.ExpiresAt.After(a.now()) {
		return errBroker
	}
	return nil
}
