package enrollment

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/1XP-AI/gh-runnerd/experiments/g02-auth/handoff"
)

func runBrokerHandoffTestChild() int {
	mode := ""
	for i := 1; i+1 < len(os.Args); i++ {
		if os.Args[i] == "--approval" {
			mode = strings.TrimPrefix(filepath.Base(os.Args[i+1]), "handoff-")
			break
		}
	}
	if mode == "oidc-env" {
		if os.Getenv("ACTIONS_ID_TOKEN_REQUEST_URL") != "https://pipelines.actions.githubusercontent.com/job/token" || os.Getenv("ACTIONS_ID_TOKEN_REQUEST_TOKEN") != "synthetic-oidc-request-capability" || os.Getenv("GH_APP_PRIVATE_KEY") != "" {
			return 10
		}
	}
	if mode == "no-oidc-env" {
		if _, ok := os.LookupEnv("ACTIONS_ID_TOKEN_REQUEST_URL"); ok {
			return 11
		}
		if _, ok := os.LookupEnv("ACTIONS_ID_TOKEN_REQUEST_TOKEN"); ok {
			return 12
		}
		if _, ok := os.LookupEnv("GH_APP_PRIVATE_KEY"); ok {
			return 13
		}
	}
	switch mode {
	case "early-exit":
		return 9
	case "blocked-control":
		time.Sleep(time.Minute)
		return 9
	case "overflow":
		_, _ = os.Stdout.Write(bytes.Repeat([]byte("x"), 8193))
		time.Sleep(time.Minute)
		return 9
	}
	control := os.NewFile(3, "control")
	defer control.Close()
	receipt, binding, e := handoff.ReadControl(control)
	if e != nil || len(receipt) == 0 || len(binding) == 0 {
		return 5
	}
	if mode == "blocked-input" {
		time.Sleep(time.Minute)
		return 9
	}
	payload, e := io.ReadAll(io.LimitReader(os.Stdin, handoff.MaxCredentialBytes+1))
	if e != nil || (len(payload) != handoff.MaxCredentialBytes && !bytes.Contains(payload, []byte("synthetic-private-installation-token"))) {
		return 6
	}
	if mode == "child-fail" {
		return 9
	}
	return 0
}

func TestBrokerHandoffForwardsOnlyOIDCCapabilityWhenRequested(t *testing.T) {
	endpoint := "https://pipelines.actions.githubusercontent.com/job/token"
	requestCapability := "synthetic-oidc-request-capability"
	t.Setenv("ACTIONS_ID_TOKEN_REQUEST_URL", endpoint)
	t.Setenv("ACTIONS_ID_TOKEN_REQUEST_TOKEN", requestCapability)
	t.Setenv("GH_APP_PRIVATE_KEY", "synthetic-management-key")

	binary := testBrokerBinary(t)
	parent, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal("resolve temporary broker parent:", err)
	}
	for _, tc := range []struct {
		name        string
		forwardOIDC bool
		childMode   string
	}{
		{name: "explicit public OIDC admission", forwardOIDC: true, childMode: "oidc-env"},
		{name: "default child remains scrubbed", forwardOIDC: false, childMode: "no-oidc-env"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := &issuedControllerHandoff{
				receipt: []byte("receipt"), envelope: []byte("binding"),
				payload:  []byte("synthetic-private-installation-token"),
				deadline: time.Now().Add(3 * time.Second), mode: "controller", phase: "create", oidcAdmission: tc.forwardOIDC,
			}
			if err := invokeBrokerControllerHandoff(context.Background(), binary, parent, filepath.Join(parent, "handoff-"+tc.childMode), parent, h); err != nil {
				t.Fatalf("invoke bounded broker handoff: %v", err)
			}
		})
	}
}

