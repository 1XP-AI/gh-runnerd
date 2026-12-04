//go:build g01_pair_fixture && !g01_live && !g01_worker

package livecanary

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"

	"github.com/1XP-AI/gh-runnerd/experiments/g01-scaleset/liveworker"
	"github.com/1XP-AI/gh-runnerd/experiments/g02-auth/handoff"
	"github.com/actions/scaleset"
)

type terminalFixture struct {
	controllerResponse func(string, any) any
	*pairedIntegrationFixture
	sessionDeletes, workerDeletes, setDeletes, setAbsences, workerAbsences, rosters atomic.Int32
	deletedSet, deletedWorker                                                       atomic.Bool
	setETag                                                                         string
	injectedRunnerBeforeSetDelete                                                   atomic.Bool
	beforeSetDelete                                                                 func()
}

type conditionalCleanupCloseErrorBody struct{ io.Reader }

func (conditionalCleanupCloseErrorBody) Close() error { return errors.New("fixture close failure") }

func runPairedTerminalForTest(ctx context.Context, files PairedTerminalFiles, credentials Credentials) error {
	return runPairedTerminalOwned(ctx, files, credentials, nil, nil)
}

func newTerminalFixture(t *testing.T, cleanup bool) *terminalFixture {
	phases := []string{"create", "start", "inspect"}
	if cleanup {
		phases = append(phases, "cleanup")
	}
	return newTerminalFixtureWithPhases(t, phases)
}
func newTerminalFixtureWithPhases(t *testing.T, phases []string) *terminalFixture {
	return newTerminalFixtureWithControllerPhases(t, phases, nil)
}
func newTerminalFixtureWithControllerPhases(t *testing.T, phases, controllerPhases []string) *terminalFixture {
	return newTerminalFixtureWithCreate(t, phases, controllerPhases, nil)
}
func newTerminalFixtureWithCreate(t *testing.T, phases, controllerPhases []string, create func(*FileJournal, Approval)) *terminalFixture {
	return newTerminalFixtureWithControllerGroupPolicy(t, phases, controllerPhases, create, nil)
}

func newTerminalFixtureWithControllerGroupPolicy(t *testing.T, phases, controllerPhases []string, create func(*FileJournal, Approval), groupPolicy *handoff.GroupPolicy) *terminalFixture {
	return newConfiguredTerminalFixture(t, pairedFixtureConfiguration{workerPhases: phases, controllerPhases: controllerPhases, controllerCreate: create, controllerGroupPolicy: groupPolicy})
}
func newConfiguredTerminalFixture(t *testing.T, config pairedFixtureConfiguration) *terminalFixture {
	t.Helper()
	f := &terminalFixture{setETag: `"fixture-v1"`}
	config.controllerResponse = func(stage string, value any) any {
		if f.controllerResponse != nil {
			value = f.controllerResponse(stage, value)
		}
		if stage == "set" && f.deletedSet.Load() {
			if _, ok := value.(baselineReply); ok {
				return value
			}
			f.setAbsences.Add(1)
			return baselineReply{status: 404}
		}
		return value
	}
	f.pairedIntegrationFixture = newPairedIntegrationFixtureConfigured(t, &config)
	f.githubBefore = func(w http.ResponseWriter, r *http.Request) bool {
		switch {
		case r.Method == "DELETE" && strings.HasSuffix(r.URL.Path, "/runnerscalesets/7/sessions/00000000-0000-4000-8000-000000000001"):
			f.sessionDeletes.Add(1)
			w.WriteHeader(204)
			return true
		case r.Method == "DELETE" && strings.HasSuffix(r.URL.Path, "/runnerscalesets/7"):
			f.setDeletes.Add(1)
			if f.beforeSetDelete != nil {
				f.beforeSetDelete()
				f.beforeSetDelete = nil
			}
			if r.Header.Get("If-Match") != f.setETag {
				w.WriteHeader(http.StatusPreconditionFailed)
				return true
			}
			f.deletedSet.Store(true)
			w.WriteHeader(204)
			return true
		case r.Method == "GET" && strings.HasSuffix(r.URL.Path, "/actions/runners"):
			if roster := f.rosters.Add(1); f.injectedRunnerBeforeSetDelete.Load() && roster == 4 {
				_ = json.NewEncoder(w).Encode(map[string]any{"total_count": 1, "runners": []any{map[string]any{"id": 9002}}})
				return true
			}
		case r.Method == "GET" && f.c.polls.Load() >= 2 && strings.HasSuffix(r.URL.Path, "/agents/81"):
			f.sdkReads.Add(1)
			w.WriteHeader(404)
			_, _ = w.Write([]byte(`{"typeName":"AgentNotFoundException","message":"synthetic missing runner"}`))
			return true
		case r.Method == "GET" && f.c.polls.Load() >= 2 && strings.HasSuffix(r.URL.Path, "/actions/runners/9001"):
			f.restReads.Add(1)
			w.WriteHeader(404)
			return true
		}
		return false
	}
	f.dockerBefore = func(w http.ResponseWriter, r *http.Request) bool {
		if r.Method == "DELETE" && r.URL.Path == "/v1.45/containers/"+strings.Repeat("c", 64) {
			if r.URL.Query().Get("force") != "false" || r.URL.Query().Get("v") != "false" {
				t.Error("force or volume removal requested")
				w.WriteHeader(403)
				return true
			}
			f.workerDeletes.Add(1)
			f.deletedWorker.Store(true)
			w.WriteHeader(204)
			return true
		}
		if r.Method == "GET" && strings.HasSuffix(r.URL.Path, "/json") {
			if f.deletedWorker.Load() {
				f.workerAbsences.Add(1)
				w.WriteHeader(404)
				_, _ = w.Write([]byte(`{"message":"synthetic no such container"}`))
				return true
			}
			if f.c.polls.Load() >= 2 {
				f.container["State"] = map[string]any{"Status": "exited", "Running": false, "Paused": false, "Restarting": false, "Dead": false, "ExitCode": 0}
			}
		}
		return false
	}
	return f
}
func (f *terminalFixture) run() (pairedBaselineTerminalResult, error) {
	return runPairedTerminalWithCadence(context.Background(), &Driver{Approval: f.c.a, Journal: f.c.j, API: f.c.api}, f.w, fastPairCadence())
}

type exportedPairedFixture struct {
	files       PairedTerminalFiles
	credentials Credentials
}

func pairedFixtureIdentity(t *testing.T, path string) (uint64, uint64) {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		t.Fatal("fixture identity unavailable")
	}
	return uint64(stat.Dev), stat.Ino
}

func pairedFixtureDigest(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(data)
	return hex.EncodeToString(digest[:])
}

func newExportedPairedFixture(t *testing.T, f *terminalFixture) exportedPairedFixture {
	t.Helper()
	controllerState := f.c.j.directory
	controllerAdmission := f.c.j.claim.directory
	workerState := f.wf.StateDirectory()
	workerAdmission := f.wf.AdmissionDirectory()
	if f.c.j.Close() != nil || f.wf.Journal.Close() != nil {
		t.Fatal("close initial fixture journals")
	}
	root := filepath.Dir(controllerState)
	controllerPath := filepath.Join(root, "controller-approval.json")
	workerPath := filepath.Join(root, "worker-approval.json")
	controllerData, err := json.Marshal(f.c.a)
	if err != nil || os.WriteFile(controllerPath, controllerData, 0600) != nil {
		t.Fatal("controller approval fixture")
	}
	workerData, err := json.Marshal(f.w.Approval)
	if err != nil || os.WriteFile(workerPath, workerData, 0600) != nil {
		t.Fatal("worker approval fixture")
	}
	controllerDevice, controllerInode := pairedFixtureIdentity(t, controllerPath)
	controllerStateDevice, controllerStateInode := pairedFixtureIdentity(t, controllerState)
	workerDevice, workerInode := pairedFixtureIdentity(t, workerPath)
	workerStateDevice, workerStateInode := pairedFixtureIdentity(t, workerState)
	binding := &PairedTerminalBinding{ControllerApprovalSHA256: pairedFixtureDigest(t, controllerPath), ControllerApprovalDevice: controllerDevice, ControllerApprovalInode: controllerInode, ControllerStateDevice: controllerStateDevice, ControllerStateInode: controllerStateInode, WorkerApprovalSHA256: pairedFixtureDigest(t, workerPath), WorkerApprovalDevice: workerDevice, WorkerApprovalInode: workerInode, WorkerStateDevice: workerStateDevice, WorkerStateInode: workerStateInode}
	files := PairedTerminalFiles{ControllerApprovalPath: controllerPath, ControllerStateDirectory: controllerState, WorkerApprovalPath: workerPath, WorkerStateDirectory: workerState}
	oldAdapters, oldCadence := pairedTerminalFixtureAdapters, pairedTerminalFixtureCadence
	pairedTerminalFixtureCadence = fastPairCadence
	pairedTerminalFixtureAdapters = &pairedTerminalAdapters{
		openController: func(path string, a Approval) (*FileJournal, error) {
			j, err := openJournalAtAdmission(path, a, controllerAdmission, func(file *os.File) error { return file.Sync() })
			if err == nil {
				f.c.j = j
			}
			return j, err
		},
		openWorker: func(path string, a liveworker.Approval) (*liveworker.FileJournal, error) {
			j, err := liveworker.OpenJournalForPairedFixture(path, a, workerAdmission)
			if err == nil {
				f.wf.Journal = j
			}
			return j, err
		},
		newAPI: func(a Approval, c Credentials) (*SDKAPI, error) {
			f.c.api.approval = a
			f.c.api.credentials = c
			return f.c.api, nil
		},
		newDocker: liveworker.NewDocker,
	}
	t.Cleanup(func() {
		pairedTerminalFixtureAdapters, pairedTerminalFixtureCadence = oldAdapters, oldCadence
	})
	return exportedPairedFixture{files: files, credentials: Credentials{InstallationToken: f.c.api.credentials.InstallationToken, VerificationToken: f.c.api.credentials.VerificationToken, AppID: f.c.a.AppID, InstallationID: f.c.a.InstallationID, Organization: f.c.a.Organization, ExpiresAt: f.c.api.credentials.ExpiresAt, SelfHostedRunners: "write", Metadata: "read", PairedBinding: binding}}
}