func TestBrokerHandoffRequiresBoundedOIDCCapabilityWhenAdmissionRequested(t *testing.T) {
	binary := testBrokerBinary(t)
	parent, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal("resolve temporary broker parent:", err)
	}
	for _, tc := range []struct {
		name       string
		endpoint   string
		capability string
	}{
		{name: "missing endpoint", capability: "synthetic-oidc-request-capability"},
		{name: "missing capability", endpoint: "https://pipelines.actions.githubusercontent.com/job/token"},
		{name: "oversized endpoint", endpoint: strings.Repeat("a", maxBrokerOIDCRequestURLBytes+1), capability: "synthetic-oidc-request-capability"},
		{name: "oversized capability", endpoint: "https://pipelines.actions.githubusercontent.com/job/token", capability: strings.Repeat("x", maxBrokerOIDCCapabilityBytes+1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv(brokerOIDCRequestURLVariable, tc.endpoint)
			t.Setenv(brokerOIDCRequestTokenVariable, tc.capability)
			h := &issuedControllerHandoff{
				receipt: []byte("receipt"), envelope: []byte("binding"), payload: []byte("synthetic-private-installation-token"),
				deadline: time.Now().Add(3 * time.Second), mode: "controller", phase: "create", oidcAdmission: true,
			}
			if err := invokeBrokerControllerHandoff(context.Background(), binary, parent, filepath.Join(parent, "handoff-invalid-oidc"), parent, h); err == nil {
				t.Fatal("started child without a bounded OIDC request capability")
			}
		})
	}
}

func TestBrokerHandoffUsesSignedRESTAdmissionForPublicReusableRun(t *testing.T) {
	t.Setenv("ACTIONS_ID_TOKEN_REQUEST_URL", "https://pipelines.actions.githubusercontent.com/job/token")
	t.Setenv("ACTIONS_ID_TOKEN_REQUEST_TOKEN", "synthetic-oidc-request-capability")
	t.Setenv("GH_APP_PRIVATE_KEY", "synthetic-management-key")
	approval := BrokerApproval{
		Mode:        "controller",
		GroupPolicy: handoff.GroupPolicy{Version: 3, RepositoryVisibility: "public"},
	}
	assembly := &brokerHandoffAssembly{
		experimental: true,
		request:      BrokerProvenanceRequest{Version: 2, Source: handoff.ReusableCalleeSource, WorkflowRunID: 70001},
		grant:        reviewedWorkflowGrant{WorkflowActorID: 927149},
		source:       handoff.ReusableCalleeSource,
	}
	if brokerHandoffNeedsGitHubOIDCAdmission(approval, assembly) {
		t.Fatal("forwarded job OIDC instead of relying on the exact broker-signed App REST receipt")
	}
	binary := testBrokerBinary(t)
	parent, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal("resolve temporary broker parent:", err)
	}
	childHandoff := &issuedControllerHandoff{
		receipt: []byte("receipt"), envelope: []byte("binding"),
		payload:  []byte("synthetic-private-installation-token"),
		deadline: time.Now().Add(3 * time.Second), mode: "controller", phase: "create",
		oidcAdmission: brokerHandoffNeedsGitHubOIDCAdmission(approval, assembly),
	}
	if err := invokeBrokerControllerHandoff(context.Background(), binary, parent, filepath.Join(parent, "handoff-no-oidc-env"), parent, childHandoff); err != nil {
		t.Fatalf("public reusable-callee route inherited job OIDC or broker secrets: %v", err)
	}

	for name, mutate := range map[string]func(*BrokerApproval, *brokerHandoffAssembly){
		"private group": func(a *BrokerApproval, _ *brokerHandoffAssembly) { a.GroupPolicy.RepositoryVisibility = "private" },
		"legacy group":  func(a *BrokerApproval, _ *brokerHandoffAssembly) { a.GroupPolicy.Version = 2 },
		"paired mode":   func(a *BrokerApproval, _ *brokerHandoffAssembly) { a.Mode = "paired-terminal" },
		"non-reusable source": func(_ *BrokerApproval, h *brokerHandoffAssembly) {
			h.request.Source = "github-rest-workflow-v1"
		},
		"missing workflow run":   func(_ *BrokerApproval, h *brokerHandoffAssembly) { h.request.WorkflowRunID = 0 },
		"missing workflow actor": func(_ *BrokerApproval, h *brokerHandoffAssembly) { h.grant.WorkflowActorID = 0 },
		"non-experimental":       func(_ *BrokerApproval, h *brokerHandoffAssembly) { h.experimental = false },
		"non-reusable signed source": func(_ *BrokerApproval, h *brokerHandoffAssembly) {
			h.request.Source = "github-rest-workflow-v1"
			h.source = "github-rest-workflow-v1"
		},
	} {
		t.Run(name, func(t *testing.T) {
			a, h := approval, *assembly
			mutate(&a, &h)
			if name == "non-reusable signed source" {
				if !brokerHandoffNeedsGitHubOIDCAdmission(a, &h) {
					t.Fatal("did not require OIDC outside the signed App REST reusable-callee route")
				}
			} else if brokerHandoffNeedsGitHubOIDCAdmission(a, &h) {
				t.Fatal("required OIDC forwarding for a profile outside the public reusable-callee route")
			}
		})
	}
}