func TestPairedTerminalFixtureUsesConditionalSetDelete(t *testing.T) {
	f := newTerminalFixture(t, true)
	fixture := newExportedPairedFixture(t, f)
	if err := runPairedTerminalForTest(context.Background(), fixture.files, fixture.credentials); err != nil {
		t.Fatalf("paired fixture conditional terminal cleanup: %v", err)
	}
	if f.c.acks.Load() != 2 || f.c.acquires.Load() != 1 || f.jit.Load() != 1 || f.creates.Load() != 1 || f.starts.Load() != 1 || f.sessionDeletes.Load() != 1 || f.workerDeletes.Load() != 1 || f.setDeletes.Load() != 1 || f.workerAbsences.Load() != 1 || f.setAbsences.Load() != 1 || f.rosters.Load() != 5 || f.cleanup.Load() != 0 || f.c.forbidden.Load() != 0 || !f.deletedSet.Load() {
		t.Fatalf("terminal conditional cleanup counts: ack=%d acquire=%d JIT=%d create=%d start=%d session=%d worker=%d set=%d worker404=%d set404=%d roster=%d deleted=%t forbidden=%d", f.c.acks.Load(), f.c.acquires.Load(), f.jit.Load(), f.creates.Load(), f.starts.Load(), f.sessionDeletes.Load(), f.workerDeletes.Load(), f.setDeletes.Load(), f.workerAbsences.Load(), f.setAbsences.Load(), f.rosters.Load(), f.deletedSet.Load(), f.c.forbidden.Load())
	}
	raw, _ := json.Marshal(f.c.j.Events())
	workerRaw, _ := json.Marshal(f.wf.Journal.Events())
	for _, secret := range []string{fixture.credentials.InstallationToken, fixture.credentials.VerificationToken, pairFixtureJIT} {
		if strings.Contains(string(raw), secret) || strings.Contains(string(workerRaw), secret) {
			t.Fatal("exported fixture journal leaked credential or JIT")
		}
	}
}

func TestPairedConditionalDeleteRejectsNonLoopbackBeforeInventory(t *testing.T) {
	a := approval()
	var requests atomic.Int32
	client := &http.Client{Transport: baselineRoundTrip(func(req *http.Request) (*http.Response, error) {
		requests.Add(1)
		return &http.Response{StatusCode: http.StatusForbidden, Header: make(http.Header), Body: http.NoBody, Request: req}, nil
	})}
	api := &SDKAPI{rest: client, baseURL: "https://api.github.com", approval: a, credentials: credentials(a)}
	expected := ScaleSetDeletionExpectation{ScaleSetID: 7, InventoryDigest: strings.Repeat("a", 64)}
	if _, err := api.PrepareScaleSetDeletion(context.Background(), expected); !errors.Is(err, ErrQuarantine) {
		t.Fatalf("non-loopback conditional delete adapter: %v, want quarantine", err)
	}
	if requests.Load() != 0 {
		t.Fatalf("non-loopback adapter attempted %d REST requests before refusal", requests.Load())
	}
}

func TestPairedConditionalDeleteRejectsDuplicateScaleSetIdentity(t *testing.T) {
	a := approval()
	set := scaleset.RunnerScaleSet{
		ID:            7,
		Name:          a.setName(),
		RunnerGroupID: a.RunnerGroupID,
		Labels:        []scaleset.Label{{Name: a.setName(), Type: "System"}},
		RunnerSetting: scaleset.RunnerSetting{DisableUpdate: true},
		Statistics:    &scaleset.RunnerScaleSetStatistic{},
	}
	valid, err := json.Marshal(set)
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name string
		key  string
	}{
		{name: "exact duplicate", key: "id"},
		{name: "case folded duplicate", key: "ID"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			prefix := []byte(`{"` + tc.key + `":8,`)
			wire := bytes.Replace(valid, []byte("{"), prefix, 1)
			if bytes.Equal(wire, valid) {
				t.Fatal("fixture did not inject the duplicate identity")
			}
			server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch {
				case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/actions/runners"):
					_, _ = io.WriteString(w, `{"total_count":0,"runners":[]}`)
				case r.Method == http.MethodGet && r.URL.Path == "/tenant/_apis/runtime/runnerscalesets/7":
					w.Header().Set("ETag", `"fixture-v1"`)
					_, _ = w.Write(wire)
				default:
					http.NotFound(w, r)
				}
			}))
			defer server.Close()

			api := &SDKAPI{rest: server.Client(), baseURL: server.URL, approval: a, credentials: credentials(a)}
			inventory, err := api.Inventory(context.Background())
			if err != nil {
				t.Fatalf("fixture inventory: %v", err)
			}
			expected := ScaleSetDeletionExpectation{
				ScaleSetID: 7, ScaleSetName: a.setName(), RunnerGroupID: a.RunnerGroupID,
				OwnerNonce: a.OwnerNonce, OwnershipLabel: a.setName(),
				Statistics: scaleset.RunnerScaleSetStatistic{}, InventoryDigest: inventory,
			}
			if fence, err := api.PrepareScaleSetDeletion(context.Background(), expected); !errors.Is(err, ErrQuarantine) || fence != (ScaleSetDeletionFence{}) {
				t.Fatalf("ambiguous Scale Set identity = fence %+v, err %v; want quarantine without a fence", fence, err)
			}
		})
	}
}