func TestBrokerChildVerificationTokenIsOmittedOnlyForPublicReusableCreate(t *testing.T) {
	policy := handoff.GroupPolicy{Version: 3, RepositoryVisibility: "public"}
	controller := controllerApproval{GroupPolicy: policy}
	base := BrokerApproval{Mode: "controller", Phase: "create", GroupPolicy: policy}
	plan := func(c controllerApproval, source string) *brokerControllerPlan {
		return &brokerControllerPlan{
			controller: c,
			handoff:    &brokerHandoffAssembly{experimental: true, request: BrokerProvenanceRequest{Version: 2, Source: source}},
		}
	}
	reusable := plan(controller, handoff.ReusableCalleeSource)
	for _, tc := range []struct {
		name             string
		approval         BrokerApproval
		plan             *brokerControllerPlan
		wantForwardToken bool
	}{
		{name: "public reusable create", approval: base, plan: reusable, wantForwardToken: false},
		{name: "private reusable create", approval: func() BrokerApproval { a := base; a.GroupPolicy.RepositoryVisibility = "private"; return a }(), plan: plan(func() controllerApproval { c := controller; c.GroupPolicy.RepositoryVisibility = "private"; return c }(), handoff.ReusableCalleeSource), wantForwardToken: true},
		{name: "legacy group", approval: func() BrokerApproval { a := base; a.GroupPolicy = handoff.GroupPolicy{Version: 2}; return a }(), plan: plan(controllerApproval{GroupPolicy: handoff.GroupPolicy{Version: 2}}, handoff.ReusableCalleeSource), wantForwardToken: true},
		{name: "public non-reusable create", approval: base, plan: plan(controller, "github-rest-workflow-v1"), wantForwardToken: true},
		{name: "public reusable non-create phase", approval: func() BrokerApproval { a := base; a.Phase = "before-ack"; return a }(), plan: reusable, wantForwardToken: true},
		{name: "public paired route", approval: func() BrokerApproval { a := base; a.Mode = "paired-terminal"; return a }(), plan: reusable, wantForwardToken: true},
		{name: "public organization scope", approval: func() BrokerApproval { a := base; a.ManagementScope = organizationOnlyManagementScope; return a }(), plan: func() *brokerControllerPlan {
			c := controller
			c.ManagementScope = organizationOnlyManagementScope
			return plan(c, handoff.ReusableCalleeSource)
		}(), wantForwardToken: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := brokerChildVerificationToken(tc.approval, tc.plan, "synthetic-verification-token")
			want := ""
			if tc.wantForwardToken {
				want = "synthetic-verification-token"
			}
			if got != want {
				t.Fatalf("child verification token = %q, want %q", got, want)
			}
			data, err := json.Marshal(brokerControllerCredentials{InstallationToken: "synthetic-installation-token", VerificationToken: got})
			if err != nil || !bytes.Contains(data, []byte("synthetic-installation-token")) {
				t.Fatal("child payload lost its installation token")
			}
			if tc.wantForwardToken && !bytes.Contains(data, []byte("synthetic-verification-token")) {
				t.Fatal("non-public route lost its required verification token")
			}
			if !tc.wantForwardToken && (bytes.Contains(data, []byte("synthetic-verification-token")) || bytes.Contains(data, []byte(`"verification_token"`))) {
				t.Fatalf("public reusable payload retained verification credential: %s", data)
			}
		})
	}
}

func TestBrokerHandoffCarrierBoundedChildFailures(t *testing.T) {
	binary := testBrokerBinary(t)
	parent, _ := filepath.EvalSymlinks(t.TempDir())
	for _, mode := range []string{"positive", "early-exit", "blocked-control", "blocked-input", "overflow", "child-fail", "start-fail", "canceled"} {
		t.Run(mode, func(t *testing.T) {
			budget := 200 * time.Millisecond
			if mode == "positive" {
				budget = 3 * time.Second
			}
			ctx, cancel := context.WithTimeout(context.Background(), budget)
			defer cancel()
			if mode == "canceled" {
				cancel()
			}
			root := parent
			if mode == "start-fail" {
				root = filepath.Join(parent, "absent")
			}
			h := &issuedControllerHandoff{receipt: []byte("receipt"), envelope: []byte("binding"), payload: bytes.Repeat([]byte("x"), handoff.MaxCredentialBytes), deadline: time.Now().Add(3 * time.Second)}
			// Fill FD3 past pipe capacity for the blocked-control case.
			if mode == "blocked-control" {
				h.receipt = bytes.Repeat([]byte("r"), handoff.MaxReceiptBytes)
				h.envelope = bytes.Repeat([]byte("b"), handoff.MaxBindingBytes)
			}
			started := time.Now()
			e := invokeBrokerControllerHandoff(ctx, binary, root, filepath.Join(parent, "handoff-"+mode), parent, h)
			if (e == nil) != (mode == "positive") || time.Since(started) > 4*time.Second {
				t.Fatalf("carrier outcome=%v elapsed=%v", e, time.Since(started))
			}
		})
	}
}

type handoffTestSigner struct {
	key    ed25519.PrivateKey
	calls  int
	fail   bool
	before func()
}