func TestPairedConditionalDeleteQuarantinesScaleSetBodyCloseFailure(t *testing.T) {
	a := approval()
	set := scaleset.RunnerScaleSet{
		ID:            7,
		Name:          a.setName(),
		RunnerGroupID: a.RunnerGroupID,
		Labels:        []scaleset.Label{{Name: a.setName(), Type: "System"}},
		RunnerSetting: scaleset.RunnerSetting{DisableUpdate: true},
		Statistics:    &scaleset.RunnerScaleSetStatistic{},
	}
	valid, err := json.Marshal(set)
	if err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Transport: baselineRoundTrip(func(r *http.Request) (*http.Response, error) {
		header := make(http.Header)
		header.Set("Content-Type", "application/json")
		var body io.ReadCloser
		switch {
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/actions/runners"):
			body = io.NopCloser(strings.NewReader(`{"total_count":0,"runners":[]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/tenant/_apis/runtime/runnerscalesets/7":
			header.Set("ETag", `"fixture-v1"`)
			body = conditionalCleanupCloseErrorBody{Reader: strings.NewReader(string(valid))}
		default:
			return nil, errors.New("unexpected fixture request")
		}
		return &http.Response{StatusCode: http.StatusOK, Header: header, Body: body, Request: r}, nil
	})}
	api := &SDKAPI{rest: client, baseURL: "https://127.0.0.1:443", approval: a, credentials: credentials(a)}
	inventory, err := api.Inventory(context.Background())
	if err != nil {
		t.Fatalf("fixture inventory: %v", err)
	}
	expected := ScaleSetDeletionExpectation{
		ScaleSetID: 7, ScaleSetName: a.setName(), RunnerGroupID: a.RunnerGroupID,
		OwnerNonce: a.OwnerNonce, OwnershipLabel: a.setName(),
		Statistics: scaleset.RunnerScaleSetStatistic{}, InventoryDigest: inventory,
	}
	if fence, err := api.PrepareScaleSetDeletion(context.Background(), expected); !errors.Is(err, ErrQuarantine) || fence != (ScaleSetDeletionFence{}) {
		t.Fatalf("Scale Set response close failure = fence %+v, err %v; want quarantine without a fence", fence, err)
	}
}

func TestPairedConditionalDeleteQuarantinesDeleteResponseCloseFailure(t *testing.T) {
	a := approval()
	var deleteRequests atomic.Int32
	client := &http.Client{Transport: baselineRoundTrip(func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodDelete || r.URL.Path != "/tenant/_apis/runtime/runnerscalesets/7" || r.Header.Get("If-Match") != `"fixture-v1"` {
			return nil, errors.New("unexpected fixture delete request")
		}
		deleteRequests.Add(1)
		return &http.Response{
			StatusCode: http.StatusNoContent,
			Header:     make(http.Header),
			Body:       conditionalCleanupCloseErrorBody{Reader: strings.NewReader("")},
			Request:    r,
		}, nil
	})}
	api := &SDKAPI{rest: client, baseURL: "https://127.0.0.1:443", approval: a, credentials: credentials(a)}
	fence := ScaleSetDeletionFence{
		ScaleSetID: 7, ScaleSetName: a.setName(), RunnerGroupID: a.RunnerGroupID,
		OwnerNonce: a.OwnerNonce, OwnershipLabel: a.setName(),
		Statistics: scaleset.RunnerScaleSetStatistic{}, InventoryDigest: strings.Repeat("a", 64),
		ETag: `"fixture-v1"`,
	}
	if err := api.DeleteScaleSetIfOwned(context.Background(), fence); !errors.Is(err, ErrQuarantine) {
		t.Fatalf("conditional DELETE response close failure = %v, want quarantine", err)
	}
	if deleteRequests.Load() != 1 {
		t.Fatalf("conditional DELETE requests = %d, want one request before quarantining close failure", deleteRequests.Load())
	}
}

func TestPairedTerminalFixtureRefusesRunnerAddedBeforeSetDelete(t *testing.T) {
	f := newTerminalFixture(t, true)
	fixture := newExportedPairedFixture(t, f)
	f.injectedRunnerBeforeSetDelete.Store(true)
	if err := runPairedTerminalForTest(context.Background(), fixture.files, fixture.credentials); !errors.Is(err, ErrQuarantine) {
		t.Fatalf("runner added before conditional set delete: %v, want quarantine", err)
	}
	if f.rosters.Load() != 4 || f.setDeletes.Load() != 0 || f.deletedSet.Load() {
		t.Fatalf("runner-added inventory crossed cleanup fence: roster=%d deletes=%d deleted=%t", f.rosters.Load(), f.setDeletes.Load(), f.deletedSet.Load())
	}
}

func TestPairedTerminalFixtureRejectsReplacementBeforeConditionalSetDelete(t *testing.T) {
	f := newTerminalFixture(t, true)
	fixture := newExportedPairedFixture(t, f)
	f.beforeSetDelete = func() { f.setETag = `"fixture-v2"` }
	if err := runPairedTerminalForTest(context.Background(), fixture.files, fixture.credentials); !errors.Is(err, ErrQuarantine) {
		t.Fatalf("stale Scale Set ETag result = %v, want quarantine", err)
	}
	if f.setDeletes.Load() != 1 || f.deletedSet.Load() || f.setAbsences.Load() != 0 || f.rosters.Load() != 4 {
		t.Fatalf("replacement crossed conditional delete: attempts=%d deleted=%t absences=%d rosters=%d", f.setDeletes.Load(), f.deletedSet.Load(), f.setAbsences.Load(), f.rosters.Load())
	}
	var outcome string
	for _, event := range f.c.j.Events() {
		if event.Baseline != nil && event.Baseline.Stage == "terminal-set-delete" {
			outcome = event.Baseline.Outcome
		}
	}
	if outcome != "unknown" {
		t.Fatalf("stale conditional-delete journal outcome = %q, want unknown", outcome)
	}
}

func TestRunPairedTerminalRejectsLocalPairedBindingBeforeEffects(t *testing.T) {
	f := newTerminalFixture(t, true)
	fixture := newExportedPairedFixture(t, f)
	if err := RunPairedTerminal(context.Background(), fixture.files, fixture.credentials); err == nil {
		t.Fatal("local approval, paired binding and credentials authorized exported terminal execution")
	}
	if f.c.requests.Load() != 0 || f.c.acquires.Load() != 0 || f.jit.Load() != 0 || f.creates.Load() != 0 || f.starts.Load() != 0 || f.sessionDeletes.Load() != 0 || f.workerDeletes.Load() != 0 || f.setDeletes.Load() != 0 {
		t.Fatalf("unproven exported terminal crossed effects: requests=%d acquire=%d JIT=%d create=%d start=%d session=%d worker=%d set=%d", f.c.requests.Load(), f.c.acquires.Load(), f.jit.Load(), f.creates.Load(), f.starts.Load(), f.sessionDeletes.Load(), f.workerDeletes.Load(), f.setDeletes.Load())
	}
}

func TestPairedTerminalExportedAdapterCancellationAndReopenNoReplay(t *testing.T) {
	f := newTerminalFixture(t, true)
	fixture := newExportedPairedFixture(t, f)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	f.c.afterResponse = func(r *http.Request, response *http.Response) {
		if r.Method == http.MethodDelete && strings.Contains(r.URL.Path, "/sessions/") && response.StatusCode == http.StatusNoContent {
			cancel()
		}
	}
	if err := runPairedTerminalForTest(ctx, fixture.files, fixture.credentials); err == nil || f.sessionDeletes.Load() != 1 || f.workerDeletes.Load() != 0 || f.setDeletes.Load() != 0 {
		t.Fatalf("canceled exported terminal crossed cleanup boundary: err=%v session=%d worker=%d set=%d", err, f.sessionDeletes.Load(), f.workerDeletes.Load(), f.setDeletes.Load())
	}
	before := [3]int32{f.sessionDeletes.Load(), f.workerDeletes.Load(), f.setDeletes.Load()}
	reopened := newExportedPairedFixture(t, f)
	if err := runPairedTerminalForTest(context.Background(), reopened.files, reopened.credentials); err == nil {
		t.Fatal("reopened canceled exported terminal was replayed")
	}
	after := [3]int32{f.sessionDeletes.Load(), f.workerDeletes.Load(), f.setDeletes.Load()}
	if before != after {
		t.Fatalf("reopened canceled terminal issued another effect: before=%v after=%v", before, after)
	}
}

func TestPairedTerminalExportedAdapterLostResponseStopsWithoutReplay(t *testing.T) {
	f := newTerminalFixture(t, true)
	original := f.githubBefore
	f.githubBefore = func(w http.ResponseWriter, r *http.Request) bool {
		if r.Method == http.MethodDelete && strings.Contains(r.URL.Path, "/sessions/") {
			terminalLose(w)
			return true
		}
		return original(w, r)
	}
	fixture := newExportedPairedFixture(t, f)
	if err := runPairedTerminalForTest(context.Background(), fixture.files, fixture.credentials); err == nil || f.sessionDeletes.Load() != 0 || f.workerDeletes.Load() != 0 || f.setDeletes.Load() != 0 {
		t.Fatalf("lost exported session response crossed effect boundary: err=%v session=%d worker=%d set=%d", err, f.sessionDeletes.Load(), f.workerDeletes.Load(), f.setDeletes.Load())
	}
	before := [3]int32{f.sessionDeletes.Load(), f.workerDeletes.Load(), f.setDeletes.Load()}
	reopened := newExportedPairedFixture(t, f)
	if err := runPairedTerminalForTest(context.Background(), reopened.files, reopened.credentials); err == nil {
		t.Fatal("reopened lost-response terminal was replayed")
	}
	after := [3]int32{f.sessionDeletes.Load(), f.workerDeletes.Load(), f.setDeletes.Load()}
	if before != after {
		t.Fatalf("reopened lost-response terminal issued another effect: before=%v after=%v", before, after)
	}
}

func TestPairedTerminalBindingRechecksAfterJournalOpenBeforeEffects(t *testing.T) {
	f := newTerminalFixture(t, true)
	fixture := newExportedPairedFixture(t, f)
	adapters := *pairedTerminalFixtureAdapters
	originalOpen := adapters.openController
	adapters.openController = func(path string, a Approval) (*FileJournal, error) {
		j, err := originalOpen(path, a)
		if err == nil {
			data, readErr := os.ReadFile(fixture.files.WorkerApprovalPath)
			if readErr != nil || os.WriteFile(fixture.files.WorkerApprovalPath, append(data, '\n'), 0600) != nil {
				t.Fatal("worker approval replacement")
			}
		}
		return j, err
	}
	pairedTerminalFixtureAdapters = &adapters
	if err := runPairedTerminalForTest(context.Background(), fixture.files, fixture.credentials); err == nil || f.c.requests.Load() != 0 || f.c.acquires.Load() != 0 || f.jit.Load() != 0 || f.creates.Load() != 0 || f.starts.Load() != 0 || f.sessionDeletes.Load() != 0 || f.workerDeletes.Load() != 0 || f.setDeletes.Load() != 0 {
		t.Fatalf("approval replacement after initial binding crossed pre-effect fence: err=%v requests=%d acquire=%d JIT=%d create=%d start=%d session=%d worker=%d set=%d", err, f.c.requests.Load(), f.c.acquires.Load(), f.jit.Load(), f.creates.Load(), f.starts.Load(), f.sessionDeletes.Load(), f.workerDeletes.Load(), f.setDeletes.Load())
	}
}

func TestPairedTerminalBindingRejectsChangedBytesAndStateBeforeEffects(t *testing.T) {
	for _, kind := range []string{"controller-bytes", "controller-inode", "controller-hash", "controller-state", "controller-state-symlink", "worker-bytes", "worker-inode", "worker-hash", "worker-state", "worker-state-symlink"} {
		t.Run(kind, func(t *testing.T) {
			f := newTerminalFixture(t, true)
			fixture := newExportedPairedFixture(t, f)
			mutateFile := func(path string, data []byte) {
				if err := os.WriteFile(path, data, 0600); err != nil {
					t.Fatal(err)
				}
			}
			switch kind {
			case "controller-bytes":
				data, _ := os.ReadFile(fixture.files.ControllerApprovalPath)
				mutateFile(fixture.files.ControllerApprovalPath, append(data, '\n'))
			case "controller-inode":
				data, _ := os.ReadFile(fixture.files.ControllerApprovalPath)
				if err := os.Rename(fixture.files.ControllerApprovalPath, fixture.files.ControllerApprovalPath+".retained"); err != nil {
					t.Fatal(err)
				}
				mutateFile(fixture.files.ControllerApprovalPath, data)
			case "controller-hash":
				binding := *fixture.credentials.PairedBinding
				binding.ControllerApprovalSHA256 = strings.Repeat("0", 64)
				fixture.credentials.PairedBinding = &binding
			case "controller-state":
				if err := os.Rename(fixture.files.ControllerStateDirectory, fixture.files.ControllerStateDirectory+".retained"); err != nil || os.Mkdir(fixture.files.ControllerStateDirectory, 0700) != nil {
					t.Fatal("controller state replacement")
				}
			case "controller-state-symlink":
				if err := os.Rename(fixture.files.ControllerStateDirectory, fixture.files.ControllerStateDirectory+".retained"); err != nil || os.Symlink(fixture.files.ControllerStateDirectory+".retained", fixture.files.ControllerStateDirectory) != nil {
					t.Fatal("controller state symlink")
				}
			case "worker-bytes":
				data, _ := os.ReadFile(fixture.files.WorkerApprovalPath)
				mutateFile(fixture.files.WorkerApprovalPath, append(data, '\n'))
			case "worker-inode":
				data, _ := os.ReadFile(fixture.files.WorkerApprovalPath)
				if err := os.Rename(fixture.files.WorkerApprovalPath, fixture.files.WorkerApprovalPath+".retained"); err != nil {
					t.Fatal(err)
				}
				mutateFile(fixture.files.WorkerApprovalPath, data)
			case "worker-hash":
				binding := *fixture.credentials.PairedBinding
				binding.WorkerApprovalSHA256 = strings.Repeat("0", 64)
				fixture.credentials.PairedBinding = &binding
			case "worker-state":
				if err := os.Rename(fixture.files.WorkerStateDirectory, fixture.files.WorkerStateDirectory+".retained"); err != nil || os.Mkdir(fixture.files.WorkerStateDirectory, 0700) != nil {
					t.Fatal("worker state replacement")
				}
			case "worker-state-symlink":
				if err := os.Rename(fixture.files.WorkerStateDirectory, fixture.files.WorkerStateDirectory+".retained"); err != nil || os.Symlink(fixture.files.WorkerStateDirectory+".retained", fixture.files.WorkerStateDirectory) != nil {
					t.Fatal("worker state symlink")
				}
			}
			if err := runPairedTerminalForTest(context.Background(), fixture.files, fixture.credentials); err == nil || f.c.requests.Load() != 0 || f.c.acquires.Load() != 0 || f.jit.Load() != 0 || f.creates.Load() != 0 || f.starts.Load() != 0 || f.sessionDeletes.Load() != 0 || f.workerDeletes.Load() != 0 || f.setDeletes.Load() != 0 {
				t.Fatalf("changed paired identity crossed pre-effect gate: err=%v requests=%d acquire=%d jit=%d create=%d start=%d session=%d worker=%d set=%d", err, f.c.requests.Load(), f.c.acquires.Load(), f.jit.Load(), f.creates.Load(), f.starts.Load(), f.sessionDeletes.Load(), f.workerDeletes.Load(), f.setDeletes.Load())
			}
		})
	}
}

func TestPairedTerminalActualJournalsFinalize(t *testing.T) {
	f := newTerminalFixture(t, true)
	if len(f.c.j.Events()) != 6 || f.wf.Journal == nil {
		t.Fatal("actual journal fixture not prepared")
	}
	out, err := f.run()
	if err != nil || out.Terminal != terminalComplete || out.Collection.Outcome != collectionCollected || out.Collection.Rounds != 8 || out.Collection.Result.Sequence == 0 {
		t.Fatalf("terminal feature unavailable: outcome=%s measurement=%s rounds=%d error=%v", out.Terminal, out.Collection.Outcome, out.Collection.Rounds, err)
	}
	if f.c.acquires.Load() != 1 || f.jit.Load() != 1 || f.creates.Load() != 1 || f.starts.Load() != 1 || f.sessionDeletes.Load() != 1 || f.workerDeletes.Load() != 1 || f.setDeletes.Load() != 1 || f.workerAbsences.Load() != 1 || f.setAbsences.Load() != 1 || f.rosters.Load() != 5 || f.cleanup.Load() != 0 || f.c.forbidden.Load() != 0 {
		t.Fatalf("terminal sequence: acquire=%d JIT=%d create=%d start=%d session=%d worker=%d set=%d worker404=%d set404=%d roster=%d forbidden=%d", f.c.acquires.Load(), f.jit.Load(), f.creates.Load(), f.starts.Load(), f.sessionDeletes.Load(), f.workerDeletes.Load(), f.setDeletes.Load(), f.workerAbsences.Load(), f.setAbsences.Load(), f.rosters.Load(), f.c.forbidden.Load())
	}
}
func TestPairedTerminalMissingCleanupRefusesBeforePrefix(t *testing.T) {
	f := newTerminalFixture(t, false)
	_, err := f.run()
	if err == nil || f.c.requests.Load() != 0 || f.dockerReads.Load() != 0 || len(f.c.j.Events()) != 6 {
		t.Fatal("missing cleanup authority reached the prefix")
	}
}