func (s *handoffTestSigner) Sign(ctx context.Context, b []byte) ([]byte, error) {
	s.calls++
	prefix := []byte("gh-runnerd/g01-issued-credential-binding/v1\x00")
	if !bytes.HasPrefix(b, prefix) {
		return nil, errBroker
	}
	var claims handoff.BindingClaims
	if json.Unmarshal(b[len(prefix):], &claims) != nil {
		return nil, errBroker
	}
	deadline, ok := ctx.Deadline()
	if !ok || !deadline.Equal(claims.ExpiresAt) || deadline.After(time.Now().Add(handoff.MaxProcessDuration)) {
		return nil, errBroker
	}
	if s.before != nil {
		s.before()
	}
	if s.fail || ctx.Err() != nil {
		return nil, errBroker
	}
	return ed25519.Sign(s.key, b), nil
}
func testHandoffAssembly(t *testing.T, api *brokerAPI) (*brokerHandoffAssembly, *handoffTestSigner) {
	t.Helper()
	key := ed25519.NewKeyFromSeed(bytes.Repeat([]byte{71}, 32))
	issuer, e := handoff.NewIssuerRoot("fixture-issuer", key.Public().(ed25519.PublicKey))
	if e != nil {
		t.Fatal(e)
	}
	signer := &handoffTestSigner{key: key}
	return &brokerHandoffAssembly{signer: signer, issuer: issuer, workflow: api.provenanceRoot, source: api.provenance.Source(), launch: func(context.Context, *issuedControllerHandoff, string) error { return errBroker }}, signer
}
func TestBrokerHandoffAssemblyRefusesBeforeManagementInput(t *testing.T) {
	for _, fault := range []string{"missing signer", "missing issuer", "missing workflow", "same role key", "same ID different key"} {
		t.Run(fault, func(t *testing.T) {
			entry := newPairedBrokerEntryFixture(t)
			assembly, signer := testHandoffAssembly(t, entry.api)
			var a BrokerApproval
			raw, _ := os.ReadFile(entry.files.ApprovalPath)
			if json.Unmarshal(raw, &a) != nil {
				t.Fatal("approval")
			}
			a.Mode = "controller"
			a.Phase = "create"
			raw, _ = json.Marshal(a)
			if os.WriteFile(entry.files.ApprovalPath, raw, 0600) != nil {
				t.Fatal("approval")
			}
			files := entry.files
			files.WorkerApproval = ""
			files.WorkerStateDirectory = ""
			switch fault {
			case "missing signer":
				assembly.signer = nil
			case "missing issuer":
				assembly.issuer = handoff.IssuerRoot{}
			case "missing workflow":
				assembly.workflow = handoff.TrustRoot{}
			case "same role key":
				adapter := entry.api.provenance.(*signedBrokerFixtureAdapter)
				assembly.issuer, _ = handoff.NewIssuerRoot("other-role", adapter.public)
			case "same ID different key":
				other := ed25519.NewKeyFromSeed(bytes.Repeat([]byte{72}, 32))
				assembly.workflow, _ = handoff.NewTrustRoot(entry.api.provenanceRoot.KeyID(), other.Public().(ed25519.PublicKey))
			}
			inputPath := filepath.Join(entry.parent, "unread-management")
			if os.WriteFile(inputPath, entry.input, 0600) != nil {
				t.Fatal("input")
			}
			input, e := os.Open(inputPath)
			if e != nil {
				t.Fatal(e)
			}
			defer input.Close()
			if _, e := runBrokerWithPrivateHandoff(context.Background(), files, input, entry.api, assembly); e == nil {
				t.Fatal("invalid private assembly accepted")
			}
			pos, e := input.Seek(0, io.SeekCurrent)
			if e != nil || pos != 0 || len(entry.fixture.calls) != 0 || signer.calls != 0 {
				t.Fatal("invalid roots read management input or invoked effects")
			}
		})
	}
}
func TestBrokerHandoffPostMintGuardAndPermanentAttempt(t *testing.T) {
	binary := testBrokerBinary(t)
	for _, fault := range []string{"positive", "source mismatch", "reserved source", "preflight", "claim loss", "sign failure", "claim loss during sign", "launch failure", "child early-exit", "child blocked-control", "child blocked-input", "child overflow", "child canceled", "child start-fail", "child failure"} {
		t.Run(fault, func(t *testing.T) {
			a, c, api, f, path := newBrokerFixture(t)
			a.Mode = "controller"
			a.Phase = "create"
			legacy := 0
			plan := brokerTestPlan(t, &a, filepath.Dir(path), func(context.Context, []byte, string) error { legacy++; return nil })
			plan.controller.WorkflowRunID = 7
			plan.controller.WorkflowActorID = 73
			plan.controller.WorkflowRef = "refs/heads/main"
			plan.raw, _ = json.Marshal(plan.controller)
			a.ControllerApprovalSHA256 = handoff.Digest(plan.raw)
			plan.approval = a
			request, e := brokerProvenanceRequest(a, plan.controller, api.provenance.Source())
			if e != nil {
				t.Fatal(e)
			}
			receipt, e := api.provenance.Attest(context.Background(), request)
			if e != nil {
				t.Fatal(e)
			}
			plan.receiptRaw, _ = json.Marshal(receipt)
			assembly, signer := testHandoffAssembly(t, api)
			plan.handoff = assembly
			preparations := 0
			prepare := plan.localPrepare
			plan.localPrepare = func(ctx context.Context, path string) (brokerPreparationReceipt, error) {
				preparations++
				return prepare(ctx, path)
			}
			if fault == "reserved source" {
				assembly.source = handoff.ReusableCalleeSource
			}
			if fault == "source mismatch" {
				assembly.source = "other-valid-source"
			}
			launches := 0
			assembly.launch = func(ctx context.Context, h *issuedControllerHandoff, _ string) error {
				launches++
				b, e := handoff.DecodeStrictBinding(h.envelope)
				deadline, ok := ctx.Deadline()
				if e != nil || !ok || !b.ExpiresAt.Equal(h.deadline) || !deadline.Equal(h.deadline) || b.ExpiresAt.After(time.Now().Add(handoff.MaxProcessDuration)) || b.ExpiresAt.After(receipt.ExpiresAt) || b.ExpiresAt.After(a.ExpiresAt) || len(h.payload) != b.PayloadLength || handoff.Digest(h.payload) != b.PayloadSHA256 || !bytes.Equal(h.receipt, plan.receiptRaw) {
					t.Fatal("issued exact bytes/deadline lost")
				}
				if strings.HasPrefix(fault, "child ") {
					mode := strings.TrimPrefix(fault, "child ")
					if mode == "failure" {
						mode = "child-fail"
					}
					runCtx, cancel := context.WithTimeout(ctx, 200*time.Millisecond)
					defer cancel()
					if mode == "canceled" {
						cancel()
					}
					root := filepath.Dir(path)
					if mode == "start-fail" {
						root = filepath.Join(root, "absent")
					}
					started := time.Now()
					e := invokeBrokerControllerHandoff(runCtx, binary, root, filepath.Join(filepath.Dir(path), "handoff-"+mode), plan.statePath, h)
					if e == nil || time.Since(started) > 2*time.Second {
						t.Fatal("child failure did not return bounded refusal")
					}
					return e
				}
				if fault == "launch failure" {
					return errBroker
				}
				return nil
			}
			if fault == "preflight" {
				f.badGroup = true
			}
			if fault == "sign failure" {
				signer.fail = true
			}
			if fault == "claim loss" {
				// Lose held admission after preflight's last response, before signing.
				api.client.Transport = handoffClaimLossTransport{inner: api.client.Transport, after: func() { os.Rename(f.admissionRoot, f.admissionRoot+"-lost") }}
			}
			if fault == "claim loss during sign" {
				signer.before = func() { os.Rename(f.admissionRoot, f.admissionRoot+"-lost") }
			}
			result, e := brokerExecuteWithProvenance(context.Background(), a, brokerInput{PEM: string(c.PEM)}, path, api, plan, &receipt)
			if fault == "source mismatch" || fault == "reserved source" {
				if e == nil || preparations != 0 || f.tokenCalls != 0 || len(f.calls) != 0 || signer.calls != 0 || launches != 0 {
					t.Fatalf("source mismatch reached effects: err=%v preparations=%d mints=%d calls=%v signs=%d launches=%d", e, preparations, f.tokenCalls, f.calls, signer.calls, launches)
				}
				return
			}
			if (e == nil) != (fault == "positive") || f.tokenCalls != 1 || legacy != 0 {
				t.Fatalf("unsafe broker path: result=%+v err=%v mints=%d legacy=%d", result, e, f.tokenCalls, legacy)
			}
			wantSigns, wantLaunches := 1, 1
			if fault == "preflight" || fault == "claim loss" {
				wantSigns, wantLaunches = 0, 0
			}
			if fault == "sign failure" || fault == "claim loss during sign" {
				wantLaunches = 0
			}
			if signer.calls != wantSigns || launches != wantLaunches {
				t.Fatalf("unguarded handoff: signs=%d launches=%d", signer.calls, launches)
			}
			before := f.tokenCalls
			if _, e := brokerExecuteWithProvenance(context.Background(), a, brokerInput{PEM: string(c.PEM)}, path, api, plan, &receipt); e == nil || f.tokenCalls != before || signer.calls != wantSigns || launches != wantLaunches {
				t.Fatal("ambiguous attempt retried")
			}
			stored, _ := os.ReadFile(filepath.Join(path, "broker.jsonl"))
			for _, forbidden := range []string{f.token, "payload_sha256", "payload_length", "g01-issued-credential-binding"} {
				if bytes.Contains(stored, []byte(forbidden)) {
					t.Fatal("issuance secrets persisted")
				}
			}
		})
	}
}

type handoffClaimLossTransport struct {
	inner interface {
		RoundTrip(*http.Request) (*http.Response, error)
	}
	after func()
}

func (t handoffClaimLossTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	res, e := t.inner.RoundTrip(r)
	if strings.HasSuffix(r.URL.Path, "/runner-groups/3/repositories") {
		t.after()
	}
	return res, e
}
