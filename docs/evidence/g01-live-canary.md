# G01 live-canary evidence and current plan

Current target scope: any separately authorized canary will target the dedicated
public test repository `1XP-AI/gh-runnerd-public-canary` under GitHub Free. The
development repository `1XP-AI/gh-runnerd` is not the test target.
Private-repository tests are excluded.
The private-target records below are historical evidence and do not define
current acceptance. The current public-only readiness state and remaining gates
are recorded in the final dated sections.

Status: **not run; public execution still needs explicit authorization for the
named environment and reviewed immutable harness/workflow commit**. Registering
live resources, minting JIT and running workflows require that authorization.
Do not count offline fixture results as live acceptance for the checklist below.

The public test repository has a manual caller and reusable runner workflow,
but no canary run; dedicated group #3 has zero runners. The App installation
metadata is API-verified, while its selected repository membership remains
user-confirmed because the installation-repository endpoint requires an
additional `user` scope. Current readback is recorded in the final dated
section. This document does not authorize execution.

A separate [tagged controller phase driver](g01-live-driver.md) now provides a
reviewable executable for bounded controller operations. It has not run live and
does not launch workers or complete the phases below. The original fixture
remains loopback-only.

## Workflow and controller-phase provenance boundary

The inactive canary template is phase-agnostic: it keeps manual
`workflow_dispatch` but defines no dispatch inputs at all, and does not put a
phase in `run-name`. Do not infer a controller phase from `run-name` or workflow
inputs.
In the offline contract, the controller approval identifies one exact workflow
run ID and an allowed phase set; the signed broker provenance receipt binds the
approval digest, that run ID, and the selected controller phase for an
invocation. This fixture contract is not production provenance evidence. The
production authenticated provenance source and reviewed trust-root
provisioning/rotation remain unresolved, as does the provider-side conditional
delete gate. This template correction closes neither gate and authorizes no live
execution.

Release/source and byte qualification (2026-10-25): the named private target
offers Linux ARM64 runner `v2.338.0`. Its official archive and all ten image
layers have been hash-verified, and selected image runner/Node bytes match the
archive. The current experimental pin selects that immutable ARM64 manifest;
see the [runner checkpoint](g01-runner-release-checkpoint.md#2026-10-25-target-offer-archive-and-image-bytes).
These static results do not establish runtime behavior or authorize a canary.

## Required environment and authorization record

### Read-only preparation checkpoint — 2026-10-22

The maintainer authorized preparation, not execution. A dedicated private,
non-archived repository was located through `gh`; its name and local endpoint
remain in the private approval conversation, not this public record. Its current
workflow is manual-only, has empty token permissions, one ten-minute job and
non-cancelling concurrency. However, it targets macOS ARM64 with a fixed label
and prints the runner name. It is **not** the nonce-scoped Linux workload in
`experiments/g01-canary-assets`, and is not approved for this experiment.

The preparation host is macOS ARM64 and has a configured Docker Desktop Linux
context. Only local context metadata was inspected: daemon availability, worker
isolation and resources have not been verified. No context was switched, image
pulled, container started or runner changed. Approximately 7.5 GiB free disk was
observed, so runtime preparation must wait for adequate measured headroom.
The proposed first scope is one disposable Linux ARM64 worker (1 vCPU / 1 GiB),
one controller/session/scale set and one baseline job, with no host socket or
controller mounts in the worker. No current native runner is a fallback target.

The organization runner-group metadata request returned HTTP 403. Selected-only
repository policy, group identity and existing-runner inventory therefore remain
unverified; no authentication scopes or App permissions were changed. A reviewed
nonce-bound workflow commit, immutable executor/runtime inputs, separate
controller/broker identities, authenticated provenance/trust roots and supported
conditional cleanup are still required. A configured context or a successful
source review cannot clear these live gates. Later fault phases need their own
explicit approval; do not dispatch even the baseline from this checkpoint.

### Execution checklist

The 2026-10-25 read-only preparation additionally verified the target's offered
runner package and static distribution/image bytes. The earlier authenticated
UI inspection confirmed a dedicated, nondefault group selecting only the private
target with public repositories disabled and zero configured runners; its
All-workflows policy still needs the approved workflow restriction. Current
`gh` runner-group reads remain HTTP 403. Neither the earlier UI observation nor
the successful package-list read proves authority of the eventual execution
principal. Exact workflow/runtime/controller identities and the provenance and
cleanup capabilities below remain required.

### Read-only revalidation — 2026-11-01

Private observation record: `G01-CANARY-READONLY-2026-11-01`; captured
2026-11-01 (date-only; the exact query time was not retained in this public
record). The private GitHub metadata, workflow, prior-run, current-head, and
separate-review claims below are coordinator-supplied from the private approval
record; this document review did not query GitHub or independently verify them.
Private repository/workflow identities and raw responses remain omitted here.

The target remains private and non-forked. Its dedicated runner group is
selected-only, selects one private repository, blocks public repositories, and
currently has zero registered runners. The group reports
`restricted_to_workflows: false` with no selected workflow entries, so the
current policy is not execution-ready. The runner-group `GroupPolicy` v2
preflight requires workflow restriction to be enabled and exactly one selected
entry matching the independently approved full-SHA reusable-callee workflow;
the observed policy fails that gate. No runner-group setting was changed.

The private approval record says the workflow uses a manual caller pinned to a
reusable callee by full commit SHA, and that a separate Luna Max static review
returned HOLD because the group policy and runtime readiness do not qualify. It
also records an earlier successful baseline run on an older macOS ARM64 workflow;
that run does not qualify the current Linux ARM64 nonce workflow. The record
reports no run for the current private workflow head.

Public source at merge `f41f782527f30fddb254165625ec7f772a63b2bc` contains
reusable-callee `Request`/signed `Receipt` v2 and `PublicPolicy` v3 provenance
checks, plus the runner-group `GroupPolicy` v2 preflight;
[Public CI #41304144352](https://github.com/1XP-AI/gh-runnerd/actions/runs/41304144352)
is coordinator-reported as passed on merge
`f41f782527f30fddb254165625ec7f772a63b2bc` using hosted runners; this document
review did not query the remote run status.
This source/CI result does not establish production trust-root provisioning,
runner/JIT readiness, or server-side conditional cleanup.

The public [actual-host checkpoint dated 2026-10-28](https://github.com/1XP-AI/gh-runnerd/issues/1#issuecomment-6395166330)
separately reports Docker Engine metadata on the test host and successful
download and digest verification of the selected immutable ARM64 runner image.
No container was started. These are coordinator-reported observations from
that date; this review did not repeat them. They establish endpoint metadata
and image presence at that time, not current readiness, worker isolation, or
effective resource enforcement.

That actual-host checkpoint is distinct from the development host's configured
Docker Desktop Linux context. For that separate context, daemon availability,
worker isolation, and resource limits have not been verified. The
private-target revalidation made read-only GitHub metadata requests only.
During that revalidation, no canary workflow was dispatched; no self-hosted
runner or JIT operation, canary credential mint/read, Docker
daemon/image/container operation, or Scale Set operation occurred. Live
acceptance remains open.

### Fresh Luna Max exact-head readiness review — 2026-11-01

Disposition: **HOLD / NO-GO**. This fresh read-only review evaluated public
main source SHA `f90b2d173d8ea4a39f7d3b54be15de0d900412bf`. The review itself
performed no workflow dispatch, runner/JIT, credential, Docker/host,
runner-group, App, or file mutation. The preceding 2026-11-01 checkpoint is
preserved as historical; this subsection is its subsequent documentation-only
record.

The current GitHub review reports that the private target runner group selects
the target repository but has `restricted_to_workflows: false`, an empty
`selected_workflows` list, and zero runners. The current Linux ARM64/JIT
workflow has no run. A historical run was a macOS ARM64
runner-baseline, not current Scale Set/JIT evidence. The App installation
membership recheck returned `403`, so the last user-confirmed exclusion is not
current verification. Private repository/workflow identity, workflow
path/SHA, installation ID, raw responses, host paths, credentials, and tokens
remain omitted.

The five historical findings remain bounded as follows; the anchors were
checked against the exact source SHA above:

| # | Finding and current disposition | Current source anchors |
|---|---|---|
| 1 | Durable one-shot `inspect` consumption was corrected offline: preparation rejects a previously seen phase, and the driver records `inspect` before preflight/read. This is not live evidence. | `experiments/g01-scaleset/livecanary/preparation.go:43-57`; `experiments/g01-scaleset/livecanary/driver.go:580-592` |
| 2 | FIFO/named-pipe shape is not authenticated caller provenance. Approved and paired execute paths remain quarantined; production broker provenance and trust-root authority remain unresolved. | `experiments/g01-scaleset/livecanary/controller_process_handoff.go:181-187`; `experiments/g01-scaleset/cmd/g01-live/main.go:67-72,231-234`; `experiments/g01-scaleset/livecanary/controller_experiment.go:11-12` |
| 3 | The experimental FD3 controller path is not live-cleared without broker-only policy/launch authority and trust roots; its offline entry requires the compiled policy/grant and exact approval, with independent roots checked before input. | `experiments/g01-scaleset/livecanary/controller_experiment.go:23-65,68-97`; `experiments/g01-scaleset/livecanary/controller_process_handoff.go:27-28,59-66` |
| 4 | The selected phase is bound into the derived request and signed receipt/binding, then checked before credential input. This remains offline-only evidence. | `experiments/g01-scaleset/livecanary/controller_handoff.go:250-266,386-415,452-477` |
| 5 | The driver requires `ConditionalScaleSetDeleter` with a server-side version/ETag freshness fence, but pinned `actions/scaleset` v0.5.0 is called through ID-only `DeleteRunnerScaleSet`; atomic cleanup remains a live blocker. | `experiments/g01-scaleset/go.mod:5-8`; `experiments/g01-scaleset/livecanary/cleanup_fence.go:39-49`; `experiments/g01-scaleset/livecanary/driver.go:542-553,658-669`; `experiments/g01-scaleset/livecanary/sdk.go:383-384` |

No canary was performed, and this re-review does not authorize one. The
reviewer made no source changes, tests, GitHub writes, commit, or push. Rollback:
revert this subsection only; it changes no source, runtime, or GitHub state.

### Read-only host runtime recheck — 2026-11-01

Coordinator-observed facts from the existing connected SSH terminal during this
turn: the host was Darwin/arm64; the Docker context was `colima`; and Docker
reported Linux/aarch64, 4 CPUs, `MemTotal` 8307113984 bytes, and
`ServerVersion` 29.5.2. Host-root disk reporting showed 460 GiB total, 12 GiB
used, and 222 GiB available; this is the host root filesystem, not the Docker
VM disk. An image inspection for
`ghcr.io/actions/actions-runner@sha256:9644537b29b4799cb752a2f23a45a1e603cf74c3c5998241a1533f0e8c3dc649`
reported the expected image reference absent from this Docker context.

No image pull, container start, runner/JIT operation, workflow dispatch, Scale
Set operation, or resource/configuration change was performed. This
point-in-time observation does not prove current VM disk headroom,
isolation/resource enforcement, trusted runtime readiness, or live Scale Set
behavior. The Oct 28 report remains historical; this newer observation
supersedes it only for current Docker version and image presence. Rollback:
remove this subsection only; it is documentation-only and changes no source,
runtime, or GitHub state.

### Authorized runner-group workflow policy — 2026-11-03

After explicit maintainer authorization, the dedicated runner group was updated through
the GitHub CLI to require workflow restrictions and allow exactly one
same-repository reusable workflow pinned to a full commit SHA. The private
repository path and workflow SHA are omitted from this public evidence. The
existing repository scope was intended to remain one selected private
repository, with public repositories disabled.

The initial update enabled workflow restrictions but also cleared the selected
repository list. Read-after-write immediately found zero selected repositories
and zero runners. The original private repository selection was restored using
the group repository-access endpoint. Final read-back confirmed one selected
private repository, public repositories disabled, workflow restriction enabled,
one full-SHA workflow entry, and zero runners. A read-only workflow-run listing
at 2026-11-03 02:22 UTC showed only a historical macOS runner-baseline run;
no post-policy canary run was present.

This is a permission-policy result only. At the time of this policy update, the
pinned reusable workflow was still a static proposal without the caller guard
recorded below. This policy change did not qualify its runtime, broker
provenance, trust roots, worker isolation/resource limits, or cleanup safety.
It does not authorize workflow dispatch, runner registration, JIT issuance, or
host/Docker operations. Full G01 remains HOLD / NO-GO. Rollback to the previous
workflow-access setting requires explicit maintainer authorization; no canary
execution state was created.

### Read-only Colima storage recheck — 2026-11-03 02:27 UTC

From the existing test-host SSH shell, `colima status` reported a running
macOS Virtualization.Framework VM with a Docker runtime on `aarch64` using
`virtiofs`. `colima list` reported 4 CPUs, 8 GiB configured memory and a
60 GiB configured disk. Docker reported Linux/aarch64, 4 CPUs,
`MemTotal` 8307113984 bytes, Engine 29.5.2, and Docker root `/var/lib/docker`.
Inside that VM, `df -h /var/lib/docker` reported 59G total, 17G used and 40G
available. Host-root `df -h /` reported 460 GiB total, 12 GiB used and 222 GiB
available. Inspecting the pinned runner image still returned “No such image”;
inspection did not pull it.

No image pull, container start, runner/JIT operation, workflow dispatch, Scale
Set operation or host/Docker configuration change occurred. This is a
point-in-time storage/capacity observation only; it does not prove worker
isolation, enforcement of the intended per-job resource limit, trusted runtime
readiness or live Scale Set behavior. The runner image remains absent. Full G01
is still HOLD / NO-GO; execution needs separate authorization. Rollback: remove
this subsection only; it is documentation-only.

### Caller-bound workflow and policy recheck — 2026-11-03

The coordinator directly rechecked the private workflow and runner-group state
with `gh` after the policy update. A private companion workflow change binds the
reusable job to a manual caller from the intended repository on its `main`
branch and pins the guarded callee by full commit SHA. The repository, workflow
path, immutable SHA and private PR identity are intentionally omitted here. The
contract suite (five tests), standalone contract check, `actionlint`, and PR
quick-check passed. GitHub Codex completed review of the exact PR head without
findings, and the change was merged. This review covers the caller guard and
static workflow contract; it is not a fresh review of every live harness phase,
authority handoff, cleanup barrier or fault-injection step.

Read-after-merge confirms the runner group is selected-only, public repository
access is disabled, workflow restriction is enabled, exactly one full-SHA
workflow is selected, exactly one private repository is selected, and zero
runners are registered. A read-only workflow-run query found only a historical
macOS ARM64 baseline; no post-policy
canary run exists. This closes the static caller-binding and workflow-selection
checks only. It does not qualify the host/runtime, authenticated production
provenance or trust roots, worker isolation/resource enforcement, provider-side
conditional cleanup, or the Linux ARM64/JIT behavior. No workflow was
dispatched and no runner, JIT, credential, Scale Set, Docker or host operation
was performed.

### Read-only protected-environment status — 2026-11-03

A read-only GitHub CLI listing for Actions environments in the private canary
repository returned `total_count: 0`. No GitHub Actions environment or
environment-protection rule is configured. This metadata check changed no
environment, workflow, secret or repository setting. A protected approval
environment remains an open pre-execution gate; configuring one requires its
own explicit authorization and does not qualify the live harness or runtime.

The caller's `main` ref does not currently meet the reusable callee's required
`github.ref_protected == true` condition, so the caller remains fail-closed. The
candidate identity mapping described below is static preparation only:
the controller approval is still an invalid placeholder, no workflow run ID or
experiment approval exists, and no Scale Set, session, runner, credential or
host resource was created or changed. The driver permanently pins the first
experiment's ownership and journal; the candidate identity must not be reused
for a later experiment without the separately reviewed reconciliation described
in the [driver record](g01-live-driver.md#private-approval-and-invocation).

### Read-only repository-plan check — 2026-11-03

Additional read-only `gh api` checks against the private canary repository's
`main` branch-protection and repository-ruleset endpoints returned HTTP 403
with GitHub's plan-entitlement response requiring GitHub Pro or public
visibility. The repository is intentionally private, so the `main` ref cannot
currently satisfy `github.ref_protected`; retain the caller's fail-closed
guard. No branch rule, ruleset, environment, visibility, workflow, runner or
other repository setting was changed. See the [branch-protection API
documentation](https://docs.github.com/en/rest/branches/branch-protection#get-branch-protection).

GitHub's [deployment-environment documentation](https://docs.github.com/en/actions/reference/workflows-and-actions/deployments-and-environments)
states that required-reviewer protection for private-repository environments
is available only with GitHub Enterprise; Free, Pro and Team provide that
protection only for public repositories. Therefore the private canary needs an
eligible Enterprise-backed owner before both protected-ref and human-review
gates can be configured. Do not make the canary public or weaken the caller
guard to work around this constraint. Selecting another private repository
would require separately rechecking its owner plan, App access and runner-group
scope. No canary workflow was dispatched; execution still requires its own
concrete maintainer authorization.

### Historical Luna Max static harness review — 2026-11-03

Disposition: **HOLD** at exact public source HEAD
`686df326b911184b9c3df2c9bd2a9f7ba65b5b49`. The review performed no tests,
program execution, file mutation, GitHub write, credential, runner, host or
Scale Set operation.

Finding F1 was the mismatch between legacy broker launch flags and the
`g01-live` command's unconditional rejection of direct execution. The rebuttal
is limited to the selected GroupPolicy v2 reusable-callee route: ordinary
`RunBroker` rejects a v2 approval without the experimental signed assembly
before making GitHub API calls; the selected route validates the signed
reusable-callee binding and launches the explicit experimental mode. The
direct-execution CLI flags remain rejected.

The legacy `g01-broker --execute-approved-broker` / `RunBroker` route remains
callable when `GroupPolicy` is omitted and has its zero value. Explicit
non-v2 `GroupPolicy` JSON is rejected; the legacy approval is unversioned. It
can make authenticated identity calls and mint an installation token before
launching `g01-live` with the incompatible direct flags, which `g01-live`
rejects before reading its input. This route therefore has pre-rejection live
effects; it is not side-effect-free and must not be used for the selected
canary. The finding is rebutted only within the selected v2 route's scope.
This PR does not disable the legacy route; any broad G01 live authorization
must explicitly exclude it or separately block that path before use.

Finding F2 was the absence of a production caller for the public evidence
allowlist. The candidate adds the tagged `--sanitize-public-evidence` output
mode described below. At the reviewed parent, the new focused CLI test failed
because this mode was not recognized; after the change,
the focused test passed under Go 1.27.3:

```sh
GOTOOLCHAIN=auto go test -tags g01_live ./cmd/g01-live -run 'TestPublicEvidenceSanitizer' -count=1
```

The sanitizer closes the output-path gap for manually verified observations
but does not establish their truth or close the live checklist.

The historical review could not close checklist items 353–356 offline: the rendered
private workflow and worker/executor are not in this checkout, and current
runtime, isolation, resource enforcement, live fault outcomes, actual sanitized
timeline, authorization and owned cleanup remain unqualified. Preserve the
checklist as open. Re-review the final immutable candidate after its changes are
committed.

### Follow-up Luna Max candidate review — 2026-11-03

Disposition at exact public source HEAD
`9483727b42054c94ba4511d86ab9343f831f6c01`: **APPROVE offline/static;
HOLD live**. The source and documentation review ran no tests, programs, or
live actions. It found no P0/P1 issue in the sanitizer or selected v2 route.
The review confirmed the bounded single-document parser and allowlisted output,
and identified a P2: the recursive duplicate-key scan lacked an explicit JSON
nesting-depth cap. A focused test reproduced that the 17-level input was
accepted at this head; the candidate now caps container nesting at 16 and the
boundary test passes at 16 and rejects 17. A fresh exact-head review of this
correction was pending at that time; the following section records its result.

The same review noted that the preceding section recorded only the historical
`686df326` review. This follow-up is the exact-head record for `9483727`; neither
review closes the live runtime, authority, authorization, fault-outcome,
sanitized-timeline or owned-cleanup gates. The legacy zero-GroupPolicy route
remains outside the selected v2 canary and is a no-go for any broader G01 live
authorization unless explicitly excluded or separately disabled.

### Exact-head Luna Max delta review — 2026-11-03

Disposition at exact public source HEAD
`88331bdb7fc81a4b390bf0d62502755ea009337d`: **APPROVE offline/static;
HOLD live**. The read-only review ran no tests, programs, or live actions and
reported no P0/P1/P2/P3 findings. It confirmed the scanner starts at depth zero
and rejects objects or arrays at depth 16 or greater, the boundary test accepts
16 containers and rejects 17, and the exact-case, duplicate-key, null
prevalidation and allowlisted-serialization checks remain present. Previously
recorded focused-test results were not independently rerun by this review and
remain attributed to their original execution.

This review resolves the pending exact-head delta for the depth-cap correction;
it does not qualify runtime behavior or authorize a canary. Provenance/trust,
isolation and resource enforcement, cleanup, concrete live authorization and
the remaining checklist gates remain open. The omitted zero-GroupPolicy legacy
route remains excluded from the selected v2 canary and a no-go for broader G01
live authorization unless explicitly excluded or separately disabled.

The checked repository, runner-group, workflow and App entries below describe
the historical private-target preflight. They do not establish settings for
the separate private target prepared later; runner-group IDs are
organization-scoped. Its state is recorded in the later rechecks below.

- [x] Maintainer identified one disposable **private** repository in the
  organization. The reviewed workflow identity and full SHA are recorded in
  the private repository and group configuration; no public fork/PR execution
  is allowed.
- [x] The runner group selects only that private repository, disables public
  repository access, and restricts execution to exactly one full-SHA reusable
  workflow. The private identifiers are omitted from this public record.
- [x] A fresh read-only `gh` recheck confirmed the runner-group repository ID
  matches the private caller repository, the group selects only that
  repository and the exact pinned reusable workflow, public repositories are
  disabled, and the group currently has zero runners. The callee names both
  this group and the nonce-bound label, so runners in other groups cannot
  receive its jobs; there are no existing runners in the selected group at this
  checkpoint. Recheck inventory immediately before any separately authorized
  dispatch because group membership can change.
- [x] Assign and statically verify the candidate canary identity before creating
  resources. The private manual caller's fixed 32-lowercase-hex `run-name`
  suffix is the reusable callee's runner-label suffix; `Approval.setName()`
  derives the scale-set and session-owner name as `g01-<owner_nonce>`. The
  controller approval must use that same suffix as `owner_nonce`, making its
  scale-set name equal to the workflow's required runner label. Private names,
  suffix and immutable workflow SHA remain in the private record.
- [x] A read-only `gh api` recheck on 2026-11-03 confirmed that the
  maintainer-supplied existing organization App installation has
  `organization_self_hosted_runners: write`. No App permission, installation or
  repository setting was changed. Private App identifiers are omitted here.
- [x] Offline source/fixture evidence verifies the v3 broker builds the management
  credential payload from authenticated issuance and sends it through the bounded
  handoff to the selected controller child; the controller validates the signed
  receipt/binding before reading credentials. The controller validates the
  approved organization-only scope and keeps the workflow-verification token
  distinct where a phase requires it. See the [broker evidence](g01-broker.md),
  [organization-only scope ledger](g01-organization-management-scope.md), and
  passing separate-process fixtures
  TestControllerProcessHandoffActualBrokerSeparateProcess and
  TestControllerProcessHandoffV3ActualBrokerChild. This closes source-level
  custody evidence only. The current controller launches no worker child, so
  actual worker credential inheritance, deployed identity, runtime isolation,
  live issuance and production provenance remain unqualified.
- [ ] Dedicated trusted controller and disposable worker environment is named.
  Prefer one Linux ARM64 worker on an explicitly chosen Docker endpoint/runtime;
  Docker Desktop presence alone is not authorization to use it. Native macOS
  requires a separately approved trusted execution identity. Do not share the
  management credential context with job code.
- [x] Plan a maximum budget of **one active worker**, one scale set, one session
  owner, at most two small queued canary jobs per phase, 1 vCPU / 1 GiB worker
  target, and a 10-minute job deadline; no service-container workloads. Raise
  any limit only with new concrete authorization.
- [ ] Measure available host headroom and verify effective resource enforcement
  on the selected trusted environment before execution; the budget above is a
  target and does not establish current capacity.
- [x] The offline adoption profile selects SDK `v0.5.0` and pins Go `1.27.4`
  (the SDK minimum is Go `1.27.3`), with the byte-verified runner `2.338.0`
  ARM64 image. The archive, manifest and config
  digests are in the [runner checkpoint](g01-runner-release-checkpoint.md#2026-10-25-target-offer-archive-and-image-bytes);
  see the [adoption ledger](g01-sdk-v05-adoption.md) and PR #107 for SDK review
  and verification. The frozen v0.4 recovery packet (Go 1.26.9 wrapper and older
  Go 1.26.8 historical/specimen text) is not the current execution profile and
  must not be relabeled by replacing version strings.
- [ ] Approve and qualify the actual daemon/runtime, recheck support/security,
  and verify effective isolation and resource enforcement before execution.
  This checklist does not authorize a canary or live runner operation.
- [ ] Independent Luna max reviews the immutable live harness, authority
  checks, cleanup, fault barriers and sanitized telemetry. The offline fixture
  must not be pointed at GitHub by replacing its URL. The separate tagged driver
  and remaining worker steps require their own exact-commit review/approval.
- [ ] Maintainer authorizes the named scale-set/session creation, bounded JIT
  issuance, workflow dispatch, manager interruption, response suppression and
  owned cleanup operations below. Record authorization without secret values.

Use a dedicated experiment owner nonce and durable non-secret operation log.
Inventory existing runners read-only before/after; do not modify them. Record
only operation kind, relative time, attempt/session generation, anonymized stable
resource identifiers, response status/category, booleans and counts. Never write
HTTP bodies/URLs, auth headers, JIT values, environment dumps, full runner logs,
private names or personal paths into the public report. Suppression barriers must
operate inside the controller adapter after receipt of a response; do not use a
credential-recording HTTPS interception proxy.

The private `Event` journal is not a public report format. Convert independently
verified observations to `livecanary.PublicEvidenceObservation` and serialize
them only with `livecanary.MarshalPublicEvidence`. The serializer emits the
versioned allowlist, requires fixed phase/operation/category values, bounds time,
input size and counters, aliases resource IDs within the report, and reduces HTTP
status to its class. Their input fields are excluded from direct JSON output.
Rejected input returns a generic error without echoing values. This offline
serializer does not execute a canary or establish that an observation occurred.
The tagged `g01-live --sanitize-public-evidence` mode is the output boundary for
manually assembled, independently verified observations. It accepts one JSON
array from stdin, limits the input to 1 MiB, rejects unknown fields, trailing
documents, duplicate keys, case-folded field names, explicit null values and
mixed execution flags, caps nested JSON containers at 16 levels, then writes
only the serializer's allowlisted document.
Required fields must be present. The exact schema check avoids Go decoder
case-folding, duplicate-key overwrite and null-as-zero behavior. It does not
open the private journal, credentials or a network connection, and it does not
attest that the supplied observations occurred. Use it only after the
observations have been independently verified; sanitized output alone is not
canary evidence. Treat any nonzero command result as invalid output: a failed
or short stdout write returns nonzero but cannot retract bytes already accepted
by the output sink. Each input item can provide
`elapsed_ms`, `attempt`, `session_generation`, `phase`, `operation`, `outcome`,
`resources` (`kind` and private `id`), `http_status`, `succeeded`, and bounded
`counts`; private resource IDs are replaced by stable aliases in the output.

### Offline authority and build identity update — 2026-11-03

Local candidate source commit `7e87850e181e958cae21043ba47e1eae0b7cf1c3`
closes two additional offline admission gaps. Public broker selection now
requires PublicPolicy v3 plus a nonzero valid GroupPolicy v2; exported
`RunBroker` is an inert compatibility stub, and the legacy approved-broker and
host-discovery CLI routes are disabled. For the selected v3 reusable-callee
route, exact read-only installation-token permissions are used for repository,
runner-group and workflow preflight. A failed preflight cannot request the
management write token. After it succeeds, the broker repeats the final
reusable-callee GET, requests the write token, and repeats provider preflight
before handoff. A read-only token issued before a later rejection is not
revoked and can remain valid until expiry. No real GitHub token was requested
or issued; tests used synthetic API responses.

The `g01-live` build admission check now requires Go `1.27.3`, its exact command
import path, native `GOOS`/`GOARCH`, `CGO_ENABLED=1`, only the `g01_live` tag, a
clean lowercase 40-character VCS revision, and the unreplaced
`github.com/actions/scaleset v0.5.0` dependency. A clean build of the candidate
recorded those exact values, revision
`7e87850e181e958cae21043ba47e1eae0b7cf1c3`, and `vcs.modified=false`; the binary
was inspected but not run. Go 1.27.3 offline checks passed:
`go test ./... -count=1` and `go vet ./...` in `experiments/g02-auth`, plus
`go test -tags=g01_live ./... -count=1` and `go vet -tags=g01_live ./...` in
`experiments/g01-scaleset`. These tests use fixtures and do not establish live
GitHub, credential, Scale Set, runner or host behavior.

As checked on 2026-11-03, the upstream [actions/scaleset release page](https://github.com/actions/scaleset/releases)
marks `v0.5.0` as its latest release, and the candidate build uses its exact
module checksum. The pinned [v0.5.0 client source](https://github.com/actions/scaleset/blob/v0.5.0/client.go)
deletes a scale set by numeric ID and exposes no server-side version/ETag
precondition. Therefore the existing `ConditionalScaleSetDeleter` requirement
still has no supported implementation; cleanup remains quarantined and no
delete fallback is enabled. The canary remains unrun and unauthorized. Issue
#1 and Project #2 must stay In Progress pending the remaining live-readiness
evidence, concrete canary authorization, and a safe conditional cleanup path.

### Independent offline review triage — 2026-11-03

The exact-head Luna Max review at `f88f0c8d4eb3365f7d52d9267e59ec4801f778b2`
approved the offline/static v3 broker implementation and held live qualification.
Three P2 implementation gaps were fixed in subsequent local commits
`d5859f5093893fd7aa22a7d3a45a4f0e9ac6c3e1` and
`432f0ce6ecce886eed2857e2c189e22d1ecb9d87`: reject legacy controller policy
selection, repeat the final workflow-run read after write-token provider
preflight, and verify the pinned SDK checksum in both broker and child build
admission. The remaining token lifetime and non-atomic provider race are recorded
as live limitations; no live token, provider, runner, or host operation occurred.

At this premerge checkpoint, the issue remained OPEN and Project #2 remained In
progress. Conditional Scale Set cleanup, final-head review/quick check, trusted
runtime and custody evidence, and concrete separately authorized canary
execution were still gates. The offline tests do not satisfy any live acceptance
criterion.

### Post-merge reconciliation — 2026-11-03

PR #153 merged as `0b7741c045b1da55e50f758b3feaf179eb053cea` from reviewed head
`a82764feafcf1dd3f081a14074efb1efed655f05`. GitHub Codex reviewed that exact
head and reported no major issues; the hosted `Go checks` run passed for the
same SHA. The PR records the completed G01/G02 offline suites, vet checks, RED /
GREEN evidence, and exact clean Go 1.27.3 build metadata. The binary was inspected
but not executed.

This closes the PR #153 exact-head Codex review and hosted quick-check gates. It
does not close G01 or authorize execution: issue #1 remains OPEN and Project #2
remains In progress. The pinned v0.5.0 SDK has no server-side version/ETag
precondition for Scale Set deletion, so cleanup remains quarantined. Installation
tokens may remain valid until expiry after rejection, and the final provider read
is not atomic with handoff. Authenticated production provenance and trust-root
provisioning, broker-only execution and trusted credential custody, qualified
runtime isolation and resource enforcement, concrete separate canary
authorization, and sanitized live evidence remain open. No canary dispatch,
credential issuance, Scale Set, runner, Docker, or host-service action occurred
as part of PR #153. A separate historical macOS baseline execution is verified
in the next section; it does not qualify the current Linux ARM64 experiment.

### Canary policy recheck — 2026-11-03

An authenticated, read-only `gh` recheck now finds the dedicated runner group
limited to one selected private repository, with public repositories disabled,
workflow restrictions enabled for one immutable workflow reference, and zero
registered runners. This supersedes the 2026-11-01 observation that workflow
restriction was disabled. Private repository, workflow, and commit identities
are omitted from this public record. No group or repository setting changed.

The manual caller is on the private target's `main` branch and calls the
SHA-pinned reusable workflow. The called workflow is explicitly marked as a
local static proposal that needs separate review and authorization. Its job
guard requires `github.ref_protected == true`; the current `main` branch reports
`protected: false`, so dispatching from that ref would not run the canary job.
GitHub documents that a reusable workflow uses the caller's `github` context and
that `ref_protected` is true only when branch protections or rulesets are
configured ([contexts](https://docs.github.com/en/actions/reference/workflows-and-actions/contexts#github-context),
[reusable workflows](https://docs.github.com/en/actions/reference/workflows-and-actions/reusing-workflow-configurations#github-context)).
No workflow was dispatched during this recheck.

A read-only Actions history query independently found one completed
`workflow_dispatch` on 2026-09-16 with a successful result. Its only job ran on
a self-hosted macOS ARM64 runner in the selected group. This corroborates the older
baseline run noted above; it does not qualify the current Linux ARM64 workflow,
current runner configuration, or current runtime isolation. No run logs were
read, and no new dispatch occurred during this recheck.

The GitHub App installation's access to the selected private repository was not
independently verified in this recheck. No additional authentication scope was
requested or added. Branch protection, App installation selection, live harness
review, runtime/isolation/resource qualification, conditional cleanup, separate
canary authorization, and all live execution evidence remain open. This
configuration read does not authorize the experiment.

### Private branch-protection entitlement — 2026-11-03

Read-only `gh api orgs/1XP-AI` reports the organization plan as `free`, and the
canary repository's `main` branch reports `protected: false`. The branch
protection and repository-rulesets GET endpoints each return HTTP 403 with the
message that GitHub Pro or a public repository is required. The organization
rulesets endpoint returns HTTP 403 stating that GitHub Team is required. GitHub's
current documentation likewise lists protected branches and repository rulesets
for private repositories on Pro, Team, or Enterprise plans, and organization
rulesets on Team or Enterprise
([protected branches](https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-protected-branches),
[repository rulesets](https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-rulesets),
[organization rulesets](https://docs.github.com/en/organizations/managing-organization-settings/creating-rulesets-for-repositories-in-your-organization)).

The current private-repository plan therefore cannot provide the protection
required by the canary job's `github.ref_protected` guard. No plan, repository
visibility, branch, ruleset, or workflow setting changed. Making the repository
public is not an approved workaround. Even after a maintainer-authorized plan
and branch-policy change, the live canary still requires its separate concrete
execution authorization.

The current `gh auth status` scope list omits `read:user`; no scope was added.
The GitHub App installation's selected-repository access remains unverified.

### Broker read-token revocation offline follow-up — 2026-11-03

On base `8537b8ba93ced1cea995dbd4d0402b98ef85897b`, local implementation
commit `47182b560b57ae6e9340e013c4a964a71ba6715c` adds a single revocation of the
v3 broker's narrowly scoped read-only installation token after its provider
preflight attempt. The broker durably records the revocation intent before
`DELETE /installation/token`; only an empty `204` response is confirmed. An
ambiguous result is journaled and stops before the final workflow check and
management-token mint. The G01 separate-process fixture now covers the read and
write mint scopes and verifies one read-token revocation. The broker journal
fixture also rejects persistence of the synthetic read token.

The meaningful RED was
`go test -run '^TestBrokerExperimentV3StopsWhenReadOnlyTokenRevocationIsUncertain$' -count=1 .`
against the parent source. It failed because the synthetic revocation failure
still returned `controller_completed` after two mints and three workflow reads.
After the fix, the same case passes and the broker stops before the write
boundary. Go 1.27.3 results, with build/module caches and temporary build files
on the external worktree volume:

| Check | Result |
|---|---|
| G02 `go test -run '^TestBrokerExperimentV3StopsWhenReadOnlyTokenRevocationIsUncertain$' -count=1 .` | PASS |
| G02 `go test -run '^TestBrokerExperimentV3' -count=1 .` | PASS (5.798s) |
| G02 v3 suite rerun after the journal redaction assertion | PASS (5.344s) |
| G02 `go test -count=1 -timeout=120s ./...` | PASS (all packages; library 48.110s) |
| G02 `go test -race -run '^TestBrokerExperimentV3(ReadOnlyPreflightRejectsBeforeWriteMint|StopsWhenReadOnlyTokenRevocationIsUncertain|FinalGETFencesCalleeBeforeMintAndHandoff)$' -count=1 -timeout=60s .` | PASS (17.057s) |
| G02 `go test -race -count=1 -timeout=120s ./...` | PASS (all packages; library 120.491s) |
| G02 `go vet ./...` | PASS |
| G01 `go test -tags=g01_pair_fixture -run '^(TestControllerProcessHandoffActualBrokerSeparateProcess|TestControllerProcessHandoffV3ActualBrokerChild)$' -count=1 -timeout=120s ./livecanary` | PASS (3.001s) |
| `git diff --check` | PASS |
| `git diff --unified=0 | rg -n 'BEGIN (RSA|OPENSSH|EC|PRIVATE)|ghs_[A-Za-z0-9_]{20,}|github_pat_[A-Za-z0-9_]{20,}|/Users/|/private/var|/tmp/'` | No matches (rg exit 1) |

The initial G02 full-race attempt at a 45-second timeout expired while the
standalone compile test was running; the same full suite passed with a
120-second timeout. The first G01 process-fixture run exposed that its synthetic
server only modeled the previous single write-token flow; the fixture was
updated and both v1 and v3 process-handoff cases then passed.

This is synthetic offline evidence only. No real GitHub token was minted or revoked,
and no provider, runner, Scale Set, Docker or host operation occurred. An
uncertain read-token revocation may still leave that token valid until expiry;
the later management token is not automatically revoked. The provider-read to
handoff race, trust-root/custody, runtime/isolation, conditional deletion and
separately authorized live canary gates remain open. Issue #1 and Project #2
remain OPEN / In progress.

### Read-token rejection and journal uncertainty regression — 2026-11-03

The independent Luna Max exact-head review of PR #159 at
`d8f387fdc7e367ac65e23a3b449ee7202aff2163` identified two P1 findings: rejected read-token scope/expiry
responses discarded a usable
token before cleanup, and a token equal to the caller verification credential
could reach provider-state preflight and DELETE. It also identified a P2 gap:
a successful DELETE followed by failed revoked-record sync did not append an
uncertainty marker. Local regression tests reproduced the P1s. The correction
retains only a lexically valid, bounded read-token candidate for one journaled
revocation attempt, never preflights rejected issuance, records/skips a
caller-token collision before provider-state preflight, and appends terminal
uncertainty after a failed revoked-result sync. Verification on the corrected
source commit `4f3d84f52402f21ec5b1031a19af92aaeb60b424`, using Go 1.27.3
and Go caches on the external worktree volume:

| Check | Result |
|---|---|
| RED on the pre-fix tree: rejected scope/expiry cleanup and caller-token collision regressions | FAIL as expected |
| G02 focused test `go test -run 'TestBroker(ReadOnlyRevocationRecordsUncertainWhenRevokedSyncFails|ExperimentV3RevokesTokenFromRejectedReadIssuance|ExperimentV3DoesNotRevokeVerificationTokenCollision)$'` | PASS (1.777s) |
| G02 `go test -count=1 -timeout=120s ./...` | PASS (all packages; library 47.211s) |
| G02 `go vet ./...` | PASS |
| G01 `go test -tags=g01_pair_fixture -run '^(TestControllerProcessHandoffActualBrokerSeparateProcess|TestControllerProcessHandoffV3ActualBrokerChild)$' -count=1 -timeout=120s ./livecanary` | PASS (3.773s) |

No GitHub token, provider, runner, Scale Set or host operation was performed.
This offline correction does not change the selected SDK `v0.5.0` path or
close the still-unsupported conditional Scale Set deletion requirement; issue
#1 and Project #2 remain OPEN / In progress.

## Minimal execution phases

Run phases serially. Each phase begins by verifying that only its owned resources
exist and that no previous worker is busy/unknown. Bound each observation window
to ten minutes; timeout means unresolved/quarantine, not success or forced cleanup.

| Phase | Concrete intervention and observations | Required decision evidence |
|---|---|---|
| Baseline | Register the dedicated scale set/session. Launch one runner with worker-only JIT environment and execute a reviewed no-op job with a heartbeat and normal completion. Inspect allowlisted booleans for JIT variable absence in the job and expected private credential-file existence, without printing values. | Exact SDK/runner/runtime inputs, one-job execution, normal deregistration/process exit and no management secret inheritance. |
| Before ACK | On a new controlled job message, stop the listener at the barrier after poll receipt and before DELETE. Restart using the reviewed session recovery path. | Whether/how the unacknowledged message/request ID is redelivered, session owner/ID behavior, request cursor handling and aggregate demand. Do not assume the documented replay timing. |
| After ACK / continuation loss | Allow DELETE to return success, then stop before caller acquisition/lifecycle continuation. The v0.5 handler has already validated the durable poll/source records; it is not a legacy SDK callback. Resume with independent statistics/reference reads. | Whether aggregate demand converges, which request identities survive in the journal, whether availability redelivers, and what remains quarantined. Restored count alone is not complete recovery. |
| Acquisition ambiguity | Journal request IDs and intent. First stop before POST; separately allow POST success, suppress its result to the application, then restart. Observe GitHub state and owned workers without automatic retry. | Distinguish not-attempted from accepted/unknown. Any experiment repeating the same acquired request ID needs review of that exact step and may affect only the disposable no-op job. Establish reoffer/expiry/reacquisition behavior or keep it unresolved. |
| JIT ambiguity | Journal one stable worker identity. Stop before JIT POST; separately issue JIT once, suppress its result and stop before launch. Lookup the stable runner name/ID. No new worker identity or JIT retry. [Signed offline physical-boundary evidence](g01-jit-boundary.md) covers only the dedicated zero-work prelaunch probe. | Confirm live discoverability and metadata scope; show the unknown worker reservation remains held. Determine safe owned deregistration/reissue only after the original runner's inactive state is established. Workload/demand/drain evidence remains separate. No claim that the secret can be recovered. |
| Idle assignment during drain | Create one idle canary runner; hold one scale-set poll in flight, request local drain/zero capacity and dispatch one no-op job. Record whether the old poll acquires and whether the registered idle runner is assigned despite withdrawal. Never stop a worker based on an old idle observation. | Real ordering of withdrawal, acquisition and assignment. A fake server cannot supply this result. |
| Busy-safe deregistration | With the owned canary job running and emitting heartbeat, call the supported `RemoveRunner` once, while allowing the runner/process to continue normally. In a separate idle-to-assigned race, attempt deregistration of only that owned ID while the controlled job is offered. | A busy refusal must preserve heartbeat/job completion. If a successful deletion can race with assignment or affect running work, stop this phase, retain the evidence and reject that drain algorithm. This potentially disruptive disposable-job probe needs explicit authorization above. |
| Session replacement | Stop the session owner at an operation barrier, close/recreate only its own session through supported methods, start a new local generation with a reset cursor, independently reconcile. | Real replacement/lease conflict behavior, message identity scope, late response fencing, surviving demand and unknown reservations. Never delete another owner's session. |

A workflow that merely sleeps for a short fixed duration and records a harmless
completion marker is sufficient. It needs no repository secrets, deployment,
package publication or external side effects. The canary does not cancel or
automatically rerun jobs; any disposable job interrupted by a fault is reported
with its GitHub outcome and left for explicit maintainer handling.

## Exit evidence and cleanup

- [ ] Publish a sanitized timeline of each phase with actual results and
  unresolved observations, distinguishing server observations from inferred
  controller state. Attach immutable reviewed commit references.
- [ ] Record absent/held reservations and every owned runner/process/container
  ID using public aliases. No unexplained duplicate worker or orphan is allowed.
- [ ] Show initial manual-runner inventory remains unchanged.
- [ ] After any busy canary job completes, stop new admission and remove only
  individually verified owned runners, session, scale set and disposable worker
  resources. If activity or ownership is ambiguous, quarantine and request
  maintainer intervention. No broad process kill or Docker prune.
- [ ] Revoke/delete only temporary credentials belonging to this experiment
  according to the maintainer's authorization; preserve the existing App and
  unrelated installations.
- [ ] Independent Luna max reviews the sanitized results and the final recovery /
  drain decision. If acquisition, JIT ambiguity or safe drain remains unknown,
  keep G01 unresolved and dependent production implementation blocked.

Rollback is stopping further canary admission, waiting for owned busy work,
retaining uncertain resources for diagnosis and removing only verified disposable
resources. Existing manual runners remain the operational fallback. This plan
does not implement production providers or adopt the upstream demo's forced
busy-runner shutdown.

### Account-wide read-token revocation uncertainty fence — 2026-11-03

The Luna Max review of PR #159 identified a compound journal failure: GitHub
DELETE succeeds, then both the per-attempt `read_only_token_revoked` record and
its uncertainty record fail to sync. The per-attempt durable intent stopped the
same invocation, but an approved later `inspect` could open a new attempt and
mint a management token. A regression run against base `1ea35587f5df5fa6`
reproduced the gap: the later inspect returned `controller_completed` after two
token mints.

The correction adds a second intent/confirmation pair to the fixed account
admission ledger. It binds only phase plus attempt and journal device/inode,
contains no credential, and is synced before DELETE. Confirmation is written
only after the exact successful DELETE response and the per-attempt success
record are durable. Admission replay requires a unique start for the current
claim, no intervening event, and a matching confirmation. An unmatched start
refuses every later phase, including `inspect` and `cleanup`, before management
token issuance or child handoff. A visible confirmation is re-synced before the
next invocation may rely on it. The finite admission-ledger line bound now
includes this event pair for every allowed slot.

Verification on the corrected local candidate, with Go 1.27.3 and the
gh-runnerd Go cache, module cache and temporary directory on the external
worktree volume:

| Check | Result |
|---|---|
| RED at base `1ea3558`: double per-attempt sync failure followed by inspect | FAIL as expected; inspect completed after two token mints |
| Focused revocation, confirmed-history replay, inspect-fence and ledger-bound tests | PASS |
| G02 `go test -count=1 -timeout=120s ./...` | PASS (all packages; library 46.635s) |
| G02 `go vet ./...` | PASS |
| G02 focused `go test -race` for compound failure, confirmed-history replay and revocation-sync failure | PASS (4.635s) |
| `git diff --check` | PASS |

These are synthetic offline results; no real GitHub token was minted or
revoked, and no provider, runner, Scale Set, Docker or host operation occurred.
This closes the identified offline admission-fence gap. The read-to-handoff
race, management-token expiry/revocation, conditional Scale Set deletion,
trusted runtime and custody, production provenance, live readiness, and
separately authorized canary remain unresolved. Issue #1 and Project #2 remain
OPEN / In progress.

### Read-token issuance response-loss fence — 2026-11-03

The independent Luna Max review of PR #159 at `a35220b089d3a3bd79ab1575620892f138739a42`
identified a separate P1: the account admission ledger did not record the
read-token lifecycle until after a usable token response existed. If GitHub
accepted the POST but its response was lost, no token candidate was available
for DELETE and a later `inspect` could mint management authority over an
unresolved read-token issuance. The synthetic regression reproduced that
sequence: no account-level intent was present and the later inspect completed.

The local correction syncs `read_token_lifecycle_started` immediately before
the read-token HTTP request is dispatched. A lost response therefore leaves a
durable account-wide barrier. If a v3 attempt ends before the dispatch boundary,
it records `read_token_request_not_dispatched`, allowing safe later recovery.
An incomplete historical reusable-callee claim with neither lifecycle nor
no-dispatch evidence now fails closed. Correctly paired historical
`read_token_revocation_started` / `read_token_revocation_confirmed` records
remain valid. The finding has a causal regression for accepted-POST/response
loss, sync failure before request dispatch, no-dispatch recovery, legacy
incomplete claims and both current and historical confirmed-pair replay.

Local verification on the candidate based on `a35220b` used Go 1.27.3 and
external-volume Go caches:

| Check | Result |
|---|---|
| RED at `a35220b`: accepted read-token POST with lost response, then inspect | FAIL as expected; no account intent, inspect completed and minted again |
| Focused lifecycle, failure-boundary, replay and recovery tests | PASS (3.113s) |
| G02 `go test -race -count=1 -timeout=210s ./...` | PASS (all packages; library 129.994s) |
| G02 `go vet ./...` | PASS |
| `git diff --check` | PASS |

The source and docs are still a local candidate; fresh independent and
GitHub Codex review of its exact head and hosted PR quick checks remain pending.
GitHub issue, PR and Project metadata were read through `gh`; no provider
credential/token, runner, Scale Set, Docker or host operation was used. The
selected SDK path is unchanged. Production provenance and trust
roots, broker-only execution, management-token lifecycle, conditional Scale Set
deletion, trusted runtime/isolation/resource qualification, the authorized
Linux ARM64/JIT canary and sanitized live exit evidence remain open. Issue #1
stays OPEN and Project #2 stays In progress.


### Workflow-run provenance GET accounting fence — 2026-11-04

Issue #160 starts from the exact local base `a4d6f03b81cbc77f51bf9eb0d37fdf47d67c02f3`.
The initial authenticated workflow-run GET now has a two-record lifecycle in
the fixed account ledger, bound to the already-open per-attempt journal,
attempt/journal device+inode, controller-approval digest, source and exact run
identity. The per-attempt intent is durable first; the account start is synced
before dispatch; the account confirmation follows the validated GET and durable
per-attempt observation while the account lock remains held. Timeout, transport
failure, lost response, crash-visible start and confirmation failure remain
pending and block later replay before any installation-token mint. Only an
explicitly durable pre-dispatch outcome permits a later different recovery
slot; the consumed attempt and same phase are not automatically retried.

The causal fixture records the workflow GET itself in its ordered event stream,
including the synthetic lost-response and timeout cases, while its API fixture
rejects any installation-token mint before the workflow fence. A journal-boundary
failure records `workflow_provenance_get_not_dispatched` and permits a later
inspect; ambiguous GET outcomes leave `workflow_provenance_get_started` without
confirmation and block the inspect before any API call.

Historical local offline verification at exact candidate head
`6950a80639931e497b55e665049af4d4956eacdf` used the cached Go 1.27.3 toolchain
with external GOCACHE/GOMODCACHE/GOTMPDIR and downloads disabled:

The RED fixture files were applied to a clean archive of exact base
`a4d6f03b81cbc77f51bf9eb0d37fdf47d67c02f3`; no implementation files were
changed in that archive. The identical selector was rerun on a fresh archive
of the same base. Both runs showed no account workflow intent, then `inspect`
completed and minted twice.

| Check | Result |
|---|---|
| `go test -race -count=1 -timeout=120s -run '^TestBrokerExperimentV3LostWorkflowProvenanceResponseBlocksLaterInspect$' .` on exact base | FAIL as expected; `inspect` completed (`controller_completed`) and minted twice |
| Same RED command on a fresh archive of exact base | Same failure and behavior |
| Focused lost-response, timeout, no-dispatch and replay tests on candidate | PASS (4.573s) |
| G02 `go test -race -p=1 -count=1 -timeout=300s ./...` | PASS (all packages; library 138.676s) |
| G02 `go vet -p=1 ./...` | PASS |
| Provider/credential/workflow/runner/Scale Set/Docker/host/live-canary actions | Not run |

These are synthetic offline fixture results only. No provider credential or
installation token was minted, no workflow or runner was invoked, and no live
canary operation was attempted. At this historical `6950a80` candidate,
independent exact-head review and hosted quick checks were still pending; the
later PR #161 status is recorded below. All live authorization gates remain
unresolved.

### Historical workflow-provenance claim replay binding — 2026-11-04

Independent Luna Max review of PR #161 at exact head
`b9ca7c96c7881391a1cc9ed6f06b6a7848e9f1b4` found a P2 replay-binding gap:
historical reusable-callee claims required a confirmed workflow GET record to
exist, but did not require that record to match the claim's authority and
workflow identity. A test-only overlay on a clean archive of that exact source
reproduced the issue: after changing the historical event's attempt/journal,
approval digest and workflow identity while retaining the claim, `inspect`
completed and minted twice.

Commit `eefe8dfde5134b014b54ca45277640c6401c0395` fixes replay by matching the
claim to the confirmed record across slot, attempt and journal identities,
controller-approval digest, provenance source, workflow run ID, ref, SHA and
path. The exact-base RED was reproduced twice; the corrected focused race test
passed in 4.498s, the full G02 race suite passed all packages (root package
143.977s), and `go vet -p=1 ./...` passed. These checks were offline and used
the cached Go 1.27.3 toolchain with caches and temporary files configured on an
external volume.

The corrected code and initial regression test were pushed as PR head
`73c1299319441da6499dca55b79c237a3df5e4e2`; hosted Go checks passed and GitHub
Codex review completed on that exact SHA with no major findings. The subsequent
independent Luna Max review returned HOLD/P2: the regression changed several
binding fields together, lacked isolated slot/source cases and did not name a
matching-history positive control. The reviewer found the source comparisons
correct and reported no P0/P1 source defect. A follow-up test-only change now
mutates slot, attempt, journal, approval digest, source, run ID, ref, SHA and
path independently, checks each rejection before API calls or minting, and
includes a named matching-history replay control. On a clean archive of exact
prior head `b9ca7c96c7881391a1cc9ed6f06b6a7848e9f1b4` with only this test file
overlaid, the focused race test reproduced unsafe replay for each mismatched
field except slot (which already failed closed); the matching-history control
passed. The same focused race selector passes on the corrected local source,
covering all nine mismatch cases and the positive control in 7.673s.

The test refinement was committed and pushed in PR head
`f0b4e97d323a0dc637dfe6cff9c74fa62ca1d922`; hosted Go checks passed. At the
time of the independent Luna Max re-review, the exact-head Codex review was
still running. Luna Max confirmed the P2 binding-test gap was resolved and no
source P0/P1/P2 finding remained, but held overall because this section still
described the pushed candidate as local and pending. The historical `6950a80`
pending-review statements above are now explicitly labeled as such. At the time
this review result arrived, the documentation correction was committed locally
but not pushed; the follow-up PR head still required a hosted check
and fresh exact-head Codex/Luna Max reviews. No live GitHub provider,
credential, runner, Scale Set, Docker or host operation was performed. Issue
#160 and parent issue #1 remain OPEN / Project #2 In progress; all live canary
and production qualification gates remain unresolved.

### Workflow status, final handoff check, and management-token lifecycle — 2026-11-04

The current selected Scale Set path remains the released `github.com/actions/scaleset v0.5.0` at source `af394d86c0d5024225238b0209043c70193bcfe6`, with Go `1.27.3`, the high-level listener and independent reconciliation. See the current [ADR decision](../decisions/0002-scaleset-integration.md#decision) and [adoption ledger](g01-sdk-v05-adoption.md#current-status--2026-11-01). No production provider or Scale Set implementation was added.

At source candidate `1f4e25bd73d4cbf34dfc8d6b36a211a186060c56`, three additional broker gaps now have causal offline coverage:

- The workflow observer requires the exact run to remain `in_progress` in addition to the manual event, first attempt, repository identities, ref, SHA, path and pinned reusable callee. The v3 exact-key check also requires the `status` field. A new regression first failed because `queued`, `completed`, `cancelled`, unknown and missing status were accepted; those cases now refuse.
- The final reusable-callee GET now runs after bounded payload and binding-signature construction, then rechecks receipt expiry and local guards before recording `controller_handoff_started` and launching the child. A new event-order assertion first failed with the final GET before signing (`final_get=13`, `sign=14`); it now proves signing precedes the final GET and the launch follows it without another remote request. A mismatching final observation refuses before the durable handoff event.
- The management token now has an account-ledger lifecycle intent before POST dispatch. A known returned token gets one revocation attempt after child completion, or on earlier failure. Only `204` with an empty body plus durable journal and ledger confirmations closes the lifecycle. Ambiguous mint responses, caller-token collisions and uncertain deletion/confirmation remain fail-closed and can leave a token valid until expiry.

The exact-head Luna Max review of `51b167f65f600c8de48400c1e532e9a09976e02a` approved the offline code with no P0/P1 findings and identified one actionable P2 recovery case: when the management-token intent was durable but the attempt-journal request-start sync failed, the pre-request callback prevented HTTP dispatch while the account lifecycle remained pending. A new race-instrumented regression test reproduced this at the reviewed source: the next `inspect` failed before any token mint. The callback now records the known no-dispatch outcome to the account ledger; if that ledger write fails, the fail-stop barrier remains. The same review noted the “two” versus three-item count above; the count is corrected here. A fresh exact-head review is required for the corrected candidate.

Verification used Go `1.27.3`, with build/module caches and temporary files on the external worktree volume and module downloads disabled:

| Check | Result |
|---|---|
| Workflow status RED regression before source fix | FAIL as expected; all five invalid/missing status cases were accepted |
| Final GET ordering RED regression before source fix | FAIL as expected; final GET occurred before binding signing |
| Management request-journal failure RED regression before lifecycle fix | FAIL as expected; later inspect was blocked with zero management-token mints |
| G02 `go test -race -p=1 -count=1 -timeout=300s ./...` | PASS after the management lifecycle fix; library 167.251s and all command/handoff packages |
| G02 `go vet -p=1 ./...` | PASS |
| `gofmt` and `git diff --check` | PASS |

These checks use synthetic HTTP/subprocess fixtures only. They do not prove live GitHub status freshness or atomicity: a run may change after the final GET and during child execution, and the API supplies no conditional handoff primitive. An accepted management-token POST whose response is lost cannot be self-revoked without a token value; uncertain DELETE or ledger confirmation likewise retains a pending barrier. Server-side conditional Scale Set deletion, production workflow provenance/trust-root custody, broker-only execution, runtime/isolation/resource qualification, current canary repository protection and the separately authorized Linux ARM64/JIT run remain open. No live provider write, credential request, runner, Scale Set, Docker or host operation occurred. Issue #1 remains OPEN and Project #2 remains In progress.

### Post-merge evidence reconciliation — 2026-11-04

- PR #163 and PR #164 are merged. PR #164 merged as `853d176766db50c55bbf84575c429ed4924db835`; Public CI run [41720512574](https://github.com/1XP-AI/gh-runnerd/actions/runs/41720512574) completed successfully on that exact main SHA.
- The selected path remains Go `1.27.3`, `github.com/actions/scaleset v0.5.0`, the high-level listener and independent reconciliation. The current upstream latest release remains [v0.5.0](https://github.com/actions/scaleset/releases/tag/v0.5.0).
- Independent review rejected removing `github.ref_protected`: pinning the reusable callee does not bind or authorize the mutable caller. The guard remains. Private branch protection is unavailable under the current repository plan; no workflow or repository policy was changed. See the [caller-protection review record](https://github.com/1XP-AI/gh-runnerd/issues/1#issuecomment-6616630311).
- The live canary remains unrun. Issue #1 remains OPEN and Project #2 remains In progress. Outstanding gates include a supported caller-protection path, production provenance and trust-root authority, broker-only execution, conditional Scale Set cleanup, trusted runtime/isolation/resource qualification, and separate concrete authorization plus evidence for the Linux ARM64/JIT canary. No live provider, credential, runner, Scale Set, Docker or host operation was performed for this update.

### Exact-main offline and release recheck — 2026-11-13

Read-only GitHub and local repository checks confirmed both `main` refs at
`2a71461447bfea7acd61b5c82a38c9f380fb19b9`. The only change since source CI
commit `853d176766db50c55bbf84575c429ed4924db835` is documentation; the G01
experiment source is unchanged. The pinned path remains Go `1.27.3` and
`github.com/actions/scaleset v0.5.0`, using the high-level listener with
independent reconciliation. The official releases endpoint still reports
`v0.5.0` as latest (published 2026-10-23).

Offline verification on the exact current checkout used the local Go `1.27.3`
toolchain, disabled module downloads, read-only module manifests, and external
volume `GOCACHE`, `GOMODCACHE` and `GOTMPDIR`. The tagged fixture checks also
set `TMPDIR` to the external volume.

| Check | Result |
|---|---|
| G01 module: `go test -race -p=1 -count=1 -timeout=300s ./...` | PASS: root, `livecanary` and `liveworker` packages |
| G01 module: `go vet -p=1 ./...` | PASS |
| G01 tagged gate: `go test -race -p=1 -count=1 -timeout=180s -tags='g01_live g01_pair_fixture' -run '^TestTaggedControllerExecutionRequiresBrokerProvenanceBeforeInput$' ./cmd/g01-live` | PASS: refused before controller input was read |
| G02 module: `go test -race -p=1 -count=1 -timeout=180s -tags=g01_pair_fixture ./cmd/g01-broker` | PASS: loopback broker fixture |
| Public CI run [41720512574](https://github.com/1XP-AI/gh-runnerd/actions/runs/41720512574) | PASS on unchanged source SHA `853d176766db50c55bbf84575c429ed4924db835` |

This recheck found no additional failure in the exercised offline boundaries.
It does not establish atomic workflow handoff, production provenance or
trust-root custody, broker-only authority, server-side conditional deletion,
trusted runtime/isolation/resource qualification, or live canary behavior.
The v0.5.0 adapter still lacks conditional Scale Set deletion, so cleanup
remains quarantined. Issue #1 remains OPEN and Project #2 remains In progress
until the external acceptance gates and separately authorized Linux ARM64/JIT
canary are satisfied. No live GitHub write, provider request, credential,
runner, Scale Set, Docker or host operation was performed for this recheck.

### Process-fixture oracle strengthening — 2026-11-13

Starting from local branch head `6341ad223da4f8d240445a4a891f123e2fea0153`,
the tagged separate-process fixtures had four oracle gaps: they accepted any
nonempty App JWT signature, recorded only request method and path, rewrote
workflow identity from mutable approval state on each GET, and checked attempt
and account-admission journals only after the process had finished. Four new
regressions reproduced these gaps before the fixture changes: a forged RS256
signature was accepted, query parameters were omitted, changing run identity
made a second GET route unexpectedly, and a token POST was counted with no
account-ledger intent.

The offline fixture now verifies RS256 using the public key paired with the
synthetic broker key; snapshots run ID, SHA and reusable-workflow pin on first
observation; and checks the exact attempt and journal inode identities plus
the matching read/management lifecycle-start event inside the HTTP dispatch
before counting a token POST. Its safe request trace now captures full request
URI, selected non-secret headers, authorization class, and body length/SHA-256.
It does not retain authorization values or request bodies. The two expected
HTTP client header profiles are asserted separately.

| Check | Result |
|---|---|
| Forged-signature, stable-workflow, query-capture and missing-ledger RED regressions | FAIL as expected before fixture fixes |
| Admission-intent guard regression: missing record, wrong lifecycle, mismatched attempt inode and mismatched journal inode (`go test -race -p=1 -count=1 -tags=g01_pair_fixture -run '^TestProcessBrokerHTTPRequiresAdmissionIntentBeforeMint$' ./livecanary`) | PASS: all four returned errors before fake route handling; mint, call and trace counts remained zero |
| Focused G01 process-broker and v3 child tests with `-race` | PASS |
| Current-source controller/broker TEST helper preparation | PASS; helper artifacts were placed on an external work volume |
| Actual command group-policy success, organization-only and both rejection cases with `-race` | PASS |
| Actual acquire-loss command qualification with `-race` | PASS |
| G02 broker command: `go test -race -p=1 -count=1 -timeout=180s -tags=g01_pair_fixture ./cmd/g01-broker` | PASS |
| G01 tagged fixture: `go vet -p=1 -tags='g01_live g01_pair_fixture' ./livecanary` | PASS |
| `git diff --check` | PASS |

These remain synthetic offline proofs. They do not establish live GitHub
workflow stability, Scale Set cleanup, or runner execution. Issue #1 remains
OPEN and Project #2 remains In progress; no live provider, runner, credential,
Docker or host operation was performed.

### Post-merge Public CI G01-core correction — 2026-11-13

Public CI [run 43399911927](https://github.com/1XP-AI/gh-runnerd/actions/runs/43399911927)
completed on merge SHA `4b9b7be9179224f02a87c555d1743ced6652f11a`. G01 core
failed in `TestControllerProcessHandoffV3ActualBrokerChild` for the
`selected-callee`, `changed-callee`, and `forged-receipt` cases; the other eight
jobs passed. The failed trace showed G02's explicit User-Agent and an unset
Accept-Encoding on `/app`, while the fixture incorrectly required `gzip`.
This was a fixture-oracle mismatch: `github.go` sets User-Agent but does not
set Accept-Encoding, and the synthetic RoundTripper records the client request
headers rather than final wire-level transport behavior.

| Check | Result |
|---|---|
| Public CI `TestControllerProcessHandoffV3ActualBrokerChild` | FAIL before fixture correction; three cases rejected the unset Accept-Encoding |
| Go 1.27.3 `go test -race -p=1 -count=1 -tags=g01_pair_fixture -run '^TestControllerProcessHandoffV3ActualBrokerChild$' ./livecanary` | FAIL before correction with the same three cases; PASS after correcting the expected unset header |
| Remaining Public CI jobs on merge SHA `4b9b7be` | PASS (8 jobs); aggregate Go check failed due to G01 core |

Local build/module caches and temporary files remained on an external work volume.
The correction changes only the tagged fixture header expectation. A fresh
fix PR and its exact-head review/CI are still required; no production behavior
or live canary is changed by this correction.

### G01-core capture-boundary follow-up — 2026-11-13

Public CI [run 43403108575](https://github.com/1XP-AI/gh-runnerd/actions/runs/43403108575)
completed on merge SHA `227d6f5c9efbda9a09f764af23c03bdd5872dcf0`. G01 core
failed in `TestExperimentalActualCommandBrokerReceiver`: its actual child
command sends requests through Go's `net/http` transport to an HTTPS test
server, where the transport-added `Accept-Encoding: gzip` is visible. The
previous fixture correction expected the unset client value at this server
boundary. Direct synthetic RoundTripper fixtures still correctly observe an
empty value. The assertion now takes the expected value for its capture
boundary; production code is unchanged.

| Check | Result |
|---|---|
| Public CI G01 core | FAIL before this follow-up; 12 actual-command subcases failed on the same `/app` header mismatch |
| Local actual-command `group-policy` subcase with the pre-fix assertion | FAIL as expected with `AcceptEncoding:gzip` |
| Local `TestExperimentalActualCommandBrokerReceiver` with `-race` after the boundary-specific assertion | PASS |
| Local `TestControllerProcessHandoffV3ActualBrokerChild` with `-race` | PASS; direct RoundTripper still expects an unset header |
| Other Public CI matrix jobs on `227d6f5` | PASS (8 jobs); aggregate Go check failed because G01 core failed |

The focused local checks used Go `1.27.3`, disabled module downloads, and kept
Go caches, test helper binaries and temporary files on an external volume.
This does not establish live provider behavior or canary execution. Issue #1
remains OPEN and Project #2 remains In progress.

### Post-merge capture-boundary integration confirmation — 2026-11-13

PR [#168](https://github.com/1XP-AI/gh-runnerd/pull/168) merged its reviewed
head `8c148191823bd1a6c3d257493d81efc99265c482` as `3bfc366b3bcafcc3f10430ee506a5ce95071f3ee`.
The independent Luna review approved the capture-boundary contract, GitHub
Codex completed review on the exact head with no major issues, and the hosted
PR Go check passed at [run 43406606728](https://github.com/1XP-AI/gh-runnerd/actions/runs/43406606728).

Post-merge [Public CI run 43406858323](https://github.com/1XP-AI/gh-runnerd/actions/runs/43406858323)
completed successfully on the merge SHA. All ten jobs passed, including G01
core and JIT, G02, R1 credentials, root normal/race core and fixture partitions,
and vulnerability checks. This confirms the fixture correction against the
complete hosted matrix and resolves the G01-core regression recorded above.

This is hosted integration evidence only. It does not satisfy authenticated
production provenance/trust-root authority, broker-only execution, conditional
Scale Set cleanup, trusted runtime/isolation/resource qualification, protected
canary configuration, or the separately authorized Linux ARM64/JIT canary.
Issue #1 remains OPEN and Project #2 remains In progress. This Public CI run
did not execute the separately authorized live canary.

### Read-only canary policy recheck — 2026-11-13

An additional `gh api` read-only check found that the private, non-archived
target's default `main` branch reports `protected: false`. Branch-protection and
repository-ruleset reads are unavailable under the repository's current plan;
the API returns the upgrade-to-GitHub-Pro response. No caller-protection policy
was changed, so the checked-in protected-ref predicate remains unsatisfied.

The dedicated organization runner group currently reports selected-repository
visibility, public repositories disabled, and workflow restriction enabled.
Its selected-repository inventory contains exactly one repository, the canary
target, and its runner inventory is empty. The group response's
`selected_workflows` field contains exactly one entry matching the current
caller's full-SHA reusable-callee pin; the caller workflow itself is not the
selected entry. This matches GitHub's documented [runner-group response
shape](https://docs.github.com/en/rest/actions/self-hosted-runner-groups#get-a-self-hosted-runner-group-for-an-organization).
The group reports that its workflow restriction is not read-only. Exact callee
selection is therefore verified, but it does not bind the mutable caller; the
unprotected `main` ref still fails the callee's `github.ref_protected` guard.
The private target's Actions-environment inventory returned 404, so this check
does not establish that an environment is configured or absent.

The current Linux ARM64 canary-runner workflow's run inventory is empty. No
workflow, repository policy, runner group, App installation, runner, Scale Set
or credential was changed, and no workflow was dispatched. Protected-caller
authorization, live job-admission and runner behavior, authenticated production
provenance and trust-root custody, broker-only execution, conditional cleanup,
trusted runtime/isolation/resource qualification, and the separately authorized
live canary remain unresolved. Issue #1 remains OPEN and Project #2 remains In
progress.

### Historical private-target entitlement and runner check — 2026-11-13

Fresh read-only `gh` checks confirmed the historical organization was on the
Free plan and the prepared target remained private. Its `main` branch was
unprotected at the then-current private commit; repository identifiers and
commit SHA are omitted here. Reading branch protection returned HTTP 403 with
“Upgrade to GitHub Pro or make this repository public.” Reading organization
rulesets separately returned HTTP 403 with “Upgrade to GitHub Team to enable
this feature.” The target was not made public and no plan or policy was
changed. An eligible private caller-protection path still needed to be
established.

The historical runner group allowed only selected repositories, disabled
public repositories, and restricted use to an exact reusable-callee full-SHA
pin; the group and pin identifiers are omitted. Its runner inventory and
canary-workflow run inventory were empty. After a paired ARM64 Linux VM reboot,
the existing manually installed general runner was online and idle, but was
not in the canary group. No service start was needed.

No workflow was dispatched and no runner, Scale Set, App, credential, host
service, repository policy, or organization plan was changed. A supported
private caller-protection path, App inclusion, production provenance and
trust-root custody, broker-only execution, conditional cleanup, trusted
runtime/isolation/resource qualification, and separate concrete authorization
for the Linux ARM64/JIT canary remain open. Issue #1 stays OPEN and Project #2
stays In progress.

### User declined plan upgrade; alternate-organization preflight — 2026-11-15

The user declined upgrading the historical organization to Team. No billing
page was opened, no plan change was submitted, and no charge was made.

A read-only `gh` survey found that a separate organization already had a Team
plan. One private demonstration repository had a protected `main` branch, but
was not a ready canary target: the organization exposed only the `Default`
runner group, with visibility `all`, no workflow restriction, and two existing
runners. No installation matching the prior App was found there. Reusing that
repository or group would require new authorization and isolated setup.

No repository was switched or created; no runner group, App installation,
runner, credential, host service, workflow or policy was changed, and no
canary was dispatched. A separate-organization route would require an explicitly approved
dedicated private canary target, selected-repository/workflow runner group,
dedicated runner and App access. Live execution still requires its own
concrete authorization. Issue #1 remains OPEN and Project #2 remains In
progress.

### Private canary target prepared — 2026-11-15

After explicit user approval, a separate private organization target was
prepared without changing the existing plan or App installation:

- Created a private repository; its name, ID and initial commit SHA are omitted
  from this public record. Its only commit is a fail-closed README; it has no
  workflow or source code.
- Created a dedicated organization runner group with selected-repository
  visibility bound only to this target, public repositories disabled, and
  workflow restriction enabled. At this setup snapshot, the selected-workflow
  list was recorded as empty and runner inventory was zero; this dated
  observation does not establish current allowlist membership. See the current
  recheck below.
- Read-only ruleset inspection found an inherited active organization ruleset
  for the default branch. Its private name and ID are omitted. It requires pull
  requests and one approval, enables CODEOWNERS and Copilot review requirements,
  and prevents branch deletion and force-push. No repository-specific ruleset
  was created. Read-after-create for `main` reported `protected: true` under the
  inherited ruleset. No workflow has run, so the runtime
  `github.ref_protected` value has not been observed.
- The existing App installation was offered only its owning organization and
  was left unchanged. A separate private organization App was created with only
  `organization_self_hosted_runners: write`; its name and installation IDs are
  omitted. It has no repository permissions, webhook, or subscribed events; no
  private key was generated.
- No repository-specific branch ruleset, runner, credential, host service,
  workflow or Scale Set was created or changed. No canary was dispatched. Issue
  #1 remains OPEN and Project #2 remains In progress.

This prepares the repository, protected default branch, group and App
registration only. The immutable workflow has not been installed or pinned.
Live qualification still needs dedicated trusted runtime/isolation/resource
evidence, App key custody and broker-only authorization, authenticated
production provenance/trust roots, conditional cleanup, and separate concrete
authorization for the Linux ARM64/JIT canary.

### Canary execution-host preflight — 2026-11-15

Read-only preflight of the paired `office-mini` runtime found:

- The Lima `ci-linux` VM is running with 12 GiB memory and 80 GiB disk. Its
  guest reports Linux `7.0.0-42-generic` on `aarch64`.
- The existing manually installed general runner service is active, and its
  runner is online and idle. It is not in the new private canary group; that
  group's runner inventory remains empty.
- The private target repository still has no Actions workflow or workflow run.
  The group remains restricted to the selected repository and workflows.

This confirms an available ARM64 Linux VM but does not qualify it as a dedicated
controller or trusted canary worker. The existing runner and VM service were
left untouched. No new runner, Scale Set, workflow, App private
key, host service, or canary execution was created.

### Shared toolchain patch refresh — 2026-11-24

The shared Go pin and exact controller/worker/broker build admission now use
Go 1.27.4. The SDK v0.5.0 selection remains pinned to source
`af394d86c0d5024225238b0209043c70193bcfe6`; complete offline verification and
the precise `make check`/`make vuln` outcomes are recorded in the [adoption
ledger](g01-sdk-v05-adoption.md#shared-toolchain-patch-refresh--2026-11-24).
This is local offline evidence only. No canary workflow was dispatched; no
runner, credential, Scale Set or host service was used or changed, and no
GitHub write operation occurred. Issue #1 remains OPEN and Project #2 remains
In progress; all live gates remain unresolved.

### Private target runner-group recheck — 2026-11-25

Read-only `gh` rechecks found:

- The dedicated runner group still has selected-repository visibility,
  selects only the private target, disables public repositories, and has
  `restricted_to_workflows: true`. The selected-workflows
  URL is `null`, and the previously queried guessed workflow-list subresource
  returns 404. Therefore the exact workflow allowlist was unverified at that
  time; neither
  an empty list nor the expected pinned callee is established. The v2 policy
  continues to fail closed unless it observes restriction enabled and exactly
  one workflow equal to the approved path
  ([G01 preflight](../../experiments/g01-scaleset/livecanary/sdk.go#L194-L207),
  [v2 predicate](../../experiments/g02-auth/handoff/group_policy.go#L44-L50)).
- The selected group has zero runners. The active workflows are a reusable
  callee and the dynamic Copilot reviewer; the two recorded runs are dynamic
  Copilot reviews, with no canary run.
- No runner-group setting, workflow, runner, credential, host service, or
  Scale Set was changed, and no workflow was dispatched.

The earlier checked group workflow evidence belongs to a different
organization and must not be reused as proof for this target. The current workflow
allowlist, protected caller identity, trusted runtime, provenance/trust roots,
App key custody, conditional cleanup and explicit canary authorization remain
open. Issue #1 remains OPEN and Project #2 remains In progress.

### Private target callee workflow source audit — 2026-11-25

Read-only `gh` inspection found the private target's `main` branch is protected.
The active workflow list contains its reusable callee and the dynamic Copilot
reviewer; no active manual caller is listed. The callee is `workflow_call` only
with `permissions: {}`. In the caller-associated GitHub context, its job
condition requires the exact target repository, a `workflow_dispatch` event, a
protected ref, the configured caller workflow on `refs/heads/main`, and a
nonempty caller-SHA configuration variable equal to `github.workflow_sha`. The
repository-scoped variable lookup returned 404, and name-only organization and
repository variable listings found no matching caller-SHA variable. The
expected caller workflow content lookup also returned 404. The callee declares
no environment. GitHub documents that an unset Actions `vars` value is an
empty string; if invoked with the observed configuration, this condition would
reject the job before it runs ([GitHub context documentation](https://docs.github.com/en/actions/reference/workflows-and-actions/contexts#vars-context)).
No run has evaluated the condition.

The local inactive [canary template](../../experiments/g01-canary-assets/canary.yml.template)
defines a `workflow_dispatch` caller that invokes the local reusable callee. It
is not installed in the private target and therefore does not establish an
active caller. No active manual caller was listed, and a GET for the expected
caller path returned 404.

The job routes to a restricted runner group with its configured nonce label and
a 10-minute timeout. Its steps check Linux/ARM64/non-root and absence of named
environment variables, then print fixed baseline and heartbeat lines for 60
seconds. This does not exercise the controller or SDK, create a Scale Set,
issue JIT, test fault outcomes, or perform owned cleanup. It produces fixed
stdout, not a sanitized record of controller/runtime observations. Comparing
the caller SHA with a mutable configuration variable does not create an
immutable caller binding; the named environment checks do not prove full
credential noninheritance, isolation, or resource enforcement.

An independent read-only `gpt-5.6-luna/max` review of the exact source returned
**STATIC CONTRACT HOLD / LIVE NO-GO**. It found a P1 caller-trust gap: the
caller ref is limited to protected `main`, but its SHA is compared with a
mutable configuration variable rather than an immutable reviewed binding.
Runner group and nonce-label selection are routing only; the exact workflow
allowlist is unverified and the group has zero runners. Empty workflow
permissions and named environment checks do not establish the absence of other
GitHub/runtime/OIDC/cloud/file/host credentials or worker isolation.

This source is a static proposal, not a complete live harness. Private target,
workflow, group, full SHA, and nonce identifiers are omitted from this public
record. No target workflow or setting, runner, credential, Scale Set, or host
service was changed. No workflow was dispatched. Issue #1 is OPEN and Project
#2 In progress at the time of the latest read-only status check.

### Private target workflow trust and runner-group recheck — 2026-11-30

Read-only `gh` checks on the correct private target supersede the 2026-11-25
statement that the current selected-workflow list was unverified:

- `GET /orgs/{org}/actions/runner-groups/{group_id}` reports
  `restricted_to_workflows: true` and `selected_workflows: []`. The group is
  selected-repository-only, selects just the private target, disallows public
  repositories, and has zero runners. The previously queried `/workflows`
  subresource returns 404; it is not the workflow-list endpoint. The group
  object directly establishes that the current allowlist is empty, so G01 v2
  `GroupPolicy` rejects it because it requires exactly one full-SHA reusable
  callee entry.
- The repository has no Actions variables and no manual caller on `main`. Its
  only repository workflow is the reusable callee; recorded Actions runs are
  dynamic Copilot reviews, not canary runs. The active organization ruleset for
  the default branch requires a PR, one approval, CODEOWNERS review and Copilot
  code review. No repo setting, runner-group setting, installation, key,
  runner, credential, host service, Scale Set or workflow dispatch was changed.
- A candidate private-target PR removes the mutable caller-SHA variable check
  from the reusable callee but does not add a dispatch caller. The caller was
  removed after an independent Luna Max review found that it was manually
  runnable without a protected approval gate, used a local unpinned callee
  reference, and lacked run serialization. The candidate is not merged; the
  group allowlist stays empty and no caller is active.
- A future caller must be a separate reviewed change that references the
  merged callee by a fully qualified same-repository path and full SHA. The
  runner-group allowlist and independent G01 v2 `GroupPolicy` must match that
  exact callee path and SHA. No protected execution approval environment is
  configured, so the caller remains out of this preparation change.
- GitHub's Lite review of the earlier caller-bearing head found no inline code
  issues but required human confirmation of the external runner-group and
  broker policy. The current callee-only head needs a fresh exact-head review;
  no canary workflow was dispatched.
- A later Lite review of the public caller template found that manual dispatch
  was not bound to protected `main`. The updated template now checks the
  protected ref, `refs/heads/main`, and exact rendered caller path before it
  invokes the full-SHA callee. The separate protected execution approval gate
  remains unavailable, so the template stays inactive pending fresh review.

The proposed workflow only checks a Linux ARM64 non-root worker and emits a
60-second heartbeat; it does not execute the G01 controller/SDK, create a Scale
Set, issue JIT, or exercise recovery or cleanup. A later reviewed group pin is
preparation only. App key custody, authenticated production provenance and
trust roots, a qualified dedicated runtime, isolation/resource limits,
conditional cleanup, and the exact live run plan remain open. Issue #1 stays
OPEN and Project #2 stays In progress.

### Private reusable callee merge reconciliation — 2026-12-01

This entry supersedes only the 2026-11-30 statements that the callee-only
candidate was not yet merged or still needed its first post-merge source audit.
The caller, runner-group, provenance, runtime, cleanup, and live-execution gates
remain unresolved.

Fresh read-only `gh` checks on the private target report PR #3 merged from exact
head `363fd9403019ea68d4bf066e3438005423f54d20` as
`3b6cbbdf774d095ba5bb1e95842b2c2722869cdc`; `main` is protected and the merged
callee blob is `4ff0d31527184081c928af22756de119f7ce4d5e`. The one-file diff adds
fixed dispatch-actor, first-run, first-attempt, protected-ref and `main` checks
to the existing reusable job. This is static workflow gating only; no execution
has established that the observed dispatch actor is the intended App identity.

The current workflow tree contains only `.github/workflows/canary-runner.yml`;
there is still no installed manual caller. The dedicated runner group remains
restricted to selected workflows with an empty selection, disallows public
repositories, and has zero runners. The Actions run inventory contains only
four earlier dynamic Copilot-review runs and no canary run. Codex reviewed the
exact PR head and reported no findings. Copilot review failed because the
requesting account had insufficient quota; the user explicitly authorized the
merge, which used the repository's permitted administrator bypass. No required
status checks were reported.

No caller, repository or runner-group setting, credential, runner, Scale Set,
host service, or workflow dispatch was added or changed. The merge does not
prove App-actor provenance, caller approval, runtime isolation, resource limits,
or recovery/drain behavior. Issue #1 remains OPEN and Project #2 remains In
progress.

### Independent post-merge callee review — 2026-12-01

An independent `gpt-5.6-luna/max` review of the exact merged callee returned
**HOLD for the static contract / NO-GO for live execution**. It confirmed the
job checks the target repository, `workflow_dispatch`, protected `main`, and a
caller workflow path/ref, but found these remaining proof gaps:

- The fixed `github.actor_id` is not independently bound to the intended App
  installation or a broker-issued run authorization. The workflow has no
  App/install identity or signed receipt to validate.
- `github.workflow_ref` binds a path and branch, not an immutable caller SHA.
  The private target tree still has no caller; therefore no active caller pins
  the callee to its reviewed full SHA.
- Requiring `run_number == 1` and `run_attempt == 1` is a one-shot filter, not
  durable authorization. An early first dispatch can consume the only allowed
  run, while a rerun is rejected.

The reviewer also re-read target policy: `main` is protected, the group
allowlist is empty with zero runners, and the only listed environment has no
protection rules. No manual caller or canary run exists. This supersedes the
Codex-only static approval above; it does not alter the merge record.

The offline next step is a reviewed caller candidate that pins the merged
callee SHA and waits on an explicitly protected approval environment, plus a
broker-verifiable binding for the actual dispatch identity and run. A YAML
reference to an environment is not evidence that the environment is protected.
Any environment/group configuration, workflow dispatch, and controller/Scale
Set/JIT/recovery/cleanup execution remain separate live gates requiring
concrete authorization. No target setting or workflow was changed.

### Inactive caller approval-gate template update — 2026-12-01

The public inactive caller template now places a minimal `approval` job on a
named environment before the reusable callee job; the callee job has
`needs: approval` and still uses a full-SHA placeholder. The approval job has no
repository permissions, checkout, secrets, or external action. This is only a
local template change: the private target still has no caller, and its named
approval environment is not configured.

GitHub documents that referencing a nonexistent environment creates it without
protection rules, so the template is unsafe to install until a required-reviewer
environment is preconfigured and independently checked. This is also subject to
private-repository plan support. The existing `copilot` environment has no
protection rules and is not used as the approval gate.

TDD evidence: `TestG01CanaryCallerWaitsForProtectedEnvironmentBeforePinnedCallee`
failed before the template change because no approval job existed. After the
change, the focused `scripts` tests passed with Go 1.27.4 and module proxy and
checksum lookup disabled (package 0.433s); `actionlint
experiments/g01-canary-assets/canary.yml.template` also passed. Build and module
caches were on the external worktree volume. These checks validate the local
template contract only; they do not configure the private environment or clear
the callee's actor/App binding and one-shot run-filter findings. No workflow was
installed or dispatched.

### Offline workflow actor binding — 2026-12-01

The G01 approval now requires a positive `workflow_actor_id` whenever it names
a workflow run. The REST run observer requires an `actor.id` and compares it to
that value. The controller approval carries the same field; G02 rejects a
missing expected actor before provenance issuance, derives the observer grant
from the controller approval whose exact digest is bound into the signed
receipt, and matches the observed `actor.id` before signing. The GitHub REST
workflow-run response documents both `actor` and `triggering_actor`; G01
matches the documented `actor.id` field and still rejects any run attempt
other than 1.

TDD red evidence: G01 `TestVerifyRunRequiresExactApprovedActor` failed because
mismatched, missing and zero actor IDs were accepted. G02
`TestWorkflowObserverRequiresExactRunAndPrivateNumericIdentities` failed for a
mismatched and missing actor, and `TestControllerApprovalBindsActorToWorkflowRun`
failed because the controller approval accepted a run without an actor and an
actor without a run. Both approval tests also exposed that a negative run ID
could pass as if no run were named. After the fix, Go 1.27.4 fixture-tagged
focused checks passed:

```sh
go test -tags=g01_pair_fixture -run '^(TestVerifyRunRequiresExactApprovedActor|TestApprovalRequiresActorForWorkflowRun|TestControllerHandoffObservedAdapterCreatesOnce|TestControllerHandoffObservedProducerRejectsIndependentMismatches|TestControllerProcessHandoffV3ActualBrokerChild)$' -count=1 ./livecanary
go test -tags=g01_pair_fixture -run '^(TestControllerApprovalBindsActorToWorkflowRun|TestWorkflowObserverRequiresExactRunAndPrivateNumericIdentities|TestWorkflowObserverRejectsUntrustedResponses|TestWorkflowProvenanceSignsObservedExactGrant|TestFinalReusableWorkflowVerification|TestBrokerWorkflowRunReconciliationRequiresApprovedActor|TestBrokerOfflineReusableCalleeReceiptReachesHandoff|TestBrokerWorkflowVerificationUsesHeadBranchForAttestedBranchRef|TestBrokerControllerApprovalShapeMatchesAuthorityAndSource|TestBrokerControllerApprovalStableMultiPhaseAuthorityAcrossSuccessivePhases|TestBrokerGroupApprovalRequiresReusableCalleeBinding|TestBrokerExperimentRejectsLegacyZeroGroupPolicy|TestJITBoundaryBrokerFinitePhaseAndVerification|TestSessionReplacementBrokerRequiresOriginalPhaseAndVerification|TestBrokerAdmissionRejectsDuplicateProvenanceNonceBeforeAppend|TestBrokerPairedAdmissionAcceptsHistoricalControllerClaim|TestBrokerAllFiniteSlotsUseSameControllerAuthority|TestBrokerHandoffPostMintGuardAndPermanentAttempt)$' -count=1 .
go test -tags=g01_pair_fixture -run '^(TestPairedBrokerRealEntrypointUsesPairedPreparationClosure|TestPairedBrokerChainsRealControllerCreatePreparationAndTerminal)$' -count=1 .
```

The first passed in 4.270s and the second in 5.535s with module proxy and
checksum lookup disabled; the third process-fixture selection passed in
2.703s. Go build and module caches remained under the external worktree volume.
A wider fixture-tagged package run was interrupted before producing a result
and is not counted. No live GitHub request, workflow, credential, runner or
Scale Set operation was made.

Independent exact-head review of `2085b550303e481b45cecc55251756de1129eb50`
found a candidate-validation failure in the organization-only preflight test:
its workflow-run fixture omitted the now-required actor. The test response was
updated to include the approved actor ID; the focused
`TestOrganizationOnlyPreflightRequiresCompletePrivateGroupPolicy` check then
passed in 0.389s with Go 1.27.4 and network module/checksum lookup disabled.
This changes only the fixture, not production behavior; the corrected candidate
still requires exact-head review.

This closes only the offline expected-actor comparison. It does not prove that
the approved actor is the intended GitHub App/installation, establish caller
commit immutability, replace the callee's first-run filter with durable run
authorization, or resolve the protected-environment, trust-root custody,
broker-only execution, conditional cleanup and trusted-runtime gates. Issue #1
remains OPEN and Project #2 remains In progress.

### REST workflow-run identity normalization — 2026-12-01

The exact-head independent review of `263180ed5582ac2e9d5bff2205c3601b36c56e23`
returned **HOLD**. It confirmed a G01 P1: the REST observer compared the
documented `path` value to the bare workflow filename and did not bind the
selected branch or require an active run. GitHub's `Get a workflow run`
response example includes `path: .github/workflows/build.yml@main`,
`head_branch`, and `status`; the `workflow_dispatch` documentation says a
dispatch targets a selected branch or tag while the workflow must exist on the
default branch. The workflow-definition ref suffix and selected run branch are
therefore checked as separate facts. [REST response](https://docs.github.com/en/rest/actions/workflow-runs?apiVersion=2022-11-28),
[workflow_dispatch](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows#workflow_dispatch).

The G01 approval now requires a branch ref for a named run; the REST observer
checks the exact workflow file plus a valid `@<definition-ref>` suffix, matches
`head_branch` to the approved `refs/heads/...`, requires `status=in_progress`,
and retains the existing actor, SHA, event, first-attempt and private-repository
checks. Tags and pull refs are rejected because `head_branch` cannot
disambiguate them from a same-named branch. The G02 provenance observer had the
same bare-path comparison and was corrected as a required G01 handoff
dependency; G02's other acceptance gates remain open. The live-driver contract
description now records these checks.

TDD red evidence:

- G01 focused `TestVerifyRun...` checks failed: the realistic `@main` response
  was rejected, while wrong/missing branches, queued/completed/cancelled/missing
  status, and tag/pull refs were accepted by the old matcher.
- G02 observer/provenance checks failed: a response with no path suffix was
  accepted, a valid definition-ref/dispatch-branch combination was rejected,
  and exact-run/provenance success cases failed on the realistic `@main` path.

The RED commands were run from `experiments/g01-scaleset` and
`experiments/g02-auth`, respectively:

Machine-specific toolchain and cache paths are replaced below with
`/path/to/...` placeholders. The recorded runs used the pinned cached Go 1.27.4
toolchain and external-volume caches; substitute local paths to rerun them.

```sh
GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off /path/to/go1.27.4-darwin-arm64/bin/go test -run 'TestVerifyRun(AcceptsGitHubWorkflowRunResponseShape|RejectsUnboundRefAndInactiveRun|RejectsMalformedWorkflowPathSuffix|RequiresExactApprovedActor)$' -count=1 ./livecanary
GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off /path/to/go1.27.4-darwin-arm64/bin/go test -run 'TestWorkflowObserverRequiresExactRunAndPrivateNumericIdentities|TestWorkflowObserverSeparatesDefinitionRefFromDispatchBranch|TestWorkflowProvenanceSignsObservedExactGrant|TestBrokerWorkflowRunReconciliationRequiresApprovedActor' -count=1 .
```

Both returned exit 1 with the acceptance/rejection mismatches above. After the
fixes, these Go 1.27.4 commands were run with module proxy and checksum lookup
disabled from the respective module directories:

```sh
GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off /path/to/go1.27.4-darwin-arm64/bin/go test -count=1 ./livecanary
GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off /path/to/go1.27.4-darwin-arm64/bin/go test -count=1 .
GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off /path/to/go1.27.4-darwin-arm64/bin/go test -tags=g01_pair_fixture -run 'TestControllerHandoffObserved|TestVerifyRun|TestObserveRESTExactFacts|TestObserveRejectsIndependentBaseFork|TestApprovalRequiresBranchRefForWorkflowRun|TestOrganizationOnlyPreflightRequiresCompletePrivateGroupPolicy' -count=1 ./livecanary
GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off /path/to/go1.27.4-darwin-arm64/bin/go test -run 'TestWorkflowObserverRequiresExactRunAndPrivateNumericIdentities|TestWorkflowObserverSeparatesDefinitionRefFromDispatchBranch|TestWorkflowObserverRequiresRunInProgress|TestWorkflowObserverRejectsUntrustedResponses|TestWorkflowProvenanceSignsObservedExactGrant|TestBrokerWorkflowRunReconciliationRequiresApprovedActor|TestBrokerWorkflowVerificationUsesHeadBranchForAttestedBranchRef' -count=1 .
GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off /path/to/go1.27.4-darwin-arm64/bin/go test -race -tags=g01_pair_fixture -run 'TestControllerHandoffObserved|TestVerifyRun|TestObserveRESTExactFacts|TestObserveRejectsIndependentBaseFork|TestApprovalRequiresBranchRefForWorkflowRun' -count=1 ./livecanary
GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off /path/to/go1.27.4-darwin-arm64/bin/go test -race -run 'TestWorkflowObserverRequiresExactRunAndPrivateNumericIdentities|TestWorkflowObserverSeparatesDefinitionRefFromDispatchBranch|TestWorkflowObserverRequiresRunInProgress|TestWorkflowObserverRejectsUntrustedResponses|TestWorkflowProvenanceSignsObservedExactGrant|TestBrokerWorkflowRunReconciliationRequiresApprovedActor|TestBrokerWorkflowVerificationUsesHeadBranchForAttestedBranchRef' -count=1 .
```

After the fixes, Go 1.27.4 results with module proxy and checksum lookup disabled.
Each command used `GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off` and
`/path/to/go1.27.4-darwin-arm64/bin/go`:

```text
Full G01 livecanary package: 36.742s PASS
Full G02 auth module: 90.875s PASS
G01 fixture-tagged observer/handoff selection: 0.809s PASS
G02 observer/provenance selection: 0.398s PASS
G01 race observer/handoff selection: 2.031s PASS
G02 race observer/provenance selection: 1.619s PASS
```

After refining the workflow-definition suffix validator, the focused G01
observer/handoff selection passed in 0.911s and the G02 observer/provenance
selection passed in 0.528s. These cases also reject dot-dot and empty ref
components, hidden components, `.lock` suffixes, forbidden characters and an
embedded NUL. Sanitized commands are shown below; the recorded Go caches were
on an external worktree volume. Substitute the `/path/to/...` values to rerun.

```sh
GOCACHE=/path/to/external/gocache GOMODCACHE=/path/to/external/gomodcache GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off /path/to/go1.27.4-darwin-arm64/bin/go test -count=1 -tags=g01_pair_fixture ./livecanary -run 'TestControllerHandoffObserved|TestVerifyRun|TestObserveRESTExactFacts|TestObserveRejectsIndependentBaseFork|TestApprovalRequiresBranchRefForWorkflowRun|TestOrganizationOnlyPreflightRequiresCompletePrivateGroupPolicy'
GOCACHE=/path/to/external/gocache GOMODCACHE=/path/to/external/gomodcache GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off /path/to/go1.27.4-darwin-arm64/bin/go test -count=1 . -run 'TestWorkflowObserverRequiresExactRunAndPrivateNumericIdentities|TestWorkflowObserverSeparatesDefinitionRefFromDispatchBranch|TestWorkflowObserverRequiresRunInProgress|TestWorkflowObserverRejectsUntrustedResponses|TestWorkflowProvenanceSignsObservedExactGrant|TestBrokerWorkflowRunReconciliationRequiresApprovedActor|TestBrokerWorkflowVerificationUsesHeadBranchForAttestedBranchRef'
```

`git diff --check` also passed after formatting.

All build and module caches were on an external worktree volume. The independent
review result applies only to the old candidate SHA; this local correction has
not yet received a fresh exact-head review. No live GitHub, Scale Set, runner,
credential, workflow, Docker, or host-service operation was made. Actor/App
identity authority, immutable caller provenance, protected environment, broker
trust-root custody, server-side conditional cleanup, trusted-runtime and exact
live-canary gates remain unresolved. Issue #1 remains OPEN and Project #2 stays
In progress.

### Review follow-up: workflow branch binding and process fixture — 2026-12-01

An independent exact-head review of local candidate `5f973fdaadff9e5ea05a4626900d9d0c317e2f0b` returned **REJECT** with two actionable findings:

- **P1 process-fixture regression:** the separate-process G01 fixture returned the bare workflow path, while the REST observer now requires the documented `@<definition-ref>` suffix. The actual broker handoff stopped before signing or token minting.
- **P2 branch-binding bypass:** G02's nil-provenance verification passed an empty ref to the matcher, whose compatibility branch skipped `head_branch` binding. A supplied receipt could also replace the controller-approved ref.

TDD evidence: at the rejected head, `TestControllerProcessHandoffActualBrokerSeparateProcess` failed in both subcases with one workflow GET and zero signs/mints. The new G02 branch-binding regression failed for a mismatched branch, empty ref, tag ref, pull ref, and receipt/controller ref mismatch. The fixture now reports `.github/workflows/canary.yml@main`. G02 verification now requires a supported controller-approved `refs/heads/...` ref, requires any receipt to match that ref, and always binds the observed `head_branch`; missing, tag and pull refs fail closed. The shared verification test builder now carries the branch ref used by its synthetic workflow run.

Go 1.27.4, with build and module caches on the external work volume and
`GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off`:

```sh
go test -count=1 -tags=g01_pair_fixture -run '^TestControllerProcessHandoffActualBrokerSeparateProcess$' ./livecanary # before fix: FAIL; after fix: PASS, 1.502s
go test -count=1 -run '^TestBrokerWorkflowVerificationBindsControllerBranchWithOrWithoutReceipt$' . # before fix: FAIL in five negative cases; after fix: PASS
go test -count=1 -timeout=300s ./livecanary # PASS, 37.305s
go test -count=1 -timeout=300s . # G02 full module PASS, 62.059s
go test -race -count=1 -run '^TestBrokerWorkflowVerificationBindsControllerBranchWithOrWithoutReceipt$' . # PASS, 1.402s
go vet -p=1 ./... # PASS
git diff --check # PASS
```

The full G01 package with `-tags=g01_pair_fixture` did **not** pass: three other experimental tests reported missing owned controller/broker test-helper prerequisites, and the package reached its 300-second timeout in `TestJITBoundaryPostBodyReadCloseAndCancellation/close`. Do not count that tagged package run as passing evidence; the directly affected tagged process test and the untagged full G01 package did pass. The corrected local diff has not received a fresh independent exact-head review, and these offline checks do not establish live behavior. No GitHub workflow, credential, runner, Scale Set, Docker or host service was used or changed. All live acceptance gates remain open; issue #1 remains OPEN and Project #2 stays In progress.

### Partitioned G01 offline gate green — 2026-12-01

The official partitioned G01 gate first exposed a process-fixture setup failure in `TestExperimentalAcquireLossCommand`: both original-context cases timed out before the controller helper connected. The fixture passed noncanonical temporary-directory paths while `originalContextDirectory` requires canonical paths. After closing the seed journal, the test fixture now resolves its controller-state and admission roots before writing process configuration. The failure trace also reports whether the helper accepted the rendezvous connection. No production behavior changed.

Two JIT preparation command fixtures now set the synthetic `WorkflowActorID` required by the tightened workflow identity contract. The focused `TestExperimentalAcquireLossCommand` race partition passed after the path correction (12.896s), including both original-context modes. Source commit `ffad385cbf65f32cb18542147272301cbd7b0e95` is local on `issue-1-private-callee-reconcile-20261201`.

The supported complete G01 offline gate passed with Go 1.27.4, external Go caches, and Go module proxy/checksum access disabled. The command below replaces the local toolchain and cache directories with `/path/to/...` placeholders:

```sh
GO=/path/to/go1.27.4-darwin-arm64/bin/go GOCACHE=/path/to/external/gocache GOMODCACHE=/path/to/external/gomodcache GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off OFFLINE_EXPERIMENT_MODULE=experiments/g01-scaleset bash scripts/check-offline-experiments.sh
# offline experiment checks passed: 1 module(s)
```

This partitioned gate supersedes the earlier failing all-at-once tagged-package attempt as the current G01 aggregate result; that earlier command remains a recorded failure. `git diff --check` passed before this documentation update. No push, PR, review, merge or live operation was performed. Issue #1 remains OPEN and Project #2 remains In progress; all live acceptance gates remain open.

### Read-only token revocation after caller cancellation — 2026-12-01

The read-only installation-token cleanup used the canceled broker work context directly. A new synthetic regression test reproduced that boundary: with the parent context canceled, the DELETE never reached the transport and revocation returned `context canceled`. The management-token path already detached cleanup from work cancellation and bounded it to five seconds.

The read-only and management revocation paths now use `context.WithoutCancel` with one shared five-second timeout. Cleanup remains bounded; failed or ambiguous remote revocation still records uncertainty and does not claim the token was revoked. The regression verifies that a canceled work context still dispatches one DELETE, has a finite deadline no greater than five seconds, and records no credential value.

The source and regression test are committed locally as `87caa040b3057e3c2849d847071dd350e8126028` on `issue-1-private-callee-reconcile-20261201`.

Using Go 1.27.4, with build and module caches on an external worktree volume and module proxy/checksum access disabled, from `experiments/g02-auth`. The commands below use `/path/to/...` placeholders for local toolchain and cache directories:

```sh
GOCACHE=/path/to/external/gocache GOMODCACHE=/path/to/external/gomodcache GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off /path/to/go1.27.4-darwin-arm64/bin/go test -count=1 -run '^TestBrokerReadOnlyRevocationUsesBoundedCleanupContext$' .
# Before the fix: FAIL; transport observed context canceled and no revocation dispatch.
# After the fix: PASS (0.444s).

GOCACHE=/path/to/external/gocache GOMODCACHE=/path/to/external/gomodcache GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off /path/to/go1.27.4-darwin-arm64/bin/go test -race -count=1 -timeout=90s -run '^(TestBrokerReadOnlyRevocationRecordsUncertainWhenRevokedSyncFails|TestBrokerReadOnlyRevocationUsesBoundedCleanupContext|TestBrokerExperimentV3StopsWhenReadOnlyTokenRevocationIsUncertain|TestBrokerExperimentV3RevokesTokenFromRejectedReadIssuance)$' .
# PASS (6.067s).

GOCACHE=/path/to/external/gocache GOMODCACHE=/path/to/external/gomodcache GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off /path/to/go1.27.4-darwin-arm64/bin/go test -race -count=1 -timeout=300s ./...
# PASS: g02-auth 160.462s; cmd/g01-broker 1.450s; cmd/g02-enroll 2.569s; handoff 2.528s.

GOCACHE=/path/to/external/gocache GOMODCACHE=/path/to/external/gomodcache GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off /path/to/go1.27.4-darwin-arm64/bin/go vet ./...
# PASS.
```

These tests used a synthetic HTTP transport only. No workflow was dispatched and no App token/JIT, runner, Scale Set, Docker or host service was used or changed. The only GitHub write was the authorized Project Goal metadata update recording this local work; issue #1 remains OPEN and Project #2 remains In progress. Caller cancellation no longer suppresses the bounded cleanup attempt; remote revocation and provider-side conditional deletion remain live limitations.

### Scale Set SDK release and conditional-delete recheck — 2026-12-01

The read-only `gh release list --repo actions/scaleset --limit 15 --json tagName,publishedAt,isLatest,name` check still identifies `v0.5.0` (published 2026-10-23) as the latest release; the next listed release is `v0.4.0`. The selected G01 and broker modules remain pinned to `github.com/actions/scaleset v0.5.0`.

The pinned [`DeleteRunnerScaleSet` implementation](https://github.com/actions/scaleset/blob/v0.5.0/client.go#L641-L657) accepts only the Scale Set ID and constructs an ID-based DELETE. The v0.5.0 Go source contains no `If-Match`, `If-Unmodified-Since`, or ETag handling. This still cannot implement the local [`ConditionalScaleSetDeleter`](experiments/g01-scaleset/livecanary/cleanup_fence.go) contract, which requires a fresh provider revision in the same delete operation. Keep deletion unavailable/quarantined; an observe-then-delete fallback would leave the race open. This recheck used release metadata and cached source only; it did not call the Scale Set service or change the dependency pin. Issue #1 remains OPEN and Project #2 remains In progress.

At the current branch head, the local no-fallback boundary passed this focused race selection (Go 1.27.4; caches on the external work volume; `GOPROXY=off GOSUMDB=off`):

```sh
go test -race -count=1 -timeout=60s -run '^(TestCleanup.*|TestPinnedSDKDoesNotAdvertiseConditionalCleanupWithoutFence|TestSDKAPIDoesNotExposeUnconditionalScaleSetDelete)$' ./livecanary
# PASS (1.427s).
```

### Conditional-delete provider probe — 2026-12-01

After explicit user approval, read-only `gh` checks confirmed the private
target and dedicated group. The group is selected-repository-only, blocks public
repositories, requires workflow restrictions, and has an empty selected-workflow
list and zero runners. The active canary workflow is
`.github/workflows/canary-runner.yml`, a reusable `workflow_call` callee; no
manual caller is installed, and its run inventory is empty. No canary ran.

The probe used the pinned `actions/scaleset` v0.5.0 client with the existing
`gh` CLI credential piped to a one-shot process, not the dedicated App
installation. Token values were not printed or persisted. The SDK obtained its
short-lived Actions API credentials in memory. Before the probe, the group had
zero Scale Sets and zero runners. It created one uniquely named Scale Set,
generated no JIT config, registered no runner, and sent one DELETE with a
random `If-Match` value not obtained from the server. The service returned
HTTP 204. A subsequent get-by-ID returned HTTP 200 but no decodable object; the
Scale Set list then reported zero entries, and a fresh inventory still showed
zero Scale Sets and zero runners. These inventory results do not settle the
exact object state because the get-by-ID response was HTTP 200 but undecodable.
The get-by-ID response exposed no ETag before deletion.

The arbitrary `If-Match` request returned HTTP 204, but this does not establish
that the server enforced or ignored the header: the later list omitted the set
while exact-ID GET returned an undecodable HTTP 200. The probe therefore does
not prove the object was deleted or establish usable conditional-delete
protection. Because the server did not provide an ETag, this also does not rule
out a separate version mechanism. Keep production deletion quarantined; the
ID-only SDK method still cannot satisfy the local atomic ownership fence. This
PAT-based capability probe is not G01 App-auth or canary acceptance evidence.
The runner-group policy was unchanged. Issue #1 remains OPEN and Project #2
remains In progress.

### Latest partitioned G01 offline gate — 2026-12-02

The first fresh run of the official partitioned G01 checker stopped at
`TestSessionReplacementExpiryAtEveryEffectIntent/poll-1`: target append 10 had
not synced under an active deadline after 8 appends. The fixture started its
one-second deadline before process-handoff and listener setup, so the deadline
could expire before reaching the intended append. The test now allows a bounded
five-second setup window for listener-generation intents and the post-generation
set/worker observations, then still waits for expiry only after the target
append has synced under an active deadline. No production behavior changed.

The focused race regression passed in 44.700s, and the complete supported G01
offline partitioned checker then passed with `offline experiment checks passed:
1 module(s)`. Go 1.27.4 was used with module proxy, checksum, and Go auth access
disabled; build, module, and temporary caches were on an external worktree
volume. This sanitized invocation replaces local paths with placeholders:

```sh
GO=/path/to/go1.27.4-darwin-arm64/bin/go \
GOCACHE=/path/to/external/gocache \
GOMODCACHE=/path/to/external/gomodcache \
TMPDIR=/path/to/external/tmp \
GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOAUTH=off GOWORK=off \
OFFLINE_EXPERIMENT_MODULE=experiments/g01-scaleset \
bash scripts/check-offline-experiments.sh
# offline experiment checks passed: 1 module(s)
```

These are synthetic race and command fixtures; no GitHub API, workflow, token,
Scale Set, runner, Docker, or host service was used or changed. The local docs
also replace machine-specific toolchain/cache paths with portable placeholders.
Issue #1 remains OPEN and Project #2 remains In progress; all live acceptance
gates remain open.

### Exact-head offline review follow-up — 2026-12-02

An independent Luna Max review of local source head
`4fa2060cc4f5679687ae488d1caa101dc62ac5f0` returned HOLD for three P2
offline findings and retained live NO-GO. All three were reproduced or
validated against a negative control and corrected in the local candidate:

| Finding | Resolution and evidence |
|---|---|
| Workflow refs accepted invalid Git names such as consecutive dots, a leading-dot component, `.lock`, empty path components, and a trailing dot. | Added shared `handoff.ValidWorkflowRef` structural validation and applied it to G01 approval, G02 handoff, branch matching, and provenance-event validation. The malformed-ref tests reject the cases in both modules; the original validation accepted them. |
| A replacement request could continue after the management JWT expired while its response was pending. | Bind every request using the management credential to its expiry deadline, cancel on response-body close, and reject a response received after expiry. The original expiry fixture returned an error only after its synthetic poll response, with the pending request uncanceled; the corrected fixture observes cancellation and zero callbacks. |
| The paired conditional-delete fixture reused the earlier roster digest without rereading runner inventory before deletion. | The loopback-only fixture adapter now validates the target before any request, rereads inventory, and requires the digest to match before reading or conditionally deleting the Scale Set. With the inventory comparison removed, the targeted test fails with `roster=4 deletes=1 deleted=true`; after restoring it, normal deletion, newly added runner, and changed-ETag cases pass. |

Coordinator review found one adjacent adapter-boundary defect: inventory was
read before the fixture had enforced its loopback-only target. The new
`TestPairedConditionalDeleteRejectsNonLoopbackBeforeInventory` initially
failed because the synthetic transport observed one request to a non-loopback
base URL. Moving loopback validation ahead of inventory makes the test pass
with zero requests; no real network request was made.

Focused verification used Go 1.27.4 with build/module caches and temporary
files on the external worktree volume and module network access disabled:

- From `experiments/g01-scaleset/livecanary`,
  `go test -tags=g01_pair_fixture -count=1 -run '^(TestSessionReplacement.*|TestApprovalRejectsMalformedWorkflowBranchRefs)$' .`
  passed (61.049s).
- From the same directory,
  `go test -race -tags=g01_pair_fixture -count=1 -run '^TestSessionReplacementCancelsPollAtManagementTokenExpiry$' .`
  passed (1.820s).
- From `experiments/g02-auth`,
  `go test -count=1 -run '^(TestBrokerWorkflowRunHeadBranchMatchesOnlySupportedRefs|TestRequestRejectsMalformedWorkflowRefs)$' . ./handoff`
  passed (0.416s and 0.360s).
- From `experiments/g01-scaleset/livecanary`,
  `go test -tags=g01_pair_fixture -count=1 -run '^(TestPairedConditionalDeleteRejectsNonLoopbackBeforeInventory|TestPairedTerminalFixtureUsesConditionalSetDelete|TestPairedTerminalFixtureRefusesRunnerAddedBeforeSetDelete|TestPairedTerminalFixtureRejectsReplacementBeforeConditionalSetDelete)$' .`
  passed (3.091s). Both the runner-added test and the non-loopback test also
  produced the negative-control failures recorded above.
- The same paired selection passed with
  `go test -race -tags=g01_pair_fixture -count=1 -run '^(TestPairedConditionalDeleteRejectsNonLoopbackBeforeInventory|TestPairedTerminalFixtureUsesConditionalSetDelete|TestPairedTerminalFixtureRefusesRunnerAddedBeforeSetDelete|TestPairedTerminalFixtureRejectsReplacementBeforeConditionalSetDelete)$' .`
  (15.119s).
- `gofmt -d` and `git diff --check` are clean.

These changes establish offline behavior only. The fixture's conditional
adapter is loopback-only; the selected production SDK still exposes ID-only
Scale Set deletion and cannot satisfy the server-side revision/ETag fence.
The earlier HOLD must be replaced by a fresh review of the immutable candidate
before merge. Production caller/App provenance, broker and trust-root custody,
trusted runtime/isolation/resource qualification, and the exact Linux ARM64/JIT
live canary remain unresolved and require their own authorization. GitHub was
read-only through `gh`; no canary credential, workflow, Scale Set, runner,
Docker, or host-service operation was performed for these fixes. Issue #1
remains OPEN and Project #2 remains In progress.

### PR #183 post-merge Public CI paired-fixture correction — 2026-12-02

Public CI [run 46778695365](https://github.com/1XP-AI/gh-runnerd/actions/runs/46778695365)
completed on merge SHA `9543315abff2debbbcabd597dfb6f06f4fc942b6` with an
aggregate failure. G01 core failed only the paired-terminal roster assertions:
`PrepareScaleSetDeletion` re-reads runner inventory before fetching and
conditionally deleting the Scale Set, so the successful full-cleanup traces
now contain five roster reads. The prior expected count of four was stale.
The retention path still uses three reads; runner-added and changed-ETag
abort cases still stop at four and retain their assertions.

Root normal-core and race-core each failed only
`TestG01PairedTerminalPartitionRegistry`: the repository contained 31
`TestPairedTerminal` tests while the registry still expected 30. Its remainder
partition consequently contains 20 tests, not 19, and complete coverage is 31.
The other six matrix jobs passed, including G01 JIT, G02, R1 credentials,
vulnerability scanning, and root normal/race fixture partitions.

The follow-up is test-only: the two successful paired-cleanup assertions now
expect five roster reads, and the partition registry expects 31 total, 20 in
remainder, and 31 covered. No production behavior changed.

| Focused verification | Result |
|---|---|
| Go 1.27.4, `go test -tags=g01_pair_fixture -count=1 -run '^(TestExperimentalPhaseReceiverFullPairedTerminal|TestExperimentalActualCommandBrokerReceiver)$' .` from `experiments/g01-scaleset/livecanary` | PASS (1.577s) |
| Go 1.27.4, `go test -count=1 -run '^TestG01PairedTerminalPartitionRegistry$' ./scripts` | PASS (5.291s) |
| `git diff --check` | PASS |

Build/module caches and temporary files were kept under `/Volumes/worktree`;
module downloads were disabled. The failed post-merge run is integration
evidence for the merged SHA, not a live canary result. A fresh fix PR still
needs exact-head review and its hosted quick check. Issue #1 remains OPEN and
Project #2 remains In progress pending the separate live acceptance gates.

### PR #184 post-merge Public CI inventory assertion follow-up — 2026-12-02

Public CI [run 46783843920](https://github.com/1XP-AI/gh-runnerd/actions/runs/46783843920)
completed on merge SHA `f3edf4fe5af767a60be4a5ccfc0c6429063464cc`. G01 core
failed only `TestInventoryMalformedStopsLegacyEffects/valid_empty_control`:
the versionless loopback Scale Set response was correctly quarantined without a
delete, but the fixture observed three inventory reads while its guard allowed
only one or two. The fixture's conditional-delete preparation performs a fresh
inventory read before requesting the Scale Set ETag; the third read is expected
on this fenced path. The failure log records the actual count as three.

The other eight validation jobs passed: G01 JIT, G02, R1 credentials,
vulnerability scan, root normal/race core, and root normal/race fixture
partitions. The aggregate Go check failed only because G01 core failed.

The inventory follow-up accepts the third read while preserving the journal
uncertainty, zero Scale Set deletes, and quarantine assertions. Re-running the
full core profile also exposed stale paired-terminal fixture counts left by
PR #183's extra pre-delete inventory read. Successful terminal cleanup now
expects five roster reads; paths that stop before the final roster expect four.
The replacement-expiry test's server-side cancellation observation also now
waits on a bounded signal, avoiding a race where the client returned before the
loopback handler recorded the connection cancellation. These are fixture and
test-synchronization changes only.

| Focused verification | Result |
|---|---|
| Go 1.27.4, pre-fix `go test -tags=g01_pair_fixture -count=1 -run '^TestInventoryMalformedStopsLegacyEffects/valid_empty_control$' .` | FAIL as expected: observed 3, old guard allowed at most 2 |
| Go 1.27.4, post-fix `go test -race -tags=g01_pair_fixture -count=1 -timeout=120s -run '^TestInventoryMalformedStopsLegacyEffects$' .` | PASS (3.073s) |
| Go 1.27.4, `go test -race -tags=g01_pair_fixture -count=20 -timeout=180s -run '^TestSessionReplacementCancelsPollAtManagementTokenExpiry$' .` | PASS (9.559s) |
| Go 1.27.4, terminal capacity, acknowledgement, missing-postcheck, and final-journal tests under `-race -count=1 -timeout=120s` | PASS (68.919s) |
| Go 1.27.4, `TestBaselineIntentDeadlineAfterFsync` under `-race -count=10 -timeout=120s` | PASS (2.993s) |
| Full `OFFLINE_EXPERIMENT_PROFILE=core`, first run | FAIL in terminal fixture assertions on stale roster counts; the corrected affected partition passes above |
| Full `OFFLINE_EXPERIMENT_PROFILE=core`, second run | FAIL: root race suite hit its 45s test timeout at unchanged `TestBaselineIntentDeadlineAfterFsync`; that test passes alone 10 times above. Full profile is not recorded as passing. |
| `gofmt -d` and `git diff --check` | PASS |

The changes modify no production behavior and performed no live provider,
runner or canary operation. Issue #1 remains OPEN and Project #2 remains In
progress pending the remaining G01 live acceptance gates.

### Upstream release and selected-pin recheck — 2026-12-02

Read-only `gh` release queries on 2026-12-02 confirm that the selected Scale Set
module remains the latest published upstream release: `github.com/actions/scaleset`
`v0.5.0`, tag commit
`af394d86c0d5024225238b0209043c70193bcfe6`. That upstream module declares Go
`1.27.3` as its minimum. The active project root and experiment modules pin Go
`1.27.4`, and G01 build admission requires exact `go1.27.4` build metadata;
see the [2026-11-24 shared toolchain refresh](g01-sdk-v05-adoption.md#shared-toolchain-patch-refresh--2026-11-24).
The selected integration remains the high-level listener plus independent
reconciliation. No SDK or active Go pin change is indicated by this release
check. It confirms public release identity only; it is not a production support
promise or live qualification.

The runner release has advanced to `v2.338.2`, tag commit
`d1eb12d4b115c301201de27d667284e1a80f2ab5`, published 2026-10-26. GitHub
release metadata lists the ARM64 archive as 140,231,317 bytes with SHA-256
`670adb2f268fe21dcbb58b3db0e0aa9d5b3bddfe2c651481336e561ff86de945`. The
source comparison from `v2.338.0` to `v2.338.2` contains two patch commits and
changes runner dependencies and image tooling, including Node 24, .NET packages,
Docker and Buildx. The compared file list does not include the previously
inspected JIT parser or runner configuration materializer. The separate byte
verification below does not establish target availability or runtime behavior.

The current `liveworker.ImageReference` code pin remains the ARM64 image
manifest for runner `v2.338.0`, whose archive and image bytes were verified in
the 2026-10-25 snapshot. The private target's v2.338.0 offer was observed only
in that dated snapshot, so current availability is unknown. On 2026-12-02 the
official `v2.338.2` ARM64 release archive and GHCR image were byte-qualified:
the archive checksum matched release metadata, `Runner.Listener` was ELF
AArch64, and the Linux/ARM64 image manifest plus all ten layer digests and byte
counts matched. This is an upstream candidate, not a target offer or runtime
qualification. Keep `liveworker.ImageReference` pinned to `v2.338.0` until a
fresh target offer and runtime inputs are checked; do not substitute a release
tag or archive digest for an image-manifest digest. Details are in the
[runner checkpoint](g01-runner-release-checkpoint.md#2026-12-02-upstream-runner-release-refresh).

The archive and registry layer bytes were fetched read-only for hashing; no
Docker daemon was contacted, and no image was loaded or executed. No workflow,
Scale Set, runner, App/target credential, host service or repository policy was
changed, and no canary was dispatched. Production provenance/trust-root
authority, broker-only execution, provider-side
conditional cleanup, trusted runtime/isolation/resource qualification and the
separately authorized Linux ARM64/JIT canary remain open. Issue #1 remains OPEN
and Project #2 remains In progress. Detailed release evidence is in the
[runner checkpoint](g01-runner-release-checkpoint.md#2026-12-02-upstream-runner-release-refresh).

### G01 offline core requalification on current main — 2026-12-02

The full local G01 `core` profile was rerun at source commit
`9f018419f4907dc61dda170f0ae67cab61ccca94`, after the fixture corrections
merged through PR #185. The previous PR #184 record of two incomplete local
profile attempts remains historically accurate, but is superseded for the
current source by this successful run.

The first invocation stopped before running tests: with `GOSUMDB=off`, Go could
not verify the cached `golang.org/toolchain` module requested by
`GOTOOLCHAIN=go1.27.4`. The machine already had the exact Go 1.27.4 toolchain
installed. A task-scoped PATH entry named `go1.27.4` pointed to that installed
toolchain, allowing the unchanged repository script to select the pinned
version without network access. The rerun kept module and build caches plus
temporary files on the external worktree volume, with module proxy and checksum
database access disabled.

Sanitized invocation from the repository root:

```sh
PATH=/path/on-worktree-volume/go-bin:$PATH \
GOTOOLCHAIN=go1.27.4 GOEXPERIMENT= \
GOCACHE=/path/on-worktree-volume/gocache \
GOMODCACHE=/path/on-worktree-volume/gomodcache \
GOCACHEPROG= GOAUTH=off GOPROXY=off GOSUMDB=off \
TMPDIR=/path/on-worktree-volume/g01-core-tmp \
GOTMPDIR=/path/on-worktree-volume/g01-core-tmp/go-tmp \
OFFLINE_EXPERIMENT_MODULE=experiments/g01-scaleset \
OFFLINE_EXPERIMENT_PROFILE=core \
bash scripts/check-offline-experiments.sh
```

Result: exit 0, `offline experiment checks passed: 1 module(s)`. This executes
the reviewed G01 core partitions, command fixtures, race tests and vet; it does
not run the separate JIT profile or any live provider, Scale Set, runner,
Docker, credential or host-service operation. Hosted Public CI run
`46791301251` separately passed all ten jobs, including G01 `jit`, at
`211042d8a8780c218ccf8482cc2e94e000989bfd`. Since that source commit, the only
changed file outside `docs/` was the canary-assets README, so the Go source
covered by that JIT result is unchanged at the requalified source commit.
Issue #1 remains OPEN and Project #2 remains In progress pending the live
acceptance gates above.

### Canary workflow and runner-group recheck — 2026-12-02

Read-only `gh` API checks on 2026-12-02 found that runner group #3
`gh-runnerd-canary` remains selected-repository-only, blocks public repositories,
and restricts workflows. Its repository selection contains only the private
`1XP-Inc/gh-runnerd-canary` repository, and its runner inventory is empty.

The group response explicitly reports `selected_workflows: []`, confirming the
workflow allowlist is empty. Its `selected_workflows_url` is `null`; requesting
`/orgs/1XP-Inc/actions/runner-groups/3/workflows` returned HTTP 404. The empty
group-object field is the direct evidence; the missing URL and 404 do not make
the allowlist unverified. The reusable callee is not selected or runnable
through this group.

The target `main` branch reports `protected: true`. The only file under its
`.github/workflows` directory is `canary-runner.yml`, whose trigger is
`workflow_call`; no caller workflow is installed. The repository's four listed
Actions runs are all successful Copilot `dynamic` code-review runs. The
`G01 private protocol canary runner` workflow has no run in the returned
inventory; this check found no canary execution evidence.

This recheck changed no workflow, runner-group policy, runner, Scale Set,
credential or host service. Keep issue #1 OPEN and Project #2 In progress while
the caller and allowlist, production provenance/trust-root, broker-only
execution, conditional cleanup, trusted runtime/isolation/resources and
separately authorized canary remain unresolved.

### GitHub App installation scope recheck — 2026-12-02

A read-only organization installation listing found the dedicated App
installation in `repository_selection: selected` mode, with no subscribed
events and only `organization_self_hosted_runners: write` permission. This
confirms the installation exists in the organization, but not which
repositories it can access.

The user-authenticated
`GET /user/installations/{installation_id}/repositories` request returned
HTTP 403 and requires `read:user`, which the current `gh` credential lacks.
The repository-context `GET /repos/{owner}/{repo}/installation` request
returned HTTP 401 (`A JSON web token could not be decoded`) with the same
credential. Neither result establishes whether the private canary target is in
the App selection. No scope was added, and no App token or private key was
created or used. No installation, group, workflow, runner, Scale Set or host
service was changed.

Keep exact App-to-target selection and broker credential provenance unresolved;
canary execution remains separately authorized.

### Offline caller-policy regression — 2026-12-04

The inactive local caller template has SHA-256
`a2368a3d6a20a0145585b8f37ac90696c6d0418726206756f3b29c2f6ba97131`.
`actionlint -no-color experiments/g01-canary-assets/canary.yml.template`
passed. This checks syntax only; the template still contains the documented
owner/repository, reviewed-callee, full-SHA and nonce placeholders and is not an
installable caller artifact.

A review of `scripts/tooling_test.go` found that
`toolingG01CanaryDispatchStart` returned as soon as it encountered
`workflow_dispatch`, so it accepted an additional automatic `push` trigger.
The new mutation case failed before the fix with:
`G01 canary contract accepted an automatic push trigger alongside workflow_dispatch`.
The detector now requires exactly one top-level event and that event must be
`workflow_dispatch`; regression cases put `push` both before and after manual
dispatch.

The caller contract check also now requires workflow-level `permissions: {}`,
the fixed concurrency group with `cancel-in-progress: false`, the
protected-main/path/event guards on both approval and canary jobs, the protected
approval environment, and a full-SHA reusable-callee placeholder. It rejects
canary-level token permissions, secret/input forwarding, checkout, extra action
calls, containers/services, network-fetch commands, and any approval command
beyond the fixed marker. It also requires that the complete job set is exactly
`approval` and `canary`, and checks each policy against its named job block. An
inert `unexpected` job injected into the template made the focused contract test
fail with `G01 caller jobs = [unexpected approval canary]`; after restoring the
inactive template, the focused tests passed. Each expected render placeholder
must occur once.

A deeper self-review found that `toolingWorkflowJobs` stored identifiers in a
map without rejecting duplicate YAML job keys. An empty duplicate `approval:`
inserted before the valid approval block was accepted by the exact-job
assertion. The helper now fails on a duplicate identifier before map insertion;
the same mutation fails with `workflow has duplicate job identifier "approval"`.
After restoring the template, all three focused tests passed again. Its SHA-256
remains `a2368a3d6a20a0145585b8f37ac90696c6d0418726206756f3b29c2f6ba97131`.

The trigger detector also stopped scanning at the first top-level key after
`on:`. Regression cases now cover a second top-level `on` both adjacent to the
first mapping and after `jobs:`, plus aliased, anchored and explicit mapping-key
forms. RED runs showed the prior detector accepting the adjacent duplicate and
the alias/anchor/explicit-key variants. It now scans the complete document for a
second `on` mapping and rejects unsupported root key syntax (`*`, `&`, `!`, `?`)
instead of treating it as an unrelated field. The focused suite passes with all
these cases. `actionlint` also identifies the aliased-key specimen as a
duplicate `on` key; the checked-in caller template remains unchanged.

UTF-8 BOM probes exposed both a false rejection of a valid BOM-prefixed manual
trigger and acceptance of a BOM-prefixed `push` mapping followed by a second
manual `on` mapping. The detector now strips a BOM only for parsing the first
line while preserving offsets into the original document. Both BOM cases pass
their expected accept/reject assertions in the focused suite.

The caller test's line-presence checks also allowed duplicate policy fields:
appending `if: true` and `needs: []` to the canary job left the old test green.
The contract now counts active mapping keys and requires one each for top-level
`on`, `permissions`, `concurrency`, and `jobs`; concurrency `group` and
`cancel-in-progress`; approval `if`, `runs-on`, `environment`, `permissions`,
and `steps`; and canary `if`, `needs`, and `uses`. It requires one active `run`
and `uses` key overall and no explicit canary `permissions`. A mutation adding
duplicate canary `if`/`needs` and top-level `permissions`/`concurrency` failed
with count 2 for each affected field. The restored template passed the 12-test
local G01/workflow contract selector.

```sh
go1.27.4 test -run '^(TestG01Canary.*|TestToolingG01Canary.*|TestToolingPublicWorkflow.*|TestToolingPRWorkflow.*|TestToolingWorkflowSequenceItemsIgnoresCommentedYAML|TestToolingActiveYAMLLineIgnoresComments|TestPublicWorkflow.*|TestPullRequestQuickWorkflowContract|TestG01WorkflowModuleSelectionPredicate)$' -count=1 -v ./scripts
```

A YAML merge anchor containing `permissions: {contents: write}` and merged into
the canary job also passed the prior line-presence contract. The caller test
now forbids active `<<` mapping keys anywhere in the template; the same mutation
fails with `G01 caller contains 1 YAML merge keys, want none`. Restoring the
template preserved its recorded SHA-256, and the 12-test local selector passed
again.

A nested explicit mapping key `? needs` followed by `: []` also bypassed the
line-count helper while the phase detector accepted the synthetic workflow.
The detector now rejects explicit, anchored, tagged and aliased mapping syntax
throughout the workflow text, as well as merge keys. That nested duplicate is a
permanent negative case in `TestToolingG01CanaryPhaseDetectorHandlesQuotedKeysAndComments`.

The initial exactly-one-event fix was committed locally as `534615d`. The
focused Go 1.27.4 regression command below was rerun on 2026-12-04 with the
subsequent exact-job, duplicate-key, unsupported-root-key and BOM coverage; it
passed against the source subsequently committed as `42a7131`. The 12-test
selector above passed against the same source.

```sh
go1.27.4 test -run '^(TestG01CanaryWorkflowIsPhaseAgnostic|TestG01CanaryCallerWaitsForProtectedEnvironmentBeforePinnedCallee|TestToolingG01CanaryPhaseDetectorHandlesQuotedKeysAndComments)$' -count=1 ./scripts
```

It used the existing external build/module caches, with module proxy, checksum
database and Go authentication disabled. `gofmt` and `git diff --check` also
passed. No workflow body was run, no network or GitHub operation occurred,
and no caller, runner, Scale Set, credential or host service was changed. Issue
#1's 2026-12-02 record says to keep it OPEN and Project #2 In progress while the
gates remain; live state was not refreshed. All external G01 acceptance gates
remain open.

### Offline SDK runner-lookup panic containment — 2026-12-04

At source commit `6204762377091425ebdf3e367d156c2c42e216a7`, the pinned
`github.com/actions/scaleset` v0.5.0 `GetRunnerByName` method still indexes
`value[0]` whenever the decoded response says `count: 1`. A new loopback-only
mutation returned `{"count":1,"value":[]}`. Before the fix,
`TestV05RecoveryFailsClosed/malformed-inventory` failed with
`index out of range [0] with length 0` in the pinned SDK.

The recovery contract now contains runtime panics from that SDK lookup and
converts them to a generic inventory error. `recoverState` returns with
admission paused, the worker quarantined, references empty, and caller-owned
input unchanged. It only contains `runtime.Error` panics; other panic values
continue to propagate. After the fix,
`go test -run '^TestV05RecoveryFailsClosed$' -count=1 -v .` passed all seven
statistics, inventory, ownership, malformed-response and absence cases under
Go 1.27.4. Go build/module caches remained on the external work volume; module
proxy, checksum database and Go authentication were disabled.

This is offline SDK contract evidence for the in-memory recovery example. It
does not add durable production recovery or establish provider behavior. No
GitHub, Scale Set, runner, credential, Docker or host-service operation was
performed. Keep G01 open and Project #2 In progress pending the remaining live
acceptance gates; live status was not refreshed.

### Offline strict runner inventory observation — 2026-12-04

At source commit `d1fa449597354255b7e01013e0bcca902881a939`, review of the
actual `SDKAPI.FindRunner` path found that it called the pinned SDK directly,
without the strict response capture already used by the JIT, replacement and
drain observations. SDK v0.5.0 returns the first row for `count: 1` even when
`value` contains two rows, and panics when it contains none. The offline RED
probes reproduced both: the empty list panicked at the SDK index, while the
two-row mismatch returned runner ID 19 with no error.

`FindRunner` now attaches or reuses the exact `runner-observe` wire capture and
requires one observed HTTP 200 response whose strictly decoded inventory facts
match the SDK result. The decoder rejects missing/duplicate keys, count/value
cardinality mismatches and incomplete runner identities before SDK decoding;
malformed observations return a generic remote error. A valid single-row case
and the valid empty-list case remain accepted. The older untagged SDK driver
fixture now uses a loopback TLS server and emits the documented empty inventory
shape rather than returning a Scale Set object for `/agents`.

The focused normal selector for malformed, mismatched and valid runner lookup,
drain ambiguity, and pinned-SDK driver barriers passed (0.497s). The corresponding
race selector passed (1.704s). With `g01_pair_fixture`,
`TestJITBoundaryStrictWireObservations` and `TestSessionReplacementProtocol`
passed (3.278s). Go 1.27.4 and existing external build/module caches were used;
module proxy, checksum database and Go authentication were disabled. These are
focused offline checks, not a full module suite or hosted Actions run.

This closes a local response-shape gap in the pinned SDK adapter. It does not
qualify provider inventory behavior or close the remaining live recovery,
trust-root, cleanup, runtime and canary gates. No live GitHub, Scale Set,
runner, credential, Docker or host-service operation occurred; issue #1 stays
open and Project #2 stays In progress on the last recorded state.

### Offline strict Scale Set discovery — 2026-12-04

At source commit `26b9bb840fd1c258b3f71473492c1643ea5acf8e`, review of the
pinned SDK's create-preflight path found `SDKAPI.FindScaleSet` called
`GetRunnerScaleSet` without raw list validation. The SDK indexes
`RunnerScaleSets[0]` for `count: 1` without checking slice length, and returns
nil for `count: 0` without checking whether `value` is empty. Since G01 create
interprets nil as no existing Scale Set, the latter mismatch could incorrectly
continue toward creation.

The new loopback regression's RED case returned `{"count":1,"value":[]}` and
panicked in the pinned SDK at its index operation. The adapter now marks the
collection GET as `set-discovery`, requires the exact runner-group/name/API
query, and validates the bounded raw response before SDK decoding. It accepts
only count/value cardinality 0/empty or 1/single, validates the single Scale
Set's identity, and requires the SDK object to match the captured facts. Empty
single, zero-with-row, one-with-two-rows, wrong-name and wrong-group cases now
return a generic error; valid absence and a valid single Scale Set remain
accepted.

The focused normal selector covering Scale Set discovery, runner inventory,
drain ambiguity and pinned-SDK driver barriers passed (1.065s); the same
selector under `-race` passed (2.296s). Go 1.27.4 used external build/module
caches with module proxy, checksum database and Go authentication disabled.
Only these selected offline tests ran; no GitHub Actions workflow or live
provider operation was invoked. This closes the local create-discovery response
gap, but does not prove live provider responses or satisfy the remaining G01
trust, cleanup, runtime and canary gates. Issue #1 remains open and Project #2
In progress; live state was not refreshed.

### Offline strict Scale Set ID observation — 2026-12-04

At source commit `78bbc9591f3b1ed004ef04ecd43836673dcfb208`, review of the
actual `SDKAPI.GetScaleSet` callers found that the pinned SDK's ID lookup was
used directly by owned-set and protocol observations. Unlike collection
discovery, this path did not compare the decoded SDK object with a strict raw
response. The RED regression returned a Scale Set containing duplicate `id`
keys; SDK v0.5.0 accepted it and returned ID 7 without an error.

`GetScaleSet` now attaches or reuses the exact single-request Scale Set wire
capture, validates the response through the existing strict decoder, and binds
the captured Scale Set to the requested ID, approved name/group/ownership label,
and disabled-update setting. The captured fields must also match the SDK DTO.
Invalid input/context fails before the request, and malformed, unowned or
ambiguous responses return a generic error. A valid exact response remains
accepted. RED/GREEN cases cover duplicate identity, wrong returned ID, foreign
name, wrong group, update-enabled state, missing ownership label and valid
identity.

The focused normal selector covering Scale Set lookup/discovery, owned-set
readback, pinned SDK driver barriers, drain snapshot validation, session
replacement, JIT-boundary and paired-terminal paths passed (1.736s); the same
selector under `-race` passed (3.423s). Go 1.27.4 used the existing external
build/module caches with module proxy, checksum database and Go authentication
disabled. `gofmt` and `git diff --check` passed. Only these local tests ran; no
GitHub Actions workflow or live provider operation was invoked.

Reproduction from the repository root:

```sh
cd experiments/g01-scaleset
go test ./livecanary -run '^(TestSDKGetScaleSet.*|TestSDKFindScaleSet.*|TestBaselinePinnedSDKAdmission|TestBaselineOwnedSetReadback|TestSessionReplacementProtocol|TestJITBoundaryProtocol|TestJITBoundaryStrictWireObservations|TestPairedTerminalActualJournalsFinalize|TestPinnedSDKDrainSnapshotsRequireStrictWireFacts)$' -count=1
go test -race ./livecanary -run '^(TestSDKGetScaleSet.*|TestSDKFindScaleSet.*|TestBaselinePinnedSDKAdmission|TestBaselineOwnedSetReadback|TestSessionReplacementProtocol|TestJITBoundaryProtocol|TestJITBoundaryStrictWireObservations|TestPairedTerminalActualJournalsFinalize|TestPinnedSDKDrainSnapshotsRequireStrictWireFacts)$' -count=1
```

This closes the local Scale Set ID response-shape gap; it does not qualify live
provider behavior or close G01's remaining trust-root, cleanup, runtime and
canary gates. Issue #1 remains open and Project #2 In progress on the last
recorded state; live state was not refreshed.

### Offline strict preflight authority responses — 2026-12-04

At source commit `5b9a446603146e561fd8d7aba462ff4ec61688de`, review found
that the shared `SDKAPI.get` reader used by preflight repository membership
and runner-group policy checks relied only on `json.Unmarshal`. Duplicate JSON
keys were accepted at all four authorization reads: installation repositories,
repository details, runner-group policy and runner-group repository membership.
The RED fixture reproduced acceptance for each response and showed that
preflight proceeded beyond the ambiguous response.

The generic read now rejects duplicate keys case-insensitively before decoding,
while `UseNumber` keeps unrelated large numeric metadata forward-compatible.
The regression verifies each ambiguous response stops preflight at that exact
read, without issuing later authority requests. Existing valid policy,
organization-only, and response-body-close failure cases remain accepted or
rejected as specified.

The focused normal selector passed (0.356s); the same selector under `-race`
passed (1.485s), using Go 1.27.4 and external build/module caches with module
proxy, checksum database and Go authentication disabled. `gofmt` and
`git diff --check` passed. Reproduction from the repository root:

```sh
cd experiments/g01-scaleset
go test ./livecanary -run '^(TestPreflightRejectsDuplicateKeysAtEachAuthorityRead|TestAuthoritySplitAndPolicyRejection|TestPreflightRejectsCompleteResponseWhenBodyCloseFailsBeforeDrain|TestControllerExactGroupPolicyPreflight|TestOrganizationOnlyPreflightRequiresCompletePrivateGroupPolicy)$' -count=1
go test -race ./livecanary -run '^(TestPreflightRejectsDuplicateKeysAtEachAuthorityRead|TestAuthoritySplitAndPolicyRejection|TestPreflightRejectsCompleteResponseWhenBodyCloseFailsBeforeDrain|TestControllerExactGroupPolicyPreflight|TestOrganizationOnlyPreflightRequiresCompletePrivateGroupPolicy)$' -count=1
```

This closes an offline response-shape gap in G01 preflight. It does not prove
current GitHub policy or installation state and does not close the live trust,
cleanup, runtime or canary gates. No GitHub Actions workflow or live operation
was invoked. Issue #1 remains open and Project #2 In progress on the last
recorded state; live state was not refreshed.

### Offline strict ordinary session response — 2026-12-04

At source commit `5a32575a6a6beb20648a731533e3a00df2d5c6f1`, review found the
ordinary `SDKAPI.OpenSession` path returned the pinned SDK's decoded session
without checking the exact response. The separate drain-session path already
captured and compared strict wire facts, but baseline acquisition could call
`OpenSession` directly. The RED regression showed that a response with duplicate
`ownerName` keys was accepted by the SDK as a session.

`OpenSession` now validates its exact single response, HTTP status, request
origin, runtime path prefix and authorization observation, then compares the
SDK session with strict wire facts. It rejects ambiguous owners, missing or
foreign nested Scale Sets, mismatched queue/token/statistics and unapproved
queue hosts with a generic error. The exact approved nested Scale Set response
remains accepted. The baseline test fixture now includes that nested provider
shape and routes its approved synthetic Actions host only to the loopback test
listener; the fixture's dialer continues to refuse non-fixture destinations.

The focused normal selector passed (5.211s); the same selector under `-race`
passed (8.020s), using Go 1.27.4, external Go caches and `GOPROXY=off`. No
GitHub Actions workflow, GitHub API, Scale Set, runner, credential or host
operation was invoked. Reproduction from the repository root, with
`EXTERNAL_GO_CACHE` and `EXTERNAL_GO_MODCACHE` set to external Go cache
directories already containing the pinned toolchain and dependencies:

```sh
cd experiments/g01-scaleset
GOCACHE="$EXTERNAL_GO_CACHE" GOMODCACHE="$EXTERNAL_GO_MODCACHE" GOPROXY=off GOTOOLCHAIN=auto go test ./livecanary -run '^(TestExperimentalAcquireLossCommand|TestBaselinePinnedSDKAdmission|TestPairedBaselineActualJournalsExecuteAndCollect|TestControllerHandoff.*|TestCreateContinuation.*|TestJITBoundary.*|TestPinnedSDK.*|TestSDK.*|TestSessionReplacement.*)$'
GOCACHE="$EXTERNAL_GO_CACHE" GOMODCACHE="$EXTERNAL_GO_MODCACHE" GOPROXY=off GOTOOLCHAIN=auto go test -race ./livecanary -run '^(TestExperimentalAcquireLossCommand|TestBaselinePinnedSDKAdmission|TestPairedBaselineActualJournalsExecuteAndCollect|TestControllerHandoff.*|TestCreateContinuation.*|TestJITBoundary.*|TestPinnedSDK.*|TestSDK.*|TestSessionReplacement.*)$'
```

This closes a local `OpenSession` response-validation gap; it does not qualify
live provider responses or close G01's trust-root, cleanup, runtime and canary
gates. Issue #1 remains open and Project #2 In Progress on the last recorded
state; live state was not refreshed.

### G01 offline core requalification — 2026-12-04

The complete local `core` profile passed at source commit
`72ff5e7c9935f973c2a24470743c28681c26c397`, using Go 1.27.4, external build
and module caches, disabled Go proxy/authentication, and an external temporary
directory. The exact runner command was:

```sh
GOTOOLCHAIN=go1.27.4 GOEXPERIMENT= \
GOCACHE="$EXTERNAL_GO_CACHE" GOMODCACHE="$EXTERNAL_GO_MODCACHE" \
GOCACHEPROG= GOAUTH=off GOPROXY=off \
TMPDIR="$EXTERNAL_TMP" GOTMPDIR="$EXTERNAL_TMP/go-tmp" \
OFFLINE_EXPERIMENT_MODULE=experiments/g01-scaleset \
OFFLINE_EXPERIMENT_PROFILE=core \
bash scripts/check-offline-experiments.sh
```

Result: exit 0, `offline experiment checks passed: 1 module(s)`. This profile
covered the G01 module test partitions and vet, current-source helper preparation,
paired collection and replacement, acquire-loss, drain and ACK command
partitions, the disjoint tagged test ranges, examples/fuzz seeds, terminal and
storage partitions, and tagged `livecanary` vet. Two strict session test
fixtures were corrected after this profile first exposed their missing
loopback queue allowlist and nested runner Scale Set response; the final run
passed those partitions as well. The separate `jit` profile was not part of
this run.

No GitHub Actions workflow, GitHub API, Scale Set, runner, credential or host
service was invoked. The result is offline evidence only; it does not close
the live trust-root, conditional cleanup, runtime/isolation or canary gates.
Issue #1 remains open and Project #2 In Progress; live status was not refreshed.

### G01 JIT offline profile requalification — 2026-12-04

The separate local `jit` profile passed at source commit
`7cf51852fb9f7f1a41f7dd254fa4b8a3561fa51b`, using Go 1.27.4, external build
and module caches, disabled Go proxy/authentication, and an external temporary
directory. The exact runner command was:

```sh
GOTOOLCHAIN=go1.27.4 GOEXPERIMENT= \
GOCACHE="$EXTERNAL_GO_CACHE" GOMODCACHE="$EXTERNAL_GO_MODCACHE" \
GOCACHEPROG= GOAUTH=off GOPROXY=off \
TMPDIR="$EXTERNAL_TMP" GOTMPDIR="$EXTERNAL_TMP/go-tmp" \
OFFLINE_EXPERIMENT_MODULE=experiments/g01-scaleset \
OFFLINE_EXPERIMENT_PROFILE=jit \
bash scripts/check-offline-experiments.sh
```

Result: exit 0, `offline experiment checks passed: 1 module(s)`. All five
bounded `-race` partitions passed: JIT boundary storage, expiry, admission,
physical-boundary behavior, and the remaining non-heavy boundary tests. The
profile intentionally does not repeat the `core` suites or run vet; those are
recorded in the preceding core result and earlier focused checks.

No GitHub Actions workflow, GitHub API, Scale Set, runner, credential or host
service was invoked. This remains offline evidence and does not satisfy the
live authorization, trust-root, conditional cleanup, runtime/isolation or
canary gates. Issue #1 remains open and Project #2 In Progress; live status was
not refreshed.

### Offline terminal-absence and approval-snapshot review — 2026-12-04

At local HEAD `f6a3641af32fe76e965b7d55da782eee7e0bb587`, a static review
traced the retained and deleting paired-terminal paths through the pinned SDK
response capture. `terminal-set-absence` is accepted only when the exact
Scale Set GET was observed, its captured status is 404, and the response body
closes successfully; other statuses and capture failures do not establish
absence. The SDK's expected 404 error is suppressed only for that recorded
terminal result. This review found no additional offline defect in that path.

The same review checked mutable `Approval` inputs at the SDK boundary.
`ActionsHosts` and `Phases` are cloned before validation and client setup, and
the queue-host snapshot is cloned separately. `GroupPolicy` contains scalar
fields only. No additional caller-owned mutable slice or map was found in
`Approval`. This was a static source review; no tests were run for this note.

The source-coverage audit compared both recorded profile commits with review
HEAD `fed3ed85d99a10cf747c30ca5c21adc4eb00d220`. `git diff --name-status`
reported only `docs/CI.md` and `docs/evidence/g01-live-canary.md` between the
core source commit `72ff5e7c9935f973c2a24470743c28681c26c397` and HEAD, and
the same two documentation files between the JIT source commit
`7cf51852fb9f7f1a41f7dd254fa4b8a3561fa51b` and HEAD. Thus both recorded
profiles cover the current Go source tree; this is source-scope evidence, not a
new test run.

This does not establish live provider behavior or close the outstanding
production trust-root, broker, conditional-cleanup, runtime/isolation,
repository-policy, or separately authorized canary gates. No GitHub, runner,
Scale Set, credential, Docker, or host operation was performed. Issue #1
remains open and Project #2 In progress.

### Offline recovery partial-reference correction — 2026-12-04

The independent exact-head review at `c5ab9447b9c9df4ff7ee57b0ba4340328dd00a52`
identified a nonblocking P2 state-hygiene defect: if a later runner lookup
returned a malformed response and the pinned SDK panicked, recovery could
return an error while retaining a reference collected from an earlier worker.
`TestV05RecoveryDiscardsPartialReferencesOnLaterLookupPanic` reproduced the
failure before the fix. Commit `e8d5cbf121ac7adbf2ac634c42fa280eebfe023b`
collects references in a temporary map and publishes it only after every lookup
and ownership check succeeds. The targeted `TestV05Recovery` set passed 20
normal repetitions and one race run; `go vet ./...` passed in the G01 module.
A fresh independent Luna Max review of exact HEAD `e8d5cbf121ac7adbf2ac634c42fa280eebfe023b`
returned **APPROVE for offline recovery**. No broad profile was rerun.

With Go 1.27.4, external module/build caches, and proxy/checksum access disabled,
the focused commands were run from `experiments/g01-scaleset`:

```sh
go test -count=1 -run '^TestV05RecoveryDiscardsPartialReferencesOnLaterLookupPanic$' . # failed before the fix
go test -count=20 -run '^TestV05Recovery' .
go test -race -count=1 -run '^TestV05Recovery' .
go vet ./...
```

The companion finding at `paired_conditional_delete_fixture.go:31-65` and
`baseline_terminal.go:182-217` remains a provider-evidence limitation. The
fixture adapter reads the runner inventory before reading the Scale Set ETag,
then sends `If-Match` on delete. Its loopback test checks the Scale Set ETag,
but does not establish that a real provider revision changes atomically when
the runner roster changes between those operations; this race was not exercised
against a real provider. The untagged pinned SDK
still has no `ConditionalScaleSetDeleter`; the production path therefore
quarantines instead of falling back to observe-then-delete. This was triaged as
a fixture/provider limitation, not resolved by assuming ETag coverage or adding
a non-atomic fallback. Provider-side atomic cleanup remains a live gate.

The checked-in Actions cadence already keeps the full Public CI matrix to
source-affecting `main` pushes or explicit dispatch, with a bounded secret-free
PR quick check; no workflow was run or changed for this correction. No GitHub
API, runner, Scale Set, credential, Docker, or host-service operation occurred,
and live issue/Project state was not refreshed. Issue #1 remains open and
Project #2 In progress.

### G01 core requalification after recovery fix — 2026-12-04

The full local G01 `core` profile passed at source commit
`6f14bee62ce619187d094cbfb1cafd597906d6c5`, after the partial-reference
recovery correction. The exact checked-in profile command was run with the
Go 1.27.4 toolchain binary selected directly, and with build, module and
temporary caches on the external worktree volume. Go proxy and checksum
database access were disabled.

Result: exit 0, `offline experiment checks passed: 1 module(s)`. This reran the
G01 core partitions and vet against the recovery change, including the
recovery regression, tagged command fixtures, paired and terminal fixtures,
and the finite race-test partitions. The earlier focused recovery run also
passed 20 normal repetitions, one race run, and `go vet ./...`; this full core
run provides the broader affected-profile evidence. The separate `jit` profile
was not rerun because this change only affects core recovery.

No GitHub Actions workflow, GitHub API, Scale Set, runner, credential or host
service was invoked. This remains offline evidence and does not satisfy the
live trust-root, broker, provider-side conditional cleanup, runtime/isolation
or separately authorized canary gates. Issue #1 remains OPEN and Project #2
In progress.

### G01 conditional-cleanup fixture rejects ambiguous identity — 2026-12-04

The tagged loopback cleanup adapter's `PrepareScaleSetDeletion` decoded the
provider Scale Set with `json.Unmarshal` alone. The RED regression sent both
an exact duplicate `id` and a case-folded `ID`/`id`; the decoder accepted each
ambiguous response and returned a deletion fence. The adapter now applies the
shared recursive duplicate-key check before typed decoding. Unknown SDK fields
remain forward compatible, while ambiguous ownership identity fails closed.
The same read also ignored a `Body.Close()` error after receiving otherwise
valid JSON and an ETag. A second RED fixture reproduced that acceptance; the
adapter now rejects read and close errors before issuing any deletion fence.
The conditional DELETE similarly treated an HTTP 204 as complete despite a
body-close error. Its RED fixture returned nil; the adapter now reports
quarantine unless the acknowledged response also closes cleanly.

With the pinned Go 1.27.4 binary selected directly and build/module/temp caches
on the external worktree volume, with Go proxy and checksum access disabled,
the focused normal selector passed (2.074s), its race run passed (11.074s),
and `go vet -tags=g01_pair_fixture ./livecanary` passed. The normal and race
selectors covered all three new regressions, the valid conditional delete
path, and stale-ETag quarantine. The full core profile was not repeated; only
the changed tagged cleanup boundary was rerun.

Reproduction from the repository root; `GO1274` points to the direct Go 1.27.4
binary, and the `EXTERNAL_*` variables point to directories on the worktree
volume:

```sh
cd experiments/g01-scaleset
export GOTOOLCHAIN=go1.27.4 GOEXPERIMENT= GOCACHE="$EXTERNAL_GO_CACHE" GOMODCACHE="$EXTERNAL_GO_MODCACHE" GOCACHEPROG= GOAUTH=off GOPROXY=off GOSUMDB=off TMPDIR="$EXTERNAL_TMP" GOTMPDIR="$EXTERNAL_TMP"
"$GO1274" test -tags=g01_pair_fixture ./livecanary -run '^(TestPairedConditionalDeleteRejectsDuplicateScaleSetIdentity|TestPairedConditionalDeleteQuarantinesScaleSetBodyCloseFailure|TestPairedConditionalDeleteQuarantinesDeleteResponseCloseFailure|TestPairedTerminalFixtureUsesConditionalSetDelete|TestPairedTerminalFixtureRejectsReplacementBeforeConditionalSetDelete)$' -count=1
"$GO1274" test -race -tags=g01_pair_fixture ./livecanary -run '^(TestPairedConditionalDeleteRejectsDuplicateScaleSetIdentity|TestPairedConditionalDeleteQuarantinesScaleSetBodyCloseFailure|TestPairedConditionalDeleteQuarantinesDeleteResponseCloseFailure|TestPairedTerminalFixtureUsesConditionalSetDelete|TestPairedTerminalFixtureRejectsReplacementBeforeConditionalSetDelete)$' -count=1
"$GO1274" vet -tags=g01_pair_fixture ./livecanary
```

The pinned [`actions/scaleset` v0.5.0 API reference](https://pkg.go.dev/github.com/actions/scaleset@v0.5.0#Client.DeleteRunnerScaleSet)
documents `DeleteRunnerScaleSet(ctx, runnerScaleSetID int)`, an ID-only delete
method with no revision or ETag argument. This confirms that the SDK does not
provide a conditional-delete method; it does not establish whether the Actions
service honors `If-Match` on its underlying endpoint. The tagged adapter and
fixture prove only the loopback fixture's conditional behavior, not the
provider's atomicity. Do not enable production cleanup from this evidence.

No GitHub API, Scale Set, runner, credential, Docker, host service, or workflow
was invoked. Provider-side conditional cleanup and the separate live canary
gate remain unresolved.

### G01 worker Docker response close failure — 2026-12-04

The shared `liveworker.Docker.response` reader accepted a valid HTTP response
after its body returned an error from `Close()`. The RED `TestDockerResponseQuarantinesBodyCloseFailure`
returned data and status 200 with no error. The reader now treats a body-close
error like a read failure and returns `ErrRemote`; callers therefore retain an
unknown/quarantined outcome instead of recording a completed Docker effect.

With the direct Go 1.27.4 binary and build/module/temp caches on the external
worktree volume, with proxy and checksum access disabled, the focused regression
passed (0.294s), the full `liveworker` package passed normally (3.715s) and
under `-race` (7.301s), and `go vet ./liveworker` passed. The package tests use
synthetic HTTP/Unix-socket fixtures; no Docker daemon or host service was used.

Reproduction from the repository root; `GO1274` points to the direct Go 1.27.4
binary and `EXTERNAL_*` variables point to directories on the worktree volume:

```sh
cd experiments/g01-scaleset
export GOTOOLCHAIN=go1.27.4 GOEXPERIMENT= GOCACHE="$EXTERNAL_GO_CACHE" GOMODCACHE="$EXTERNAL_GO_MODCACHE" GOCACHEPROG= GOAUTH=off GOPROXY=off GOSUMDB=off TMPDIR="$EXTERNAL_TMP" GOTMPDIR="$EXTERNAL_TMP"
"$GO1274" test ./liveworker -run '^TestDockerResponseQuarantinesBodyCloseFailure$' -count=1
"$GO1274" test ./liveworker -count=1
"$GO1274" test -race ./liveworker -count=1
"$GO1274" vet ./liveworker
```

This closes an offline worker-response handling gap only. It does not qualify
the chosen Docker runtime, host capacity, resource enforcement, or trusted
worker isolation, and does not authorize canary execution.

### G01 Docker typed response field ambiguity — 2026-12-04

The RED `TestDockerCreateRejectsAmbiguousResponseIdentity` reproduced that
`encoding/json` accepts both `Id` and case-folded `ID`, choosing the latter
container identity without an error. `Docker.request` now validates names for
the exact version, daemon-info, image, image-config, and create response
structs before unmarshalling. The validator rejects duplicate/folded struct
fields while preserving case-sensitive map keys such as image labels. The
schema regression covers every registered field alias; the Create regression
also exercises the real request method and checks that no ambiguous ID escapes.

With direct Go 1.27.4 and build/module/temp caches on the external worktree
volume, with proxy and checksum access disabled, the focused regressions passed
(0.362s), the complete `liveworker` package passed normally (3.898s) and under
`-race` (7.440s), and `go vet ./liveworker` passed. Fixtures use synthetic
HTTP/Unix-socket responses only; no Docker daemon or host service was used.

Reproduction from the repository root; `GO1274` points to the direct Go 1.27.4
binary, and `EXTERNAL_*` variables point to directories on the worktree volume:

```sh
cd experiments/g01-scaleset
export GOTOOLCHAIN=go1.27.4 GOEXPERIMENT= GOCACHE="$EXTERNAL_GO_CACHE" GOMODCACHE="$EXTERNAL_GO_MODCACHE" GOCACHEPROG= GOAUTH=off GOPROXY=off GOSUMDB=off TMPDIR="$EXTERNAL_TMP" GOTMPDIR="$EXTERNAL_TMP"
"$GO1274" test ./liveworker -run '^(TestDockerResponseQuarantinesBodyCloseFailure|TestDockerCreateRejectsAmbiguousResponseIdentity|TestDockerImageJSONRejectsStructAliasesAndPreservesMapKeys|TestDockerObjectSchemasRejectEveryFoldedFieldAlias)$' -count=1
"$GO1274" test ./liveworker -count=1
"$GO1274" test -race ./liveworker -count=1
"$GO1274" vet ./liveworker
```

This hardens local response parsing only. It does not qualify a real Docker
daemon, host capacity, resource enforcement, worker isolation, or live canary
behavior; all G01 live gates remain open.

### G01 session-open response field ambiguity — 2026-12-04

The RED `TestSessionReplacementOpenRejectsAmbiguousSetEnvelope` showed that a
session-open response containing both `runnerScaleSet` and case-folded
`RUNNERSCALESET` was accepted: `encoding/json` selected the later, valid owned
set after the earlier occurrence. The response interceptor now applies the
existing recursive folded-key rejection before reading the nested set facts;
the ambiguous response fails closed before it can establish `p.nested`.

Using direct Go 1.27.4 with build/module/temp caches on `/Volumes/worktree` and
Go proxy/checksum access disabled, the focused regression passed (0.335s), the
`TestSessionReplacement*` selector passed (61.291s), the focused race test
passed (1.485s), and `go vet -tags=g01_pair_fixture ./livecanary` passed. The
tests use synthetic wire responses; no GitHub API, Scale Set, runner, Docker,
credential or host service was contacted.

Reproduction from the repository root; `GO1274` points to the direct Go 1.27.4
binary, and `EXTERNAL_*` variables point to directories on the worktree volume:

```sh
cd experiments/g01-scaleset
export GOTOOLCHAIN=go1.27.4 GOEXPERIMENT= GOCACHE="$EXTERNAL_GO_CACHE" GOMODCACHE="$EXTERNAL_GO_MODCACHE" GOCACHEPROG= GOAUTH=off GOPROXY=off GOSUMDB=off TMPDIR="$EXTERNAL_TMP" GOTMPDIR="$EXTERNAL_TMP"
"$GO1274" test -tags=g01_pair_fixture ./livecanary -run '^TestSessionReplacementOpenRejectsAmbiguousSetEnvelope$' -count=1
"$GO1274" test -tags=g01_pair_fixture ./livecanary -run '^TestSessionReplacement' -count=1
"$GO1274" test -race -tags=g01_pair_fixture ./livecanary -run '^TestSessionReplacementOpenRejectsAmbiguousSetEnvelope$' -count=1
"$GO1274" vet -tags=g01_pair_fixture ./livecanary
```

This closes a local offline parsing gap only. Authenticated production
provenance, conditional cleanup, trusted runtime/isolation/resource
qualification and the separately authorized live canary remain unresolved.

### G01 full offline profile — source head `d6bbcda7e79091d2d5cab9360c23fdba3a8df02d`

The supported G01 `all` profile passed on this exact source head and printed
`offline experiment checks passed: 1 module(s)`. This includes the reviewed
static race partitions, G01 CLI tags, the complete `g01_pair_fixture`
partitions (including session replacement and JIT/terminal/storage boundaries),
and their configured `go vet` checks. The run used direct Go 1.27.4 with build,
module and temporary caches on `/Volumes/worktree`; module proxy and checksum
access were disabled. No live GitHub API, Scale Set, runner, credential, Docker
daemon or host service was used. This is offline evidence and does not clear
any live acceptance gate.

Reproduction from the repository root; `GO1274` points to the direct Go 1.27.4
binary and `EXTERNAL_*` variables point to directories on the worktree volume:

```sh
GOWORK=off GO="$GO1274" GOTOOLCHAIN=go1.27.4 GOEXPERIMENT= GOCACHE="$EXTERNAL_GO_CACHE" GOMODCACHE="$EXTERNAL_GO_MODCACHE" GOCACHEPROG= GOAUTH=off GOPROXY=off GOSUMDB=off TMPDIR="$EXTERNAL_TMP" GOTMPDIR="$EXTERNAL_TMP" OFFLINE_EXPERIMENT_MODULE=experiments/g01-scaleset OFFLINE_EXPERIMENT_PROFILE=all bash scripts/check-offline-experiments.sh
```

### G01 App installation scope recheck — 2026-12-07

After account reauthentication, read-only GitHub Settings inspection confirmed
that the dedicated organization runner-management App is installed and has
`Repository access: No repositories`. The organization installation listing via
`gh` reports only `organization_self_hosted_runners: write`, no subscribed
events, and `repository_selection: selected`. This matches the preparation
record: this App is organization-scoped and has no repository permission.

The organization listing also shows a distinct workflow-dispatch App with
`actions: write`, `metadata: read`, no subscribed events, and
`repository_selection: selected`. The `gh` response does not identify which
repositories are selected for that installation, so its inclusion of the
private canary target remains unverified. No App permission, installation,
repository selection, workflow, runner, Scale Set, or host setting was changed.
No App token or private key was created or used, and no workflow or canary was
dispatched.

This confirms the runner-management App's current organization-only scope; it
does not establish dispatch-App repository inclusion, broker credential
provenance, broker-only execution, production trust roots, provider-side
conditional cleanup, trusted runtime/isolation/resource qualification, or
live-canary acceptance. Issue #1 remains OPEN and Project #2 remains In
progress.

### G01 private canary readiness recheck — 2026-12-07

Read-only `gh` CLI checks refreshed the private target state. Runner group #3
selects only the target repository, blocks public repositories, and has
`restricted_to_workflows: true` with `selected_workflows: []`; its runner list
is empty. The protected `main` branch currently points to
`3b6cbbdf774d095ba5bb1e95842b2c2722869cdc`. Its only file under
`.github/workflows` is `canary-runner.yml` (`workflow_call` only); the manual
`workflow_dispatch` caller is absent. The runner-group allowlist therefore
admits no workflow.

The repository environment list contains only `copilot`, with no protection
rules. The inactive caller template references a separate
`g01-canary-approval` environment that is not present; GitHub would not inherit
the required reviewer protection by creating it implicitly. The current
workflow-run inventory contains four successful Copilot review runs and no
G01 canary run.

No workflow, runner-group policy, environment, runner, credential, Scale Set,
or host setting was changed. No workflow was dispatched. The protected caller,
non-empty exact workflow allowlist, approval environment, dedicated trusted
runtime, provenance/trust-root authority, broker-only execution,
provider-side conditional cleanup, and separate concrete canary authorization
remain unresolved. Issue #1 stays OPEN and Project #2 stays In progress.

### G01 Scale Set release pin recheck — 2026-12-07

The read-only `gh release list --repo actions/scaleset --limit 20` result still
identifies `v0.5.0` as the latest release; the next release is `v0.4.0`. The
upstream `v0.5.0` tag resolves to commit
`af394d86c0d5024225238b0209043c70193bcfe6`, matching the selected ADR source.
The G01 module remains pinned to Go `1.27.4` and
`github.com/actions/scaleset v0.5.0`, with both module checksums recorded in
`go.sum`. The selected high-level listener plus independent reconciliation
decision is unchanged.

This refreshes release and source-pin evidence only. The SDK's ID-only Scale
Set deletion still lacks a proven server-side conditional fence; cleanup stays
quarantined. It does not close the live trust, runtime, or canary gates.

### G01 private approval environment entitlement recheck — 2026-12-07

Read-only `gh` queries confirm `1XP-Inc` is on GitHub Team and the private
canary repository's only environment is `copilot`, with no protection rules.
The inactive caller references `g01-canary-approval`, which is not configured.
GitHub documents that required-reviewer protection is unavailable for private
repositories on Free, Pro, and Team plans
([environment plan rules](https://docs.github.com/en/actions/how-tos/deploy/configure-and-manage-deployments/manage-environments)).
Creating the referenced environment would therefore not gate the caller.

Keep the caller uninstalled until a separately reviewed, trusted approval path
prevents Scale Set creation, runner provisioning, and broker credential use
until it verifies the exact workflow run, actor, caller commit, callee, and
phase. Existing offline run-bound approval fixtures do not prove production
trust-root provisioning or this live gate. No repository setting, workflow,
runner, Scale Set, credential, or host service was changed; no canary was
dispatched. Issue #1 remains OPEN and Project #2 remains In progress.

### Out-of-scope App screenshot — 2026-12-08

The supplied screenshot was for `1xp-inc-g01-dispatch` and
`1XP-Inc/gh-runnerd-canary`. It is outside G01 scope and is not evidence of
G01 App or repository access. The user later clarified that G01 work and
resources are all under `1XP-AI`; do not use or change the `1XP-Inc` App for
this goal. No App setting was changed by this check.

No workflow was dispatched. Issue #1 remains OPEN and Project #2 remains In
progress.

### G01 canary execution readiness recheck — 2026-12-08

Read-only `gh` checks confirm issue #1 remains OPEN and Project #2 remains In
progress. Runner group #3 (`gh-runnerd-canary`) is selected-repository-only,
blocks public repositories, and requires workflow restrictions, but its
`selected_workflows` list is empty. The private target currently exposes one
G01 workflow, `canary-runner.yml`; its source describes a preparation-only
`workflow_call` callee and says that no manual caller is installed. The only
other workflow entry is Copilot. The repository has only the `copilot`
environment, with no protection rules. The runner-group runner inventory is
empty, and the current G01 callee workflow-run inventory is also empty.

The Dispatch App's selected repository resolves only its installation-scope
question. It does not make the runner group admit a workflow, supply an
environment approval gate, or provide production controller provenance and
broker authority. GitHub's current Team-plan limitation for private-repository
required reviewers is recorded above. No GitHub setting, workflow, runner,
Scale Set, credential, or host service was changed, and no workflow was
dispatched. Issue #1 remains OPEN and Project #2 remains In progress.

### Out-of-scope App actor identity lookup — 2026-12-08

The prior `gh api` lookup resolved metadata for the out-of-scope
`1xp-inc-g01-dispatch` App owned by `1XP-Inc` and its bot account. These facts
do not identify or authorize the G01 runner-management App in `1XP-AI` and are
not acceptance evidence for this goal.

No App token was minted and no workflow was dispatched. No GitHub setting or
host resource was changed. Issue #1 remains OPEN and Project #2 remains In
progress.

### G01 Scale Set SDK pin freshness — 2026-12-08

Read-only `gh release list --repo actions/scaleset` still identifies `v0.5.0`
as the latest release. The upstream `v0.5.0` tag resolves directly to commit
`af394d86c0d5024225238b0209043c70193bcfe6`. The G01 module remains pinned to
Go `1.27.4` and `github.com/actions/scaleset v0.5.0`; both module checksums are
present in `go.sum`. This refreshes the supported SDK pin only. The SDK's
ID-only Scale Set deletion does not establish an atomic provider freshness
fence, so cleanup remains quarantined and no live execution is authorized.

### G01 production cleanup escape-hatch audit — 2026-12-08

Static source review found no unguarded production Scale Set deletion path.
The untagged `SDKAPI` exposes neither an unconditional delete method nor
`ConditionalScaleSetDeleter`; driver cleanup and paired-terminal admission
quarantine when the conditional interface is absent. The only implementation
is in `paired_conditional_delete_fixture.go`, guarded by
`g01_pair_fixture && !g01_worker`, and its URL validator accepts loopback only.
The negative SDKAPI surface test is in `sdk_conditional_cleanup_test.go` and is
excluded from the fixture-tagged build. These checks establish repository
fail-closed behavior only; the fixture's `If-Match` handling does not prove
Actions Service atomicity. Provider-side conditional deletion remains
unverified, so production cleanup remains unavailable.

### G01 canary repository and App identity reconciliation — 2026-12-09

After GitHub CLI reauthentication, read-only checks confirm the active `gh`
account is `jjangg96`. Runner group #3 (`gh-runnerd-canary`) currently selects
only the private `1XP-AI/gh-runnerd-canary` repository, blocks public
repositories, and restricts jobs to
`.github/workflows/canary-runner.yml@e9bc03f29f5c69dec5526bb79f87e62f8851cb58`.
Its runner inventory is empty. The `1XP-AI/gh-runnerd-canary` workflow inventory
has five active workflows, including `canary-runner.yml`; the queried run
inventory for that workflow is empty.

The private repository's `main` commit is
`3b555b3398fbb2b989df51b031681f95b13a6e33` and reports `protected: false`.
The `canary.yml` caller at `main` invokes the selected callee by full SHA. That
callee requires `github.ref_protected == true` and the exact caller path/ref, so
the current caller cannot satisfy its job guard. The repository has no Actions
environments. Read-only branch-protection and repository-ruleset checks report
that the current private plan does not support those controls; organization
rulesets require Team. The organization remains on Free, and the user has
directed that its plan not be upgraded and this repository stay private. Do not
remove the fail-closed guard or dispatch this caller as a workaround; a
plan-compatible, independently reviewed caller-authorization path is required.

The user clarified that all G01 resources belong to `1XP-AI`; `1XP-Inc` is
unrelated. The supplied link identifies `1xp-gh-runnerd-test`. Read-only `gh`
metadata reports that App is owned by `1XP-AI` and has only
`organization_self_hosted_runners: write`. The `1XP-AI` installation inventory
confirms that this App is installed in the target organization with selected
repository mode.

This is the G01 runner-management App and matches the documented
`organization-only` management scope in
[`g01-organization-management-scope.md`](g01-organization-management-scope.md):
the token requests only runner-management write, omits repository selectors
and metadata permission, and relies on the exact runner-group and
group-repository checks to bind it to the private target. Do not add a
repository permission or use the unrelated `1XP-Inc` App. The installation's
selected-mode label does not disclose its repository list, but the
organization-only flow does not enumerate installation repositories.

This corrects the earlier interpretation that the `1XP-Inc` App was required
in `1XP-AI`. No App setting was changed, no workflow was dispatched, and no
runner, Scale Set, credential, or host service was touched. The runner group
still has zero registered runners. The currently selected
`canary-runner.yml` workflow has no run. The Actions history also contains a
historical `G01 private protocol canary` run (#35095628204) from 2026-09-16;
its successful `runner-baseline` job used a self-hosted macOS ARM64 runner and
does not qualify the currently selected Linux ARM64 workflow or Scale Set
delivery/acquisition/drain acceptance.

This same-day read supersedes the repository, workflow-selection, and workflow
inventory details in the earlier “G01 canary execution readiness recheck” above.
No App or runner-group setting was changed, no workflow was dispatched, and no
runner, Scale Set, credential, or host service was touched. Issue #1 remains
OPEN and Project #2 remains In progress. The correct G01 runner-management App
is already installed in `1XP-AI`; no App installation or operation in another
organization is part of this goal. Production trust-root, runtime/isolation,
provider-conditional-cleanup, and the exact authorized live-canary gates still
require evidence.

### 1XP-AI dispatch-App caller proposal — offline contract — 2026-12-09

The private Free-plan target cannot satisfy the current `github.ref_protected`
guard, and the existing `1xp-gh-runnerd-test` App in `1XP-AI` has only
`organization_self_hosted_runners: write`. An inactive alternative is recorded
in `experiments/g01-canary-assets/canary-dispatch-app.proposal.yml.template`
and `canary-runner-dispatch-app.proposal.yml.template`. Both require the
`1XP-AI/gh-runnerd-canary` repository, `workflow_dispatch` on `main`, the exact
caller path, a rendered dispatch-App bot ID, and `run_attempt == 1`; the caller
requires a reviewed full-SHA callee reference and grants no `GITHUB_TOKEN`
permissions.
The callee retains the selected runner group, fixed label, bounded inline
checks, and heartbeat. The existing protected-ref templates and remote
workflow remain unchanged.

TDD: an initial focused test attempt failed to compile because of an unused
test variable; after correcting the test, the behavioral regression failed for
the missing actor binding and then for the missing first-attempt guard. The
focused `scripts` selection now passes with Go 1.27.4. `actionlint` passes with
only the expected private custom-label diagnostic ignored. The exact commands
and local candidate limits are recorded in the asset README. This evidence is
static only: no dispatch App has been created or installed, its bot identity is
unknown, no App-backed dispatch implementation exists, and no independent
review has approved replacing branch protection. No workflow, runner, Scale
Set, credential, or host service was changed or operated. Do not install or use
the proposal until the exact caller authorization design is independently
reviewed and separately authorized. G01 and its issue/Project state remain open
and In progress pending all live acceptance criteria.

### G01 1XP-AI Project scope synchronization — 2026-12-09

Read-only `gh` checks reconfirmed issue #1 is OPEN and Project #2 is In progress.
The Project Goal field contained a stale `1XP-Inc` runner reference, so it was
replaced with the current G01 scope and evidence summary. All active G01
resources are under `1XP-AI`; `1XP-Inc` is unrelated and out of scope.

The private `1XP-AI/gh-runnerd-canary` `main` remains unprotected at
`3b555b3398fbb2b989df51b031681f95b13a6e33`. Runner group #3 selects only that
repository, blocks public repositories, and permits only
`canary-runner.yml@e9bc03f29f5c69dec5526bb79f87e62f8851cb58`; its runner
inventory is empty. The target's `canary-runner.yml` run inventory is empty.
The installed `1xp-gh-runnerd-test` App in `1XP-AI` has only
`organization_self_hosted_runners: write`. No dispatch App or App-backed
dispatcher exists; the local dispatch templates remain inactive and
unreviewed.

Only the Project Goal text was updated. No issue state, App, repository, runner
group, workflow, runner, Scale Set, credential, or host service was changed or
used. The current supported offline pin remains Go `1.27.4` and
`github.com/actions/scaleset v0.5.0`, using a high-level listener with
independent reconciliation. Production provenance/trust-root authority,
broker-only execution, provider-atomic cleanup, trusted Linux ARM64
runtime/isolation/resource/JIT qualification, and separate exact-canary
authorization remain open. The issue stays OPEN and Project #2 stays In progress.

### 1XP-AI App permission and installation update — 2026-12-16

The user approved the permission update to the existing `1XP-AI` App
`1xp-gh-runnerd-test` and confirmed saving its installation repository access.
Read-only GitHub CLI output reports installation `159941845` with permissions
`actions: write`, `metadata: read`, and
`organization_self_hosted_runners: write`; `repository_selection` is
`selected`, and the installation update timestamp is `2026-12-16T19:31:40+09:00`.
The supplied post-save installation screenshot shows exactly two selected
repositories: `1XP-AI/gh-runnerd` and `1XP-AI/gh-runnerd-canary`.

The public App-bot profile lookup returned `1xp-gh-runnerd-test[bot]`, ID
`326329558`. This is App metadata, not proof that an Actions workflow run has
that `actor.id`; an exact run observation is still required. The installation
now grants Actions write to both selected repositories and organization-wide
self-hosted-runner management write. This combined authority is broader than a
canary-only dispatch App and must receive independent security review before
any key/token is minted or dispatch path uses it. No private key or
installation token was created, and no workflow was dispatched.

Current read-only target checks still show:

- The private canary `main` is at
  `3b555b3398fbb2b989df51b031681f95b13a6e33` and is unprotected. The private
  Free-plan target has no Actions environments.
- Runner group #3 is selected-only for `1XP-AI/gh-runnerd-canary`, blocks public
  repositories, restricts workflows, and has zero registered runners. Its
  exact workflow allowlist was not independently enumerated in this pass.
- The repository currently exposes the `canary.yml` caller and
  `canary-runner.yml` reusable workflow. The reusable workflow run inventory is
  empty. The caller inventory contains only historical run `35095628204`,
  triggered by `jjangg96` at
  `b6a67d8d1485672ee90ec91c2797588c854c309d`; it is not a current Linux ARM64
  Scale Set qualification.

The current caller/callee remains unusable for acceptance because `main` is
unprotected while the callee requires `github.ref_protected == true`. Do not
remove that guard or dispatch as a workaround. The App update does not establish
authenticated production provenance/trust roots, broker-only execution,
provider-atomic cleanup, current trusted runtime/isolation/resource/JIT
qualification, or authorization for the exact live canary. Issue #1 remains
OPEN and Project #2 remains In progress.

### Independent review of combined App dispatch authority — 2026-12-16

Read-only independent Luna Max review of the saved App installation and
inactive dispatch proposal returned **REJECT** for using the existing combined
App as the dispatch principal, and **HOLD** on the proposal for offline design
only at repository head
`7da4f264fb8f22812b97e83ea333cb33cacbd2fb`. It identified two P1 blockers:

1. The same App key carries Actions write and organization-wide
   self-hosted-runner management write. Narrowing an installation token for one
   request does not remove the key holder's ability to mint authority for the
   broader installation; no separately enforced key custodian or token issuer
   exists.
2. The caller is on mutable `main`. `workflow_ref` binds a ref/path, not the
   immutable caller commit. Before any runner-management, Scale Set or JIT
   operation, the trusted controller must bind the exact run ID, caller commit
   and path, reviewed callee SHA and observed actor to prior approval.

The safe dispatch design therefore requires a separate `1XP-AI` App limited to
the private canary repository, `Actions: write`, and required metadata read,
with no organization runner-management permission. This is an offline design
requirement only: no additional App, private key, token, dispatcher or workflow
run was created. The existing combined App remains installed but must not be
used for dispatch. Its public bot profile ID is not a substitute for an exact
workflow run's observed `actor.id`.

The existing `github.ref_protected` guard remains fail-closed because the
private Free-plan target's `main` is unprotected. Do not remove the guard or
dispatch around it. Review did not change GitHub settings, credentials,
workflows, runners or Scale Sets. Issue #1 remains OPEN and Project #2 remains
In progress; a concrete live experiment still needs its separate authorization
after the design and trust, runtime, provenance and cleanup gates are ready.

### Full-candidate independent review — 2026-12-16

Independent Luna Max reviewed candidate
`7da4f264fb8f22812b97e83ea333cb33cacbd2fb` against
`origin/main` `e4aa99ba01ea4e2cb54b7c8f483affc57176adda` (61 commits). Verdict:
**HOLD for G01 live acceptance**; no P0/P1 source exploit was reproduced
offline. The caller/App provenance, conditional cleanup, and worker
isolation/credential qualification remain live P1 gates and are described
above. Keep the workflow fail-closed and the goal OPEN / In progress.

The review also raised a P2: `SDKAPI.CreateScaleSet` returned the pinned SDK
DTO without checking the exact create response. A later strict owned read
quarantined before session/JIT, limiting the impact to possible orphaned
resources, so this did not block offline PR readiness by itself. The local
follow-up now captures the single approved create request, validates its
bounded body, strictly rejects duplicate/case-folded response keys, and checks
the captured identity against the SDK DTO before returning it. The new
regression test reproduced the gap: duplicate `id` and case-folded `ID` both
returned SDK ID 8 before the fix; the focused selector passed after the fix.
The full `experiments/g01-scaleset` module suite (`go test ./... -count=1`)
also passed with Go 1.27.4; both Go caches were directed under
`/Volumes/worktree`. These checks are offline only; exact-head independent
review, PR quick checks, and all live gates remain outstanding.

The P3 source-text YAML test limitation is recorded, not treated as provider
execution evidence. The reviewer also confirmed that the other previously
reported discovery, owned-ID, session-envelope, Docker aliasing, and recovery
reference cases have focused coverage. No full suite, GitHub write, credential,
workflow dispatch, Scale Set, runner, or host operation was performed by that
review. This record does not satisfy live acceptance.

### Private caller to public reusable callee alternative — 2026-12-16

Read-only review considered keeping the private Free-plan
`1XP-AI/gh-runnerd-canary` caller while calling a public reusable workflow in
`1XP-AI/gh-runnerd` at a full commit SHA. GitHub documents private callers using
public reusable workflows when repository and organization Actions policy
allows it; the reusable-workflow reference can use a full SHA. The `github`
context in a called workflow still describes the caller. Organization runner
groups can restrict repository access and pin reusable workflows in their
workflow allowlist, and the workflow-run REST response example exposes
`referenced_workflows` entries with path and SHA. These facts make the route
technically plausible; they do not qualify it for G01.

Independent Luna Max review returned **HOLD**. The current G01 contract does
not accept the proposed cross-repository callee:

- `experiments/g02-auth/handoff/handoff.go` requires the v2 callee repository
  to equal the caller repository. `handoff/group_policy.go` also requires the
  allowlisted workflow to be under the caller repository, and
  `handoff/policy.go` selects only that same-repository relationship.
- The current same-repository v2 broker path does bind the invoked callee in
  offline source: `broker_workflow_observer.go` requires exactly one
  `referenced_workflows` entry matching the compiled callee path and SHA, and
  `broker_workflow_provenance.go` signs that selected callee into the receipt.
  The controller independently selects its compiled grant and verifies the
  signed handoff before invoking the create driver. This proves the current
  source contract for the same-repository case; it does not authorize a
  cross-repository callee or qualify production trust-root custody and live
  GitHub behavior for that proposed route.
- The lower-level `experiments/g01-scaleset/livecanary/sdk.go` and
  `observer_http.go` verify caller run fields but do not themselves decode or
  compare `referenced_workflows`. The create driver does not call that REST
  `VerifyRun` method before its create effect; the signed broker handoff is the
  source-level approval gate in the selected experiment path. The separate
  `livecanary/probe.go` verifies the associated run when a `JobAvailable`
  message is observed, before ACK and acquisition.
- Runner group #3 currently selects only the private canary and blocks public
  repositories, but its exact workflow allowlist was not independently
  enumerated. No public `workflow_call` callee or exact candidate SHA has been
  reviewed for this route.

The caller context means `github.ref_protected` remains false for the current
unprotected private `main`, even when the called workflow is pinned. Keep the
existing fail-closed guard. Do not dispatch or configure the group as an
experiment to discover provider behavior without separate concrete
authorization. Before reconsidering this route, the reviewed contract must
explicitly bind the private caller to the exact cross-repository callee and
preserve the observed path/SHA check through the broker receipt and controller
grant. Production trust-root custody, live provider behavior, exact
runner-group behavior, runner allocation ordering,
runtime/isolation/resources, conditional cleanup and separate live-canary
authorization remain open.

References: [reusable workflow access and caller context](https://docs.github.com/en/actions/reference/workflows-and-actions/reusing-workflow-configurations),
[workflow contexts](https://docs.github.com/en/actions/reference/workflows-and-actions/contexts),
[runner-group workflow restrictions](https://docs.github.com/en/actions/how-tos/manage-runners/self-hosted-runners/manage-access),
and the [workflow-run REST response](https://docs.github.com/en/rest/actions/workflow-runs).

This was documentation-only evidence work. It changed no App, permission,
repository policy, workflow, runner group, credential, Scale Set, runner or
host service; no workflow was dispatched. G01 remains OPEN / Project In
progress.

### Canary runner-group and caller pin readback — 2026-12-16

A later read-only `gh` API readback supersedes the earlier note that the group
workflow allowlist had not been enumerated:

- Organization runner group #3 (`gh-runnerd-canary`) is `selected`, blocks
  public repositories, and restricts use to workflows. Its selected repository
  is only `1XP-AI/gh-runnerd-canary`; the selected workflow is exactly
  `1XP-AI/gh-runnerd-canary/.github/workflows/canary-runner.yml@e9bc03f29f5c69dec5526bb79f87e62f8851cb58`.
  The group currently has zero registered runners.
- The private canary repository's `main` is at
  `3b555b3398fbb2b989df51b031681f95b13a6e33` and reports `protected: false`.
  Its `canary.yml@main` calls the same `canary-runner.yml` at the exact SHA
  allowed by group #3. The reusable workflow's runner-job condition requires
  the caller run to be `workflow_dispatch` from the exact private repository
  and caller workflow ref, and
  `github.ref_protected == true` before its runner job can proceed.
- Read-only requests for `main` branch protection and repository rulesets both
  returned HTTP 403 with GitHub's message to upgrade to Pro or make the
  repository public. This private repository currently cannot provide the
  protected-ref signal required by the workflow under its observed plan.

Keep the `github.ref_protected` check. Do not dispatch or loosen runner-group
policy to test around this plan restriction. The next live-canary path needs an
eligible protected caller and a matching reviewed workflow/group policy, plus
the separate concrete execution authorization. This readback performed no
workflow dispatch, runner, Scale Set, credential, App or host-service action.
G01 remains OPEN / Project In progress.

References: GitHub's [runner-group REST API](https://docs.github.com/en/rest/actions/self-hosted-runner-groups)
returns the `selected_workflows` policy; its [reusable-workflow documentation](https://docs.github.com/en/actions/reference/workflows-and-actions/reusing-workflow-configurations)
defines caller context for called workflows.

### Exact-run approval as a private Free-plan guard replacement — 2026-12-16

Independent read-only `gpt-5.6-luna` max review of source commit
`a89a64007dae5d60b720f67997d9363f6de01508` (tree
`7deca70b488b4909d08fe30392524238c813c974`, identical to `origin/main`
`e9c3d2f238d8059ef1688ab1f5b3ff8b3ea91cb7`) returned **HOLD** on replacing
`github.ref_protected == true` with exact-run broker approval. The source
already verifies substantial run identity before sensitive effects:
`broker_workflow_observer.go:67-95,134-160` checks the approved run ID, actor,
head SHA, branch, event, status, attempt, private same-repository identity,
and exact reusable-callee path/SHA. `broker.go:417-419,595-601` verifies
workflow provenance before management-token use and again immediately before
controller handoff. `livecanary/driver.go:604-633` creates the Scale Set only
after that handoff.

The review found these remaining proof gaps:

- `WorkflowRunID` is supplied in the controller approval
  (`livecanary/driver.go:26-49`). No dispatch component captures a specific
  dispatch result and durably binds that run ID to prior authorization. The
  public `RunBroker` compatibility entry remains inert (`broker_entry.go:313-315`).
- The run observer compares the approved `WorkflowSHA` with the run's
  `head_sha`. The workflow `path` suffix is accepted as any syntactically valid
  ref; it does not establish the immutable commit that supplied the caller
  workflow definition (`broker_workflow_observer.go:19-48,67-70`).
- The G01 listener verifies run identity at `JobAvailable` before ACK and
  acquisition (`livecanary/probe.go:76-88`), but that occurs after Scale Set
  creation and does not repeat the exact `referenced_workflows` callee check
  at that boundary.
- The local caller template contains an unconfigured GitHub-hosted approval
  environment job (`experiments/g01-canary-assets/canary.yml.template:21-44`).
  It is not a provisioned authorization gate. The current remote caller has no
  verified environment approval; a queued workflow alone is not proof that no
  runner can execute before broker authorization.

Keep the existing protected-ref guard. Before proposing its removal, implement
and independently review a dispatch-to-approval protocol that binds the exact
caller-definition commit and path, dispatch result/run ID, actor, ref, attempt,
and selected callee SHA before any runner-management, Scale Set, JIT, or worker
effect. It must also prove the ordering against the actual selected workflow
and runner-group policy. No such dispatcher or production trust-root path is
currently implemented; the saved combined App remains rejected as a dispatch
principal. This review does not qualify the workflow, group, or runtime and
authorizes no live operation. Issue #1 remains OPEN and Project #2 remains In
progress.

### Default runner-group access to the private canary — 2026-12-16

Read-only `gh` API inventory after the App installation update found an
additional shared-runner boundary:

- Organization runner group #1 (`Default`) has `visibility: all`,
  `allows_public_repositories: false`, and `restricted_to_workflows: false`.
  It contains one online, idle macOS runner. GitHub documents `all` as access
  for all repositories; the target canary repository is private.
- Group #3 remains selected for only `1XP-AI/gh-runnerd-canary`, restricted to
  the single reusable workflow SHA recorded above, and has zero runners.
- The current canary caller has only one reusable-workflow job, which selects
  group #3. The callee's protected-ref condition currently fails closed on the
  unprotected `main`, and the workflow-run inventory is empty. No current run
  used the Default runner.
- Because the canary repository can also access the unfiltered Default group,
  an unreviewed workflow change could add another job that targets an existing
  shared self-hosted runner. Pinning the reusable callee in group #3 does not
  constrain jobs scheduled through group #1.

Preserve the Default group and its existing runner; do not change its
organization-wide visibility or dispatch the canary as a workaround. Any
plan-compatible caller design must account for the Default-group path as well
as bind immutable caller code before a runner can receive a job. This is
read-only evidence; no group, runner, workflow, credential, or host state was
changed. Issue #1 remains OPEN and Project #2 remains In progress.

Reference: GitHub's [runner-group REST API](https://docs.github.com/en/rest/actions/self-hosted-runner-groups)
defines `visibility: all` as access for all repositories and exposes the
workflow restriction independently from repository visibility.

### Local fail-closed check for additional visible runner groups — 2026-12-16

The offline Scale Set controller preflight now lists runner groups visible to
the target repository and requires the response to contain exactly the
approved group ID. Both the repository-scoped and organization-only management
credential paths apply this check. After inventory/discovery, the create path
repeats the complete preflight outside the journal lock and immediately before
entering the serialized create effect. A failed recheck is rejected before the
durable create intent and does not call the create API. Keeping the read outside
the journal lock lets an adapter inspect or append journal observations without
deadlocking the driver.

Offline regression coverage establishes the checks and lock boundary:
`TestPreflightRejectsAdditionalVisibleRunnerGroups` rejects the observed
Default-plus-canary visibility under both credential scopes;
`TestCreateRechecksPreflightImmediatelyBeforeCreate` injects a policy change
at the final recheck and confirms that no create call occurs; and
`TestCreateFinalPreflightCanReadJournal` and
`TestCreateFinalPreflightCanAppendJournalAndRejectsChangedHistory` exercise
journal re-entry and fail closed if the history changes at that boundary. The
tagged `g01_pair_fixture` helper, acquisition-loss, drain, ACK-boundary, and
separate broker-process partitions passed with `-race`. The command fixtures
route the new SDK preflight through the G01 controller server and assert its
query and operation order. `processBrokerHTTP` is the separate G02 broker
transport; the broker's own exact group-policy check does not make the new
repository-visible-groups request. The complete
`experiments/g01-scaleset` module suite passed with Go 1.27.4. Go build and
module caches were directed to `/Volumes/worktree`.

This only gates this controller's Scale Set creation. It neither changes
GitHub runner-group policy nor prevents another workflow job in the canary
repository from targeting the shared Default group. GitHub policy can also
change after the final read and before the create request; the API offers no
atomic condition coupling that read to creation.

Read-only `gh` checks after the owner saved the existing `1XP-AI` App
installation settings confirmed runner group #3 is selected for only the private
`gh-runnerd-canary` repository and restricted to
`canary-runner.yml@e9bc03f29f5c69dec5526bb79f87e62f8851cb58`; it currently has
zero registered runners. The repository also sees organization runner group #1
(`Default`), whose visibility is `all` and whose workflow restriction is off.
The selected callee workflow has no recorded runs. GitHub returned HTTP 403
when branch-protection state was read, explaining that this private repository
needs GitHub Pro or must be public; keep the `github.ref_protected` guard.
The owner-reported App setting change was not written by this code change. No
workflow was dispatched, and no Scale Set, runner, credential or host-service
operation was performed. Issue #1 remains OPEN and Project #2 remains In
progress.

### G01 source-shape and runner-group recheck — 2026-12-17

Read-only `gh` CLI checks confirm the private canary's default branch is
`main`. Its visible runner-group response contains both group #1 (`Default`,
`visibility: all`, `default: true`, workflow restrictions off) and group #3
(selected-only and workflow-restricted). The local preflight accepts only the
single approved group ID; the live response therefore must fail before the
approved-group detail check or Scale Set create. This preserves the current
Default policy and runner.

The focused regression test for the existing fail-closed boundary,
`TestPreflightRejectsAdditionalVisibleRunnerGroups`, passed. The final-create
recheck test, `TestCreateRechecksPreflightImmediatelyBeforeCreate`, also passed.
No live preflight or create request was sent.

PR #202 at `e534517cd66492a1cd4a0c326af00301e36361e5` was a Draft that accepted
a bare workflow-run `path`. A new negative test reproduced that the bare path
was accepted even though it omits the workflow-definition ref. The matcher now
rejects a missing suffix. The focused path, actor, run-state, visible-group,
and final-create tests passed with Go 1.27.4; Go build and module caches were
kept on the external work volume. This restores a fail-closed response-shape
check; it does not prove an immutable caller-definition commit. GitHub
documents that `workflow_dispatch` uses the last commit of the selected ref
while the workflow file must exist on the default branch, so `head_sha` alone
is not a general caller-definition proof. Keep PR #202 Draft and do not merge
until that source binding is independently established. The full
`experiments/g01-scaleset` module suite (`go test ./... -count=1`) also passed
with Go 1.27.4 and external build/module caches.

No runner-group, App, workflow, runner, Scale Set, credential, or host-service
state was changed, and no workflow was dispatched. The issue remains OPEN and
Project #2 remains In progress. See GitHub's
[workflow_dispatch event contract](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows#workflow_dispatch)
and [workflow-run REST API](https://docs.github.com/en/rest/actions/workflow-runs#get-a-workflow-run).

### Immutable workflow-source binding candidate — 2026-12-17

The REST run observer cannot establish immutable workflow-source identity from
`path`, `head_sha`, and `head_branch` alone. The workflow-run `path` may be bare
or may include a mutable `@<definition-ref>` suffix. A read-only `gh api`
inspection of a previously recorded historical canary run returned a bare
`.github/workflows/canary.yml` path and an empty `referenced_workflows` array;
that completed baseline run is not current canary acceptance. Separately,
`workflow_dispatch` associates `GITHUB_SHA` with the last commit on its selected
ref. Neither response shape nor selected-ref SHA proves that the workflow
definition itself came from the approved commit. PR #202 currently rejects a
bare path fail-closed, so it will not accept that observed response shape; this
does not close the source-provenance gate.

An offline design candidate is a broker-verified GitHub OIDC identity token
presented by a short-lived admission job before any runner-management or
Scale-Set effect. The broker would validate the fixed GitHub issuer and a
request-specific audience, signature and time claims, then bind the approved
repository ID, run ID and attempt, actor ID, ref, workflow ref and
`workflow_sha`. For the selected reusable-workflow path, it would also require
the exact approved `job_workflow_ref` and `job_workflow_sha`. GitHub documents
`workflow_sha` as the workflow-file commit and `job_workflow_sha` as the
reusable-workflow-file commit. The existing signed broker receipt and durable
admission ledger would bind that verified identity to the exact G01 request;
missing claims, wrong commits, wrong audience, expired tokens and replayed run
attempts must refuse before credential access or provider effects. Raw OIDC
tokens must not enter logs, journals, worker environments or repository data.

This is a proposed offline contract, not a verifier implementation, trust-root
approval, production provenance proof, or authorization to request an OIDC
token. Signature-key discovery/rotation, issuer trust, audience policy,
replay-state durability and credential custody still need an independently
reviewed implementation. OIDC admission also does not constrain arbitrary
workflow jobs that bypass the broker and target the repository-visible Default
group. Because Default group #1 remains `visibility: all` with workflow
restriction disabled, and the private canary's branch protection is unavailable
under its current plan, no canary job is safe to dispatch while preserving the
existing Default group unchanged. Keep that group and its runner untouched;
do not treat this OIDC proposal as clearing the live gate. Issue #1 remains
OPEN and Project #2 remains In progress.

References: GitHub's [OIDC claim reference](https://docs.github.com/en/actions/reference/security/oidc)
defines `workflow_sha`, `job_workflow_sha`, `repository_id`, `run_id`,
`run_attempt`, and `actor_id`; the [workflow_dispatch contract](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows#workflow_dispatch)
defines the selected-ref SHA behavior. No workflow, group, runner, Scale Set,
credential, or host-service state was changed, and no token was requested.

An independent `gpt-5.6-luna/max` review found the claim distinction and
historical bare-path observation accurate, but returned **HOLD for G01
acceptance and live execution**. Exact issuer/signature/audience/freshness and
workflow-identity validation, durable replay binding, and enforcement before
credential/provider effects have not been implemented. The review also
confirmed that OIDC admission cannot block a separate workflow job from
targeting visible Default group #1. The documentation is a candidate contract,
not proof that its controls exist.

### V2 preflight requires the pinned reusable callee — 2026-12-17

The v2 controller preflight now reads the approved workflow run with the
verification token before repository or runner-group policy reads. It requires
exactly one `referenced_workflows` entry whose `path` is the approved
`repository/workflow@<full-SHA>` and whose resolved `sha` is that same commit.
The observer follows the existing broker contract and accepts only `path` and
`sha` in that entry. GitHub's general response example also permits optional
`ref` metadata; if it appears on a pinned run, this version fails closed until
the broker and observer contract are revised together. Missing references,
mutable or mismatched paths, a different SHA, multiple entries, duplicate or
case-aliased keys, and unknown entry fields are rejected. The top-level
workflow-run response remains forward-compatible. GitHub documents the
response shape in its [workflow-run REST API](https://docs.github.com/en/rest/actions/workflow-runs#get-a-workflow-run).

`TestVerifyRunRequiresExactPinnedReusableWorkflowReference` covers the wire
matcher. `TestV2PreflightRejectsMissingCalleeBeforeRunnerGroupLookup` confirms
that a missing pinned callee stops preflight after the run GET, before any
runner-group read. `TestControllerExactGroupPolicyPreflight` covers the
successful and rejected policy paths. The full local G01 module suite passed
with Go 1.27.4 using the external `/Volumes/worktree` build and module caches.

This binds only the observed reusable callee SHA. It does not establish the
immutable caller workflow commit or authenticated caller provenance, and it
does not qualify a live canary. The previously observed historical run had an
empty reference list and would still be rejected. Default group #1 and its
runner were not read or changed for this code update; no workflow, runner,
Scale Set, credential, or host-service operation occurred. Keep issue #1 OPEN
and Project #2 In progress.

### V2 workflow-run preflight scope and local verification — 2026-12-17

Review found that the v2 Scale Set preflight performs a read-only GET of the
approved workflow run before repository and runner-group policy reads, but the
JIT-boundary and session-replacement request scopes permitted only the latter
reads. Those paths therefore quarantined a valid v2 approval before any
Scale Set operation. The shared `scopedPreflightRequests` now mirrors the SDK
preflight read set and authorizes the workflow-run GET only with the separate
verification token; repository and runner-group reads remain scoped to the
installation token. The workflow-run path builder is shared by the observer
and these exact request scopes. v2 JIT and session-replacement regressions
cover the added read, token boundary, and expected preflight counts. Command
fixtures now model the additional preflight lookup and pinned-callee response.

The complete local G01 gate passed with Go 1.27.4 using
`scripts/check-offline-experiments.sh`, scoped to
`experiments/g01-scaleset` with profile `all`. This includes the script's
race-test partitions, `go vet`, and synthetic G01 CLI checks.
This is offline fixture evidence only: no Default group, runner, workflow,
Scale Set, credential, or host service was read or changed, and no live canary
was run. Issue #1 remains OPEN and Project #2 remains In progress.

### Public caller to private reusable workflow is not a supported route — 2026-12-17

A candidate to preserve Default group #1 was to run a protected caller from the
public `gh-runnerd` repository while keeping the Scale Set canary workflow in
the private canary repository. Current read-only GitHub CLI checks found the
public caller repository's `main` unprotected and the private reusable-workflow
access level set to `none`. GitHub's reusable-workflow access table also says a
public caller can access only public workflow repositories; the private-repo
sharing option is limited to private callers. Changing the private repository's
access level therefore cannot make this public-caller/private-callee route
eligible.

The opposite direction, a private canary caller invoking a public reusable
workflow, was reviewed on 2026-12-16 and remains incompatible with the current
G01 contract: the selected v2 broker grant and group policy bind the callee to
the caller repository. Supporting that direction would require an independently
reviewed cross-repository identity and policy change. Neither direction is an
approved workaround for the unprotected private caller.

The public-caller route was not configured or dispatched. No runner-group,
Default-group, repository-access, workflow, credential, Scale Set, runner, or
host-service setting was changed. The repository-level access read returned
`none`; no permission was broadened. Issue #1 remains OPEN and Project #2
remains In progress.

References: GitHub's [reusable-workflow access matrix](https://docs.github.com/en/actions/reference/workflows-and-actions/reusing-workflow-configurations#access-to-reusable-workflows)
limits public callers to public workflow repositories. The [private repository
Actions access settings](https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/enabling-features-for-your-repository/managing-github-actions-settings-for-a-repository#allowing-access-to-components-in-a-private-repository)
describe sharing access only from private repositories.

### Public same-repository candidate — 2026-12-17 (local proposal)

The public-caller/private-callee route above is unsupported. A separate
same-repository candidate now has inert caller and reusable-callee templates in
`experiments/g01-canary-assets/`; both would run from public
`1XP-AI/gh-runnerd`. This keeps caller and callee in one repository but does
not pass the current private-only broker admission. A focused offline contract
test checks the manual-only trigger, guard expressions, and a full-SHA
reusable-callee placeholder. Its initial missing-template failure and
subsequent pass are recorded in the asset README; it does not establish active
branch protection, caller-SHA binding, or broker acceptance.

Read-only `gh` checks show that current runner group #3 selects only private
`1XP-AI/gh-runnerd-canary`, rejects public repositories, restricts workflows to
the private reusable callee at
`e9bc03f29f5c69dec5526bb79f87e62f8851cb58`, and has zero runners. Private
canary `main` and public `gh-runnerd` `main` are both unprotected. Default group
#1 remains `visibility=all` with workflow restrictions off. No group, branch
ruleset, environment, repository, workflow, credential, runner, Scale Set, or
host-service setting was changed; no workflow was dispatched.

The candidate would need a separate non-Default group restricted to the public
repository and one full-SHA reusable callee, an active protected-`main` ruleset,
and a configured environment approval. GitHub warns that public repositories
are generally unsafe for self-hosted runners; the proposed group and workflow
guards need exact-policy review and live denial checks before execution. The
proposal does not resolve production trust-root, broker-only, conditional
cleanup, runtime-isolation, or live-canary gates. Issue #1 remains OPEN and
Project #2 remains In progress.

References: [public-repository ruleset availability](https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-rulesets),
[runner-group repository/workflow restrictions](https://docs.github.com/en/actions/how-tos/manage-runners/self-hosted-runners/manage-access),
[protected-ref context](https://docs.github.com/en/actions/reference/workflows-and-actions/contexts#github-context),
and [self-hosted runner security guidance](https://docs.github.com/en/actions/reference/security/secure-use).

### Independent review result — 2026-12-17

Independent GPT-5.6 Luna Max review returned **HOLD** for local proposal
`e1b49dc`. Keep it inert; it is not a supported G01 route.

1. **A — public admission is unsupported:** `livecanary/sdk.go` rejects a
   public installed/current repository and rejects a runner group with public
   access enabled. `g02-auth/broker_api.go` also requires a private repository.
   The public proposal therefore cannot reach Scale Set creation. Supporting
   it needs an explicit versioned policy and security review.
2. **B — caller SHA is not bound by this proposal:** `FULL_SHA` pins the callee,
   not the caller. The shared private run verifier compares observed
   `head_sha` with the controller's `WorkflowSHA`, but the public path has no
   explicit approval contract or positive/mismatch tests showing how that
   expected SHA is selected and enforced.
3. **C — environment approval is not observed:** run preflight checks run
   identity/status and the referenced callee. It does not query the hosted
   approval job or environment deployment status. The YAML environment gate
   does not establish broker admission.

The static candidate test covers only YAML shape; it does not cover A/B/C. The
configured private target also remains inactive: its main branch is unprotected
and the selected callee requires `github.ref_protected`. Exact offline evidence
still needed is a reviewed A policy, route-specific exact caller-SHA positive
and negative tests for B, and a broker-verifiable approval contract for C (or
a design with no environment-approval claim). No broker/SDK/workflow policy
source or live setting was changed from this review. Read-only checks confirm
Default group #1 and private group #3 are unchanged. Issue #1 remains OPEN and
Project #2 remains In progress.

### Private canary workflow runner-target inventory — 2026-12-17

Read-only `gh` inspection was repeated at immutable private canary `main`
commit `3b555b3398fbb2b989df51b031681f95b13a6e33` to check whether any current
workflow explicitly targets Default group #1:

- `canary.yml` is a caller with no `runs-on`; its `concurrency.group` value is
  not a runner-group selector. It calls the reusable canary workflow.
- `canary-runner.yml` explicitly requests runner group `gh-runnerd-canary` and
  label `g01-0a91314103f04c8384fb6d82cb2273f7`.
- `metadata-observation-reusable.yml` and `pr-quick-check.yml` use
  `ubuntu-latest`. `metadata-observation-caller.yml` has no direct
  `runs-on`/self-hosted target.

This snapshot contains no explicit Default runner target in those five workflow
files. It is not an organization policy preventing a future workflow from
targeting Default: group #1 remains `visibility=all` with workflow restrictions
disabled. The canary callee still requires `github.ref_protected == true`, and
the private `main` branch remains unprotected, so the current run fails closed.
No workflow was dispatched and no runner-group setting changed.

### Private Free-plan protection and broker approval boundary — 2026-12-17

Fresh read-only `gh` checks report private canary `main` at
`3b555b3398fbb2b989df51b031681f95b13a6e33`, `protected: false`, and no Actions
environments. Default group #1 remains unrestricted and unchanged; dedicated
group #3 remains selected-only for the private canary and its pinned runner
workflow, with zero registered runners. The callee still requires
`github.ref_protected == true`.

Direct read-only calls to both
`gh api /repos/1XP-AI/gh-runnerd-canary/branches/main/protection` and
`gh api /repos/1XP-AI/gh-runnerd-canary/rulesets` returned HTTP 403 with
GitHub's message: `Upgrade to GitHub Pro or make this repository public.` A
separate read of the branch returned `protected: false`, and the environment
list returned `total_count: 0`. These current responses confirm that the
private Free-plan target cannot satisfy the checked-in protected-ref gate; no
setting was changed.

GitHub documents branch protection and rulesets for private repositories as
requiring Pro, Team or Enterprise. Private-repository environments also require
Pro, Team or Enterprise; on Free, required reviewers are only available for
public repositories. See the GitHub documentation for
[protected branches](https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-protected-branches),
[rulesets](https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-rulesets),
and [environment review](https://docs.github.com/en/actions/how-tos/deploy/configure-and-manage-deployments/review-deployments).
The current private Free-plan target therefore cannot satisfy the checked-in
protected-ref guard or provide a private environment-review gate. Do not
dispatch this candidate or remove the guard to force a run.

Source review of the experimental v3 broker path confirms that it compares the
raw controller-approval digest with an exact grant in the linked
`PublicPolicy`; grant selection binds the repository, run, ref, workflow SHA and
path, phase, owner nonce, target group and group-policy digest. The actor ID is
covered by that raw approval digest and is separately compared with the
observed run. The observer also requires `workflow_dispatch`, attempt 1, the
private same-repository identity and the exact reusable-callee reference.
These are offline source checks. They do not establish production authority
for the linked policy, signing-key custody, broker-only deployment or
trust-root provisioning. Adding another signature to the approval file alone
would not close those production gates.

No workflow, repository, group, runner, credential, Scale Set or host setting
was changed, and no workflow was dispatched. Issue #1 remains OPEN and Project
#2 remains In progress.


### Broker-verifiable environment approval API evidence — 2026-12-17

The 2026-12-17 GitHub REST documentation check found a read-only path to
observe the human approval required by the inactive public same-repository
candidate:

- `GET /repos/{owner}/{repo}/actions/runs/{run_id}/approvals` returns the review
  state, approved environment(s), and reviewer user for that exact run.
- `GET /repos/{owner}/{repo}/environments/{environment_name}` returns
  protection rules, including required reviewer IDs and the self-review
  setting. The environment response and deployment-branch-policy endpoints
  expose branch restrictions.
- These read operations require repository `Actions: read`. No deployment
  write permission is needed to observe approval. A pending-deployments GET is
  also available as an additional fail-closed check.

Therefore GitHub provides enough read-only facts for a broker contract to
require the expected environment's approval on the exact run, verify the
approver against the configured reviewer identity, and recheck the environment
reviewer and branch policy before management-token mint or Scale Set effects.
This is endpoint-capability evidence only. No API was called for a workflow
run, no broker observer or test was added, and no approval/environment state
was verified live. The public candidate remains inactive and review HOLDs A
(versioned public repo/group admission), B (caller-SHA selection and tests),
and C (observer implementation and positive/negative tests). The current
private-only policy remains unchanged. Default group #1 and private group #3
were not modified; no workflow, group, credential, runner, Scale Set, or host
service operation occurred. Issue #1 stays OPEN and Project #2 stays In
progress.

Sources: [workflow-run approval history](https://docs.github.com/en/rest/actions/workflow-runs#get-the-review-history-for-a-workflow-run),
[get an environment](https://docs.github.com/en/rest/deployments/environments#get-an-environment),
[get pending deployments](https://docs.github.com/en/rest/actions/workflow-runs#get-pending-deployments-for-a-workflow-run),
and [deployment branch policies](https://docs.github.com/en/rest/deployments/branch-policies).


### Read-only runner-group preservation recheck — 2026-12-17

GitHub CLI reads of the organization runner-group objects confirmed the
pre-experiment baseline:

- Default group #1 is still named `Default`, with `visibility=all`,
  `restricted_to_workflows=false`, `selected_workflows=[]`, and
  `default=true`. Its runner inventory contains one online macOS runner, ID
  93. This runner and group were not changed.
- Dedicated group #3 is still named `gh-runnerd-canary`, selected-only,
  non-default, with public repositories disabled and workflow restriction
  enabled. It selects only `1XP-AI/gh-runnerd-canary` and the full-SHA workflow
  `1XP-AI/gh-runnerd-canary/.github/workflows/canary-runner.yml@e9bc03f29f5c69dec5526bb79f87e62f8851cb58`.
  Its runner inventory is empty.

These are read-only configuration and inventory observations, not a live
qualification. No group, runner, workflow, credential, Scale Set, repository,
or host-service setting was changed. Do not use or modify Default group #1 for
G01. Issue #1 remains OPEN and Project #2 remains In progress.


### Free-plan scope correction — 2026-12-18

The user selected a Free-plan-compatible route and excluded private-repository
canary execution from G01 acceptance. Use the already-public
`1XP-AI/gh-runnerd` repository for any future live test. Do not change the
visibility of `1XP-AI/gh-runnerd-canary`; do not upgrade the organization.

Fresh read-only `gh` checks found public `gh-runnerd/main` at
`1cbf294e770e568778d4c901800de707abd0ab71`, `protected=false`, and one existing
Actions environment named `copilot`. That environment is not the proposed G01
approval environment. Runner group #3 still selects only the private canary
repository and has no runners; preserve it. Default group #1 remains all-repo,
unrestricted, with its existing Mac runner. No repository, environment, runner
group, App, workflow, credential, Scale Set, or host setting was changed.

GitHub's current documentation confirms that public repositories on Free can
use protected branches, rulesets, and required-reviewer environments. At the
time this scope correction was recorded, the public proposal still had three
offline gaps: (A) signed public-repository and public-enabled dedicated-group
admission, (B) route-specific proof that the exact caller commit/path is bound
to the observed run, and (C) broker verification of the exact run's approved
environment, configured reviewer, self-review setting, and protected-branch
deployment policy before any management-token mint or Scale Set effect. The
following entry records the offline implementation and test results that
address those gaps; live configuration and acceptance remain open.

The public workflow must remain manual-only, require protected `main`, bind the
expected actor and first attempt, pin the reusable callee by full SHA, and use a
new dedicated non-Default runner group restricted to that exact workflow. Do
not run fork or pull-request code on it. Independent review and live gates
remain required. No live workflow, runner, credential, Scale Set,
branch-protection, environment, or runner-group operation is authorized by this
scope correction. Issue #1 stays OPEN and Project #2 stays In progress.


### Free-plan public-route offline implementation — 2026-12-18

The offline candidate now has versioned public-repository and public-enabled
runner-group admission, binds the approved caller request to the exact public
reusable callee, and requires the exact G01 environment reviewer and an
approved review for the same workflow run before broker provenance can be
signed. Scale Set preflight independently checks the public repository, runner
group, environment reviewer policy, protected-branch deployment policy, and
that run's approval. Existing private-profile v2/v3 behavior remains supported
for offline compatibility fixtures; no private-repository live test was run or
included in this scope.

Go 1.27.4 module checks passed with caches directed to
`/Volumes/worktree/.cache`:

- `GOTOOLCHAIN=go1.27.4 GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache go test ./...` in `experiments/g02-auth`.
- The same command in `experiments/g01-scaleset`.
- Focused public-profile and legacy-provenance tests, including positive and
  negative environment/reviewer cases, passed. `git diff --check` passed.

These are local offline tests, not live qualification. Fresh read-only `gh`
checks on 2026-12-18 confirmed `1XP-AI/gh-runnerd` is public (repository ID
`1359970375`), `main` is not protected, the repository has no rulesets, and its
only Actions environment is `copilot`. No runner group is currently visible to
that public repository. Group #3 still selects only private
`1XP-AI/gh-runnerd-canary` and has zero runners. The organization lists only
Default group #1 and group #3; Default #1 remains the default, unrestricted
group. No GitHub configuration or runner was changed. The supplied post-save
App screenshot shows selected repository access for `1XP-AI/gh-runnerd` and
`1XP-AI/gh-runnerd-canary`; private-repository execution remains out of scope.

Issue #1 is OPEN and Project #2 is In progress. Independent local security
review is pending. Live acceptance still requires an independently reviewed
exact source, protected public `main`, existing non-Default group #3
(`gh-runnerd-canary`) reconfigured for only public `1XP-AI/gh-runnerd` and the
reviewed workflow SHA, the configured required-reviewer environment, a trusted
disposable runtime and cleanup evidence, and separate concrete authorization
for the live canary. Preserve Default group #1 and its runners; the private
canary is excluded from this Free-plan path. No push, PR, workflow dispatch,
credential, Scale Set, runner-group, environment, branch-rule, or host-service
operation occurred.


### Independent local review triage — 2026-12-18

The exact-head review of `dd9ca583ac363a014c40fac54e68e583fe889cb7` first
returned HOLD with a P1 claiming that a valid environment could not pass because
`branch_policy` is absent from `protection_rules`. That finding was withdrawn
after checking GitHub's documented [Get an environment response](https://docs.github.com/en/rest/deployments/environments#get-an-environment),
which shows a `branch_policy` rule in `protection_rules` and a separate
`deployment_branch_policy` object. The stale-status P2 was also withdrawn after
the evidence wording above was clarified.

A subsequent exact-head pass of the same commit found a separate valid P1:
public-profile preflight reads the workflow run, required-reviewer environment
and run approval history, but the JIT and session-replacement guards did not
allowlist all three reads. The earlier **APPROVE offline** verdict is therefore
superseded; `dd9ca58` is held for that defect. The local correction adds those
exact verification reads to both bounded paths and updates the JIT journal
read-count invariant.

The corrected source commit
`a0aafc20c7c8bbf04d402546d6ed774e2342957e` received **APPROVE for the offline
diff only** from an independent `gpt-luna-max` review. It found no P0/P1/P2
issues. Its P3 suggestion was to add JIT and session-replacement fixtures for
the public profile with `organization-only` management scope. That scope is not
selected for the current repository-scoped installation, and the bounded
source review found the corresponding six-read count consistent; the optional
fixture is not part of this acceptance profile. The review performed no GitHub,
credential, runner, Scale Set, or host operation.

The regression test first failed before the correction because the public
preflight allowlist contained only the workflow-run GET and omitted the
environment and approval-history GETs. These commands ran from
`experiments/g01-scaleset` with Go 1.27.4 and caches under
`/Volumes/worktree/.cache`:

```sh
# Before the fix: expected failure showing the two missing allowlist reads.
GOTOOLCHAIN=go1.27.4 GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache go test ./livecanary -run '^TestScopedPreflightRequestsPublicProfileIncludesApprovalReads$' -count=1

# After the fix: focused public-profile preflight checks.
GOTOOLCHAIN=go1.27.4 GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache go test ./livecanary -run '^(TestScopedPreflightRequestsPublicProfileIncludesApprovalReads|TestPublicFreePreflightRequiresPublicRepositoryGroupAndApproval)$' -count=1

# After the fix: exact JIT/session boundary checks for public v3 and legacy v2.
GOTOOLCHAIN=go1.27.4 GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache go test -tags g01_pair_fixture ./livecanary -run '^(TestJITBoundaryV3PreflightPermitsPublicApprovalReads|TestSessionReplacementV3PreflightPermitsPublicApprovalReads|TestJITBoundaryV2PreflightPermitsWorkflowRunRead|TestSessionReplacementV2PreflightPermitsWorkflowRunRead)$' -count=1

# Full default module tests passed; not the full tagged matrix.
GOTOOLCHAIN=go1.27.4 GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache go test ./... -count=1
```

The full default `experiments/g01-scaleset` module command passed. A broader
`go test -tags g01_pair_fixture ./... -count=1` run was stopped after five
minutes to release resources and is not claimed as passing. No private GitHub
repository was used for testing; existing private-profile cases are offline
fixtures only. Issue #1 remains OPEN and Project #2 remains In progress until
the separately authorized public canary acceptance is satisfied.


### Free-plan reuse of existing non-Default runner group — 2026-12-18

The public Free-plan route no longer requires creating another organization
runner group. Read-only `gh` checks show that existing group #3
(`gh-runnerd-canary`) has no runners, is selected-only, blocks public
repositories, restricts workflow use, and currently selects only private
`1XP-AI/gh-runnerd-canary`. Both the private canary and public `gh-runnerd`
repository runner inventories are empty. The proposed Free-plan configuration
reuses group #3 for only public `1XP-AI/gh-runnerd`, enables public-repository
access, and pins the exact public reusable-workflow path and full SHA; the
private canary is removed from that group's selected repositories. Default
group #1 and its runners remain untouched. No group setting was changed.

The official [runner-group management guide](https://docs.github.com/en/actions/how-tos/manage-runners/self-hosted-runners/manage-access)
lists GitHub Free in its feature eligibility, while its organization-group
creation subsection says that only GitHub Team can create additional
organization-level groups. The [runner-groups concept page](https://docs.github.com/en/actions/concepts/runners/runner-groups)
also names GitHub Team for organization-level groups. Reusing the existing
group avoids depending on group creation. Whether this existing group's public
repository policy can be changed under the current Free entitlement remains
unverified; if GitHub rejects that update, stop without upgrading or changing
Default.

Read-only `gh` state also shows public `gh-runnerd/main` is unprotected and its
only environment is `copilot`; neither is the required G01 gate. GitHub
documents required-reviewer environments for public repositories on Free in
its [deployment review guide](https://docs.github.com/en/actions/how-tos/deploy/configure-and-manage-deployments/review-deployments).
The existing `1xp-gh-runnerd-test` App installation currently selects both the
public repository and private canary. Before any public canary, narrow that
selection to `1XP-AI/gh-runnerd`; no private-repository live test is in scope.

This is a local plan correction only. No branch rule, environment, App
selection, runner group, Scale Set, credential, workflow, runner or host
service was changed, and no workflow was dispatched. The public canary remains
unauthorized. Issue #1 stays OPEN and Project #2 stays In progress.


### Independent review of the Free-plan group-reuse update — 2026-12-18

Independent `gpt-luna-max` review of local commit `3fdb0bd` returned
**APPROVE for the offline/documentation scope only**. It confirmed the docs and
inert workflow template consistently reuse group #3, preserve Default #1,
exclude private live tests, and authorize no live configuration or execution.
The reviewer identified a conditional blocker: do not reconfigure group #3 or
run the public canary until its Free-plan entitlement is confirmed. If GitHub
rejects the group update, stop without upgrading, creating another group, or
changing Default #1. No tests, GitHub APIs, or live actions were run by the
reviewer.


### R1 private live-test exclusion aligned with issue #69 — 2026-12-18

The Free-plan scope now applies to both the G01 #1 canary and its R1 recovery
qualification child #69. Issue #69 and its Project Goal now name the public
`1XP-AI/gh-runnerd` canary as the only live-test repository and explicitly
exclude private-repository live tests. #69 remains OPEN and Project Blocked by
#1/#68; no status or dependency changed. Its public canary does not qualify
private-repository behavior or close the full two-organization R3 scope of #16.

The corresponding local R1 summaries in `README.md`, `docs/PLAN.md`,
`docs/BACKLOG.md`, `docs/HANDOFF.md`, and `docs/backlog.json` now use the same
scope. Readback through `gh` confirmed the issue body and Project Goal update.
Default group #1 remains unchanged. No runner-group, App, branch-rule,
environment, credential, Scale Set, runner, workflow, or host-service setting
was changed, and no private or public live test was run. Documentation checks
were limited to `git diff --check` and `jq empty docs/backlog.json`; no tests
were run.


### Independent review of public-only R1 qualification — 2026-12-18

Independent `gpt-luna-max` review of local commit `458d852` returned
**APPROVE for the documentation/offline scope only**. It confirmed #69 uses
only public `1XP-AI/gh-runnerd`, private live tests are excluded, reuse of
existing non-Default group #3 is conditional on Free allowing the policy
update, Default #1 is preserved, and full #16 two-organization R3 acceptance
remains unchanged. The review did not authorize live operations. No tests,
GitHub APIs, or live actions were run by the reviewer.


### Repository-scoped Scale Set alternative — 2026-12-18

GitHub documents Scale Sets at repository, organization, and enterprise scope.
A repository-scoped Scale Set could avoid creating or changing an organization
runner group, but it does not preserve the selected-workflow SHA restriction
that group #3 provides. GitHub's authentication reference also requires the
GitHub App `administration` permission for repository runner management,
compared with `organization_self_hosted_runners` for organization runners.
That is a broader permission change and a different security boundary, so this
is not an automatic fallback for the public canary.

GitHub warns that self-hosted runners should almost never be used with public
repositories because forked pull requests can compromise the host. Keep the
current R1 candidate on existing organization group #3, public
`1XP-AI/gh-runnerd` only, with public access and the exact reviewed workflow
SHA restriction. Do not run fork or pull-request code on the canary runner. If
Free rejects the group #3 policy update, stop and leave the live gate open; do
not upgrade, create a group, touch Default #1, or switch to repository scope
without a separate security review and explicit authorization.

Sources: [ARC runner-scale-set destinations](https://docs.github.com/en/actions/how-tos/manage-runners/use-actions-runner-controller/deploy-runner-scale-sets#choosing-runner-destinations), [self-hosted runner authentication](https://docs.github.com/en/actions/reference/runners/self-hosted-runners#authentication-requirements), and [GitHub Actions secure use](https://docs.github.com/en/actions/reference/security/secure-use#hardening-for-self-hosted-runners).

This is a local documentation decision only. No tests or mutating GitHub,
runner-group, App, Scale Set, credential, or host-service operations were run.


### Supported G01 offline partition gate — 2026-12-18

The direct `go test -tags g01_pair_fixture ./... -count=1` invocation was not
the repository's supported full G01 gate. It bypassed current-source TEST
helper preparation and three command fixtures correctly refused to run without
those owned helpers; that run is not evidence of an implementation failure or
a passing gate.

The supported partitioned gate prepared race-instrumented current-source TEST
helpers in an owned temporary directory, then ran the reviewed ACK,
acquisition, drain, JIT, terminal, storage and complementary fixture
partitions, plus vet. It passed with exit code 0:

```sh
GO=/path/to/go1.27.4-darwin-arm64/bin/go \
GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off \
GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache \
GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache \
GOMAXPROCS=2 TMPDIR=/Volumes/worktree/.cache \
OFFLINE_EXPERIMENT_MODULE=experiments/g01-scaleset \
bash scripts/check-offline-experiments.sh
# offline experiment checks passed: 1 module(s)
```

The Go 1.27.4 binary path above is intentionally a placeholder; the run used
the locally available Go 1.27.4 darwin/arm64 toolchain. Build and module caches
were kept under `/Volumes/worktree/.cache`, and the script removed its owned
temporary helper directory. This gate used synthetic local fixtures only; no
private-repository live test, GitHub write, workflow dispatch, credential,
runner, Scale Set or host-service operation occurred. It does not qualify
provider-side conditional deletion, production trust-root custody, the public
runtime/isolation, or the live canary. Issue #1 remains OPEN and Project #2
remains In progress.


### PR #204 Codex finding triage — 2026-12-18

Codex's completed review of exact PR head
`c4c2f3e62cead6238891e217aa080c0ac5928f88` reported three P2 findings. All
three applied to the intended public Free-plan route and were reproduced or
verified before the local candidate correction:

1. [Controller preparation rejected public policy v4](https://github.com/1XP-AI/gh-runnerd/pull/204#discussion_r4971830994).
   The new v4 fixture first failed with `ErrApproval`. The compiled-root gate
   now accepts supported v3/v4 reusable-callee policies while retaining exact
   root equality. Its fixture verifies the public v4 roots, broker binding,
   and `prepareWithControllerRootBinding` receipt.
2. [Workflow contract expected a nonexistent group name](https://github.com/1XP-AI/gh-runnerd/pull/204#discussion_r4971831002).
   The contract test now expects existing group #3 (`gh-runnerd-canary`),
   matching the inert public runner template and Free-plan reuse decision.
3. [REST observer rejected the hosted approval plus worker jobs](https://github.com/1XP-AI/gh-runnerd/pull/204#discussion_r4971831012).
   The public-profile observer now identifies exactly one successful hosted
   `approval` job and one reusable worker, keeps incomplete transitions pending,
   rejects failed/ambiguous/group-mismatched approval jobs, and corroborates the
   worker's exact job name and run identity on detail read. The two-job fixture
   first failed with `ErrRemote`; focused positive and negative cases now pass.

The focused race checks passed for the public-v4 preparation, public two-job
selection and its failure cases, and the exact workflow contract assertion.
The supported partitioned G01 offline gate passed with all production source
changes in the candidate tree; it ran only local synthetic fixtures and vet,
with Go caches under `/Volumes/worktree/.cache`. A final test-only assertion was
added after that gate to exercise the preparation wrapper; the focused race
check for that test passed separately. Existing private-profile cases were
offline fixtures; no private GitHub repository was contacted. `make fmt-check`
and `git diff --check` passed. A preliminary read-only Luna Max pass found no
P0-P2 code blocker but did not replace exact immutable-head review. Hosted PR
checks are also still required for the pushed candidate.

Read-only `gh` verification on 2026-12-18 showed zero runner groups visible to
public `1XP-AI/gh-runnerd`; Default #1 remains `default: true` and
`allows_public_repositories: false`. Group #3 remains public-disabled and
selected only for private `1XP-AI/gh-runnerd-canary`. No GitHub setting changed.
GitHub documents runner-group management for Free organizations and required
reviewers for public repositories ([runner groups](https://docs.github.com/en/actions/how-tos/manage-runners/self-hosted-runners/manage-access),
[deployment reviews](https://docs.github.com/en/actions/how-tos/deploy/configure-and-manage-deployments/review-deployments));
whether group #3 can be reconfigured under this organization's Free entitlement
is still unverified. The existing App selection also includes the private
canary per the supplied screenshot; narrow it to the public repository before
any separately authorized public canary. Keep issue #1 OPEN and Project #2 In
progress until live acceptance.


### Free-plan public dispatch workflow candidate — 2026-12-18

The issue branch based on merged main `76d28e88b9a03be4512398240569fddd5f01d1d7`
contains a manual-only public caller and same-repository reusable worker. The
worker commit is `a3eb7b4749ff9903616ad35270aa17b18f28107e`; the caller pins that
exact commit, so merge this candidate with a merge commit to keep the callee
SHA reachable. Both workflow guards require repository `1XP-AI/gh-runnerd`,
the public visibility bit, protected `main`, the exact caller path, a
`G01_PUBLIC_CALLER_SHA` repository variable matching `github.workflow_sha`,
actor ID `927149`, and attempt 1. The variable must be set to the commit SHA
containing the caller file after merge and updated when that file changes; it
is currently unset, so the jobs skip. The reusable worker job references
`g01-public-canary-approval`, but a workflow reference does not configure
environment protection. The environment was absent at the readback below, so
no required-reviewer approval gate protected this job. The reusable worker
targets only group #3 and the dedicated G01 label. It has no checkout, external
action, secret reference, or network command and only checks the disposable
ARM64 runner before a bounded heartbeat.

The broker's REST admission binds the observed run ID, actor, caller head SHA,
branch/ref, event, status, workflow path, first attempt, and public
same-repository identity to its signed approval before Scale Set creation. The
environment observer also requires the exact configured environment/reviewer
policy and recorded approval before admission. There is no hosted approval
pre-job; the environment reference is on the self-hosted worker job, while the
required-reviewer policy itself still must be configured in GitHub.
The focused contract test first failed because the active caller file was
missing; after adding both workflow files, it passed. `actionlint` initially
reported the custom G01 label as unknown; adding that exact self-hosted label to
`.github/actionlint.yaml` made both workflow files pass lint.

The follow-up exact-head review found that the caller SHA was not yet
explicitly frozen in workflow conditions, the YAML did not reject a repository
that had become private, and the environment gate sat on a separate hosted
pre-job. The candidate now requires the public visibility bit and
`G01_PUBLIC_CALLER_SHA` in both workflows, pins the test to the exact worker
commit, and places an environment reference on the self-hosted worker job.
This is the intended gate location, not evidence that required reviewers are
configured. The focused contract test first failed because the hosted approval
job was still present, then passed after moving the reference. `actionlint`,
`make fmt-check`, and `git diff --check` passed locally. This does not verify
the live environment, variable, group, App installation, or caller branch
protection; none was changed.

The review also found that the caller still pinned the earlier worker commit,
which lacked the new public guard and environment. The contract test now reads
the callee file from the exact pinned Git commit and compares it byte-for-byte
with the guarded worker under review. It failed while the caller still used the
old pin; the caller and evidence now point to
`a3eb7b4749ff9903616ad35270aa17b18f28107e`, the commit containing those worker
changes. The PR quick-check uses a full-depth checkout for this object-level
assertion. A fresh exact-head Codex review and independent review are required.

The first hosted PR check after adding this test failed because the existing
quick-workflow contract still expected the old test command. The focused
`TestPullRequestQuickWorkflowContract` reproduced that mismatch locally; its
expected command now includes the pinned-content test. The updated focused
contract tests, actionlint, `make fmt-check`, and `git diff --check` pass. The
hosted check must pass again on the new exact head.

These are candidate-branch source changes, not live qualification. Read-only
state remains: public main has no protection ruleset; the required-reviewer
environment is absent; `G01_PUBLIC_CALLER_SHA` is unset; group #3 selects only
the private canary, disallows public repositories, and has zero runners. The
App installation still includes the private canary per the supplied screenshot.
Default #1 and the existing
online Mac runner were not changed. No runner-group, branch-protection,
environment, repository-variable, App-installation, or host setting was
changed; no public or private canary was dispatched. The post-merge Public CI
run `50210668589` passed for
`76d28e88b9a03be4512398240569fddd5f01d1d7`. Protect main, establish the
required-reviewer environment, set the caller SHA variable after merge, narrow
the App to the public repository, and
reconfigure only group #3 for that repository plus the exact worker SHA before
separately authorizing a public canary. Private-repository live testing remains
outside this GitHub Free scope.


### Historical GitHub Free public-only pre-setup snapshot — 2026-12-18

This dated snapshot was recorded before the dedicated public test repository
was prepared. It is retained as historical evidence only; the current G01
canary target is public `1XP-AI/gh-runnerd-public-canary`, separate from the
development repository `1XP-AI/gh-runnerd`. The current target and settings are
recorded in the later "Public caller and protected test-repository access"
section. Testing against a private GitHub repository remains excluded.
Synthetic fixtures are local offline tests, not private-repository tests or
live acceptance evidence.

GitHub documents branch protection and repository rulesets for public
repositories on GitHub Free, and required-reviewer environments for public
repositories on Free. The runner-group documentation supports managing groups
and changing repository access; another section contradicts this for creating
additional organization groups. This plan creates no group and reuses only
existing group #3. If Free does not allow its public-repository policy, stop
without a plan upgrade or any change to Default #1. See the official [branch
protection](https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-protected-branches/about-protected-branches),
[rulesets](https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-rulesets/available-rules-for-rulesets),
[environments](https://docs.github.com/en/actions/how-tos/deploy/configure-and-manage-deployments/manage-environments),
and [runner-group access](https://docs.github.com/en/actions/how-tos/manage-runners/self-hosted-runners/manage-access)
guides.

GitHub warns that self-hosted runners on public repositories can execute
dangerous code from forks. The reviewed public workflow is `workflow_dispatch`
only, requires the protected `main` ref, exact caller workflow path/SHA,
maintainer actor and first attempt, and references
`g01-public-canary-approval` on the self-hosted job. That workflow reference
does not create a required-reviewer rule: the environment and its protection
are currently absent, so they must be configured before making the caller
eligible. The workflow contains no checkout, third-party action, secret read,
or network command. This narrows the dispatch path; it does not qualify
isolation against hostile code or remove the general risk of a public self-hosted
runner. Do not enable pull-request or fork execution on this runner group.

PR #205 merged from reviewed head
`f55ab6a7025f47ba092bd76b7ba221d9c8a77b4e` as main commit
`f5fee955bb6fb3c00c81667475104c4ef3c3b3ec`. Post-merge Public CI run
[`50218963450`](https://github.com/1XP-AI/gh-runnerd/actions/runs/50218963450)
completed successfully on that main SHA. This validates the hosted source and
fixtures; it is not a canary run.

Fresh read-only `gh` checks on 2026-12-18, limited to the public repository and
organization runner-group metadata, show:

- Public `main` is at `f5fee955bb6fb3c00c81667475104c4ef3c3b3ec`. Its branch-
  protection endpoint returned 404 and its repository ruleset list is empty;
  `github.ref_protected` therefore cannot pass yet.
- The repository has only the unrelated `copilot` Actions environment. The
  required-reviewer environment `g01-public-canary-approval` does not exist.
- Repository variable `G01_PUBLIC_CALLER_SHA` is absent.
- Existing group #3 `gh-runnerd-canary` is selected-repository scoped, does not
  allow public repositories, and currently has zero runners. Group #1 remains
  the default group, visible to all repositories, with public access disabled;
  no group policy was changed.
- No workflow was dispatched. No private GitHub repository was contacted or
  tested, and no branch rule, environment, variable, App installation, runner,
  Scale Set, credential, or host setting was changed.

The public-only path still needs, in order: (1) create
`g01-public-canary-approval` with a required reviewer who did not dispatch the
run, self-review prevention, and a `main`-only deployment branch policy; (2) add
a Free-plan-compatible rule that protects `main`; (3) reconfigure existing
group #3 to select only the public repository, allow public access, and restrict
jobs to the pinned public worker workflow; and (4) narrow the GitHub App
installation to the public repository. Only after verifying those gates should
`G01_PUBLIC_CALLER_SHA` be set to the current main commit containing the caller
(currently `f5fee955bb6fb3c00c81667475104c4ef3c3b3ec`). The user-provided
installation screenshot showed both the public repository and the private
canary selected; the private repository is not a test target. None of these
live settings has been changed. If group #3 cannot be configured under Free,
stop and keep Default #1 unchanged.

The pinned `github.com/actions/scaleset` version remains v0.5.0. The upstream
[release page](https://github.com/actions/scaleset/releases) still identifies
v0.5.0 as latest, and its [delete API](https://github.com/actions/scaleset/blob/v0.5.0/client.go)
accepts a Scale Set ID without a server-side version/ETag condition. The driver
therefore continues to quarantine deletion unless a supported conditional
adapter exists; do not substitute an undocumented request or an
observe-then-delete sequence.
Authenticated production provenance and trust-root authority, broker-only
execution, trusted runtime/isolation/resource qualification, JIT acquisition
and drain behavior, provider-side conditional cleanup, and exact separately
authorized public canary evidence remain open. Keep issue #1 OPEN and Project #2
In progress. No private-repository test is required for these remaining gates.


### Read-only freshness after PR #206 — 2026-12-18

PR #206 merged documentation-only head
`9ad11ca376f5309273e2651c97a8a15bd6d55575` as
`5cbce6139ccf613a96d3bc4de2cff9a1a1a1df0c`. Its hosted Go quick check
[`50223108002`](https://github.com/1XP-AI/gh-runnerd/actions/runs/50223108002)
passed. The latest Public CI run remains
[`50218963450`](https://github.com/1XP-AI/gh-runnerd/actions/runs/50218963450),
which passed on the parent `f5fee955bb6fb3c00c81667475104c4ef3c3b3ec`; it did
not run on the documentation-only merge commit. This is not live canary
evidence.

Fresh read-only checks on public `1XP-AI/gh-runnerd` show `main` at
`5cbce6139ccf613a96d3bc4de2cff9a1a1a1df0c` with branch protection disabled,
only the unrelated `copilot` environment, and no `G01_PUBLIC_CALLER_SHA`
variable; the ruleset list is empty. Existing runner group #3 still disallows
public repositories, restricts jobs to its current workflow allowlist, and has
zero runners, so it cannot serve the public workflow as configured. The
read-only organization group response was used only to inspect policy; no
private repository was queried or tested. No GitHub setting, workflow, runner,
Scale Set, credential, or host service was changed. The private-repository
exclusion and Default group #1 preservation remain in force.


### Separate public canary repository — 2026-12-18

The maintainer clarified that `1XP-AI/gh-runnerd` is the development
repository, not the G01 test target, and authorized creating a separate public
test repository. At initial creation, `1XP-AI/gh-runnerd-public-canary` had
only a README and no Actions workflows; nothing had been dispatched. This
clarification supersedes earlier same-day target references to the development
repository in this evidence history; those entries remain historical records.

The current G01 design keeps both caller and reusable worker in the public test
repository because the offline broker policy binds their identities to the
same repository. `1XP-AI/gh-runnerd` keeps the worker source and inert caller
template; its active caller workflow is removed in this change. Public test
repository [PR #1](https://github.com/1XP-AI/gh-runnerd-public-canary/pull/1)
added the worker using the same-repository-only `workflow_call` trigger. Codex
reviewed exact PR head
`4aa6ecb558ad93aee7ea1f53faee640d11d482c3` with no findings; it merged as
`ac8314209e98298285d8a38861fed9d7ec7eb584`. The GitHub Contents API returned
worker blob `b2dc0819a8632bab6c75de72453f5c2ee5ae40f1`, byte-identical to the
canonical source. At this initial checkpoint, the caller template pinned that
exact full commit SHA and an offline contract checked both the pin and worker
blob/content. The test repository had no caller, rulesets, environments or
variables, and no workflow run existed.

Fresh read-only checks show issue #1 remains OPEN and Project #2 remains In
progress. Existing runner group #3 (`gh-runnerd-canary`) remains selected-only
and does not allow public repositories. No runner-group setting was changed;
Default group #1 remains the default and was not touched. The public test
repository's `main` is unprotected and has no environment or variables. Before
a canary, it still needs a protected `main`, required-reviewer environment,
caller-SHA variable, an App installation scoped to the public test repository,
and group #3 reconfigured for that repository and its exact worker SHA. If
GitHub Free rejects group #3's
public policy, stop without upgrading or changing Default #1. Actual workflow
dispatch remains separately gated by concrete authorization. Private-repository
testing remains excluded.

Issue #1's live-canary target sentence was updated through `gh` to name the
dedicated public test repository; its state remains OPEN and Project #2 remains
In progress.


### Public caller and protected test-repository access — 2026-12-18

Public test repository [PR #2](https://github.com/1XP-AI/gh-runnerd-public-canary/pull/2)
added a manual-only caller. GitHub Codex reviewed exact PR head
`2749b9f63d73ff40a477e792b28cb9eb2d4bf506` without findings; it merged as
`0e00fcbe3a11706a518ab107a1d6246095c742e7`. The caller pins the reusable
worker to full commit
`ac8314209e98298285d8a38861fed9d7ec7eb584`. No workflow run exists.

The public test repository is `1XP-AI/gh-runnerd-public-canary`; the development
repository remains `1XP-AI/gh-runnerd`. The org plan read-back reports Free.
GitHub Public CI run
[`50249399195`](https://github.com/1XP-AI/gh-runnerd/actions/runs/50249399195)
completed successfully on development-repository main commit
`7b2f8bddc8ae06e4d03dec2811606f698b5d406f`.

Preparatory GitHub settings were applied only to the public test repository and
dedicated organization runner group #3:

- Active ruleset #29884877 targets the default branch, requires pull requests
  and one approval, dismisses stale approvals after pushes, requires approval
  after the latest push and resolution of review threads, and has no bypass
  actors. GitHub Free permits repository rulesets on public repositories.
- Environment `g01-public-canary-approval` has three existing repository
  administrators as eligible reviewers, prevents self-review, prevents
  administrator bypass, and allows only `main` deployments.
- Runner group #3 `gh-runnerd-canary` now selects only
  `1XP-AI/gh-runnerd-public-canary`, allows public repositories, and permits
  only `1XP-AI/gh-runnerd-public-canary/.github/workflows/canary-public-runner.yml`
  at full commit `ac8314209e98298285d8a38861fed9d7ec7eb584`. It still has zero
  runners. Default runner group #1 was read back and left unchanged.
- `G01_PUBLIC_CALLER_SHA` remains absent so the manual caller stays fail-closed.
  The App installation's selected-repository list could not be verified with
  the current `gh` OAuth scopes; no App setting or OAuth scope was changed.

No runner or Scale Set was registered, no JIT configuration was minted, no
workflow was dispatched, and no host service was touched. Actual canary
execution remains separately gated. App installation access to the public test
repository, trusted runtime/isolation and resource qualification, production
provenance and trust roots, JIT acquisition and drain, and provider-side
conditional cleanup remain open. Issue #1 stays OPEN and Project #2 stays In
progress; private-repository testing remains excluded.


### Public canary readback after App selection update — 2026-12-19

The 1XP-AI organization is on the GitHub Free plan. Private-repository tests
remain excluded.

User-reported App state: installation `159941845` now has only public
`1XP-AI/gh-runnerd-public-canary` selected after the private canary was
deselected and the change was saved. This is user-confirmed; the current `gh`
authentication did not independently read the installation repository list.

Read-only `gh` checks verified that group #3 `gh-runnerd-canary` is
selected-only, selects only `1XP-AI/gh-runnerd-public-canary`, allows public
repositories, has `restricted_to_workflows=true`, permits exactly
`1XP-AI/gh-runnerd-public-canary/.github/workflows/canary-public-runner.yml@ac8314209e98298285d8a38861fed9d7ec7eb584`,
and has zero runners. Default group #1 remains the default group with
visibility `all` and public access disabled; no setting on it changed.

The public canary `main` is protected at
`0e00fcbe3a11706a518ab107a1d6246095c742e7`. Environment
`g01-public-canary-approval` has required reviewers `1xCL`, `sxk0160`, and
`TedChun3`, `prevent_self_review=true`, and a custom deployment branch policy
that allows only `main`.

Read-only `gh api users/<login>` lookups on 2026-12-19 mapped those logins to
immutable numeric account IDs: `1xCL` = `4981174`, `sxk0160` = `7474634`, and
`TedChun3` = `78071394`. The matching v3 `GroupPolicy` values are primary
`environment_reviewer_id: 4981174` and sorted
`environment_additional_reviewer_ids: [7474634, 78071394]`. This records the
exact policy input for the read-back set; no operator-approved approval file
was changed. Re-read environment membership before any live canary because
these lookups do not prove current environment configuration.

`G01_PUBLIC_CALLER_SHA` was set through `gh` to
`0e00fcbe3a11706a518ab107a1d6246095c742e7`; readback matched, and the public
canary `main` SHA was unchanged before and after the setting. The workflow
inventory shows the caller and reusable runner workflows active. Run inventory
has `total_count=0`. `G01_PUBLIC_CALLER_SHA` is the only repository Actions
variable; it was absent before this setting.

No workflow was dispatched, no JIT configuration was minted, no runner was
registered, and no host service was changed. Setting `G01_PUBLIC_CALLER_SHA`
does not authorize or run the canary.

The remaining gates are authenticated caller-workflow provenance and trust
roots, broker-only execution, conditional Scale Set cleanup, trusted
runtime/isolation/resource qualification, dedicated runner/JIT/acquisition/drain
qualification, and separate concrete authorization to execute the live canary.
The Project #2 G01 Goal text was refreshed; issue #1 remains OPEN and Project
#2 remains In progress.

### Immutable public workflow semantics — 2026-12-19

Read the caller at public test repository `main` commit
[`0e00fcbe3a11706a518ab107a1d6246095c742e7`](https://github.com/1XP-AI/gh-runnerd-public-canary/commit/0e00fcbe3a11706a518ab107a1d6246095c742e7)
(file blob `3a0a85d9376fa3c5457b882a4fdbd3536bdaad49`) and the selected
worker at pinned commit
[`ac8314209e98298285d8a38861fed9d7ec7eb584`](https://github.com/1XP-AI/gh-runnerd-public-canary/commit/ac8314209e98298285d8a38861fed9d7ec7eb584)
(file blob `b2dc0819a8632bab6c75de72453f5c2ee5ae40f1`). The caller is
`workflow_dispatch` only, has `permissions: {}`, checks the public repository,
protected `main`, expected `workflow_ref`, caller SHA variable, actor ID and
first attempt, then calls only the full-SHA worker. The worker repeats those
identity guards, enters `g01-public-canary-approval`, and targets runner group
`gh-runnerd-canary` with its fixed label.

The worker also has `permissions: {}`. Its only steps check Linux ARM64,
non-root execution and absence of selected credential/JIT environment variables,
then emit a 60-second heartbeat. The workflow steps do not call the Scale Set
SDK or GitHub management APIs, create a runner or JIT configuration, check out
source, or test ACK, acquisition or drain. This is an admission/runtime smoke
workflow for an already registered runner; it is not the G01 Scale Set/JIT
experiment. The live readback still reports zero runners in group #3, and `gh run list`
returned no runs, so none of these runtime checks has executed. The expression guards and protected-branch
setting are static configuration evidence; `github.ref_protected` and the
runner environment have not been observed in a run.

The current upstream release endpoint still reports
[`actions/scaleset v0.5.0`](https://github.com/actions/scaleset/releases/tag/v0.5.0)
as latest; the selected source commit remains
`af394d86c0d5024225238b0209043c70193bcfe6`. This confirms the existing SDK pin,
not its live delivery behavior.

Read-only commands for this audit:

- `gh api 'repos/1XP-AI/gh-runnerd-public-canary/contents/.github/workflows/canary-public-caller.yml?ref=0e00fcbe3a11706a518ab107a1d6246095c742e7' --jq .content | base64 -d` — returned the caller source summarized above.
- `gh api 'repos/1XP-AI/gh-runnerd-public-canary/contents/.github/workflows/canary-public-runner.yml?ref=ac8314209e98298285d8a38861fed9d7ec7eb584' --jq .content | base64 -d` — returned the pinned worker source summarized above.
- `gh api orgs/1XP-AI/actions/runner-groups/3/runners --jq '{total_count,runners:[.runners[]|{id,name,status,busy}]}'` — returned `total_count: 0`.
- `gh api orgs/1XP-AI/installations --paginate | jq -c '.installations[] | select(.app_slug=="1xp-gh-runnerd-test") | {id,app_slug,repository_selection,permissions}'` — confirmed installation `159941845`, `repository_selection: selected`, and permissions `metadata: read`, `actions: write`, and `organization_self_hosted_runners: write`.
- `gh run list -R 1XP-AI/gh-runnerd-public-canary --limit 5 --json databaseId,status,conclusion,headSha,workflowName` — returned `[]`.
- `gh api repos/actions/scaleset/releases/latest --jq '{tag_name,published_at,html_url}'` — returned `v0.5.0`, published `2026-10-23T12:28:53Z`.
- `gh api user/installations/159941845/repositories` — returned HTTP 403 requiring the `user` scope. No scope was added. The user confirmed saving only the public canary in this installation; the API's `repository_selection: selected` field alone does not prove which repositories are selected.

No workflow was dispatched and no runner, credential, Scale Set or host service
was changed for this audit. This was a documentation-only update; no application
tests were run. Issue #1 remains OPEN and Project #2 remains In progress. Full
Scale Set/JIT, provenance/trust-root, broker, conditional cleanup and trusted-
runtime acceptance remain open.

### Older SDK cleanup fallback check — 2026-12-19

Inspected the immutable `actions/scaleset` v0.4.0 source commit
[`6ce025902cd964747a078c2aabe7340ebc667eca`](https://github.com/actions/scaleset/commit/6ce025902cd964747a078c2aabe7340ebc667eca).
Its [`DeleteRunnerScaleSet` method](https://github.com/actions/scaleset/blob/6ce025902cd964747a078c2aabe7340ebc667eca/client.go#L477-L485)
also accepts only a Scale Set ID and issues an ID-based DELETE; it has no
revision/ETag precondition. Downgrading from the selected v0.5.0 therefore does
not satisfy `ConditionalScaleSetDeleter`. No dependency pin changed and no
Scale Set service was called. This closes only the older-release source check;
provider-side atomic deletion and live cleanup remain unverified, so production
cleanup stays quarantined. Issue #1 remains OPEN and Project #2 remains In
progress.


### Public canary protection and runner readback — 2026-12-19

Fresh read-only `gh` checks reconcile the branch-protection endpoints and
confirm the current public target state:

- `GET /repos/1XP-AI/gh-runnerd-public-canary/branches/main` reports
  `protected: true` at `0e00fcbe3a11706a518ab107a1d6246095c742e7`. The classic
  `/branches/main/protection` endpoint returns 404 because this repository
  uses active ruleset #29884877 (`Protect G01 public canary main`), targeting
  `~DEFAULT_BRANCH`; the ruleset requires a pull request, one approval, latest
  push approval and resolved review threads. The 404 does not indicate an
  unprotected branch.
- Environment `g01-public-canary-approval` has required reviewers and its
  deployment-branch-policy endpoint returns only `main`.
- Runner group #3 remains selected-only, allows public repositories, and lists
  only
  `1XP-AI/gh-runnerd-public-canary/.github/workflows/canary-public-runner.yml@ac8314209e98298285d8a38861fed9d7ec7eb584`.
  Its runner inventory is empty (`total_count: 0`). Both canary workflows are
  active, but `gh run list` returns no runs.

No workflow was dispatched and no runner, Scale Set, credential, App setting,
repository policy or host service was changed. The repository branch and
approval configuration are present, but runtime admission, Scale Set/JIT,
acquisition, drain and trusted-runtime behavior remain unobserved. Issue #1
stays OPEN and Project #2 stays In progress.


### Full offline G01 race and SDK comparison — 2026-12-19

At source commit `e8f8132`, the README command with `-timeout=45s` exited 1
after `livecanary` hit its package timeout at 45.365s while executing
`TestCreateContinuationReplayRejectsStoredPreludeMutations/phase_payload`.
The timeout stack was in the test fixture's journal `File.Sync`; no assertion
failure was reported. Increasing only the test process timeout completed the
same full module suite:

```sh
GOTOOLCHAIN=go1.27.4 \
GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache \
GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache \
GOWORK=off GOPROXY=off \
go test -race -count=1 -timeout=180s ./...
```

Result: PASS. Package timings: `experiments/g01-scaleset` 1.234s,
`livecanary` 56.384s, and `liveworker` 9.702s. The README now uses the 180s
bound so a race run does not time out before the observed complete-suite time.

The following checks also passed with caches on `/Volumes/worktree`:

```sh
GOTOOLCHAIN=go1.27.4 \
GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache \
GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache \
GOWORK=off GOPROXY=off \
go vet ./...

GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache \
GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache \
GOWORK=off \
sh ./compare-sdk.sh
```

`go vet` exited successfully with no diagnostics. `compare-sdk.sh` passed both
the released v0.4.0 and audited `cb0405b2d874500e75ae34eff8d582ab75956b45`
profiles under Go 1.26.9; the test packages reported 1.401s and 1.373s. Public
toolchain/module downloads were stored under `/Volumes/worktree`. No SDK pin
changed and no GitHub provider, Scale Set, runner, credential or host service
was used. These results strengthen only the offline protocol evidence; live
delivery, acquisition, drain, trust and cleanup acceptance remain open.


### Existing offline drain barrier coverage — 2026-12-19

Rechecked the existing drain concurrency fixtures at source commit `1f33843`.
`runDrainListener` registers a request-written callback that calls
`SetMaxRunners(0)` before the held first-poll response body is released to the
SDK parser. `TestDrainListenerWithdrawsWhilePollResponseIsHeld` asserts the
request-written/held boundary, capacities `[1, 0]`, and ACK-before-acquisition
ordering. The command fixture also blocks the first poll response until the
parent has read back the corresponding fsynced journal prefix, then exercises
the old response, ACK, acquisition and zero-capacity poll sequence, including
lost-ACK and inconclusive variants.

This is deterministic offline evidence for client-side withdrawal ordering and
journal durability. The synthetic server cannot establish that GitHub received
the capacity change, how a real server orders an idle assignment against that
change, or whether deregistration/reoffer behaves as expected. Those remain
live acceptance evidence; no runner or workflow was used. The existing offline
suite was not rerun for this documentation-only inspection; the last recorded
full race, `go vet`, and SDK comparison results above remain tied to their
recorded source and commands. Issue #1 stays OPEN, Project #2 stays In progress,
and the G01 Goal remains active.


### Offline GitHub Actions OIDC identity verifier — 2026-12-19

The REST workflow-run response and selected reusable-callee SHA do not prove
the immutable caller workflow source. Added an isolated offline verifier at
`experiments/g01-scaleset/livecanary/github_oidc_identity.go`. It accepts only
RS256/JWT tokens signed by a caller-supplied, already-trusted key ID and binds
the issuer, single expected audience, immutable repository/environment subject,
owner and repository IDs, public visibility, `workflow_dispatch`, the approved
branch ref, run SHA, caller `workflow_sha`, pinned `job_workflow_ref` and
`job_workflow_sha`, actor, run ID, first attempt, environment, runner type,
`jti`, and bounded `iat`/`nbf`/`exp`. The caller workflow SHA and selected-ref
SHA must agree for this same-ref manual dispatch policy. Duplicate/case-aliased
JSON fields, unknown JOSE headers, key URLs, algorithm changes, malformed or
noncanonical compact tokens, mismatched claims and stale/expired tokens fail
closed.

The subject policy uses GitHub's immutable owner/repository ID form because
the dedicated public canary repository was created after the documented
2026-07-15 rollout. The verifier follows GitHub's documented issuer and claim
names, including `workflow_sha`, `job_workflow_sha`, `run_id`, `run_attempt`,
`actor_id`, `runner_environment`, `jti`, and time claims ([OIDC claim
reference](https://docs.github.com/en/actions/reference/security/oidc),
[OIDC token example](https://docs.github.com/en/actions/concepts/security/openid-connect)).
The 10-minute maximum token age/lifetime is a local admission ceiling, not a
claim about GitHub's issued token lifetime.

Synthetic RSA fixtures first failed to compile because the verifier was absent;
after implementation, a test caught and fixed the `exp == now` boundary. Focused
coverage now passes for exact identity, single-entry audience arrays, claim
mismatches, signature/key/JOSE rejection, freshness, duplicate fields and
noncanonical compact tokens. With Go 1.27.4 and caches on `/Volumes/worktree`:

```sh
GOTOOLCHAIN=go1.27.4 \
GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache \
GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache \
GOWORK=off GOPROXY=off \
go test ./livecanary -run '^TestVerifyGitHubActionsOIDCIdentity' -count=1
# PASS (0.820s)

GOTOOLCHAIN=go1.27.4 \
GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache \
GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache \
GOWORK=off GOPROXY=off \
go vet ./livecanary
# PASS
```

Exact-source self-review kept the verifier entrypoint and result type package-
internal until key trust, durable replay and broker integration are designed.
The focused test and `go vet` reran successfully at local commit `0f640f3`.

This does not establish production trust-root custody or JWKS discovery and
rotation; the function does not request a token, fetch keys, integrate with the
broker/Scale Set path, consume `jti` in durable replay state, or prove required
environment reviewer approval. The public workflow still has no OIDC token
permission configured, and no real token claims were observed. No GitHub,
runner, credential, Scale Set or host service was used. These remaining trust
and integration items are recorded for later; issue #1 remains OPEN, Project
#2 remains In progress, and the G01 Goal remains active.


### Offline OIDC token replay consumption — 2026-12-19

The next local G01 gap is now implemented in
`experiments/g01-scaleset/livecanary/github_oidc_replay.go`. The
package-internal verification-and-consumption entry rechecks that the OIDC
policy matches the exact approved public v3 workflow run, caller workflow,
selected reusable callee, repository IDs, actor, branch, environment, and
workflow SHAs. After signature and claim verification, it acquires the
existing account-pinned G01 journal lease and fsyncs a one-use record before
returning the identity to its caller.

The journal stores a domain-separated SHA-256 of `jti`, a digest of the
verified identity, run and attempt numbers, and the caller/callee workflow
SHAs. It never stores the OIDC token or raw `jti`. Duplicate token IDs are
rejected during append and journal replay; replay after process restart and
duplicate historical records both fail closed. The admission audience is
fixed to `gh-runnerd-g01-admission-v1`.

Synthetic RSA tests pass for a second valid token with the same `jti`, restart
replay, malformed duplicate history, policy/approval mismatch, and absence of
raw token material in the journal. The earlier verifier tests were rerun with
Go 1.27.4 and caches under `/Volumes/worktree`:

```sh
GOTOOLCHAIN=go1.27.4 \
GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache \
GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache \
GOWORK=off GOPROXY=off \
go test ./livecanary -run '^(TestJournalLocksBindsApprovalAndRetainsIncompleteIntent|TestJournalRejectsTornTailSymlinksAndSharedModes|TestAdmissionAuthorityChecksTheCurrentClaim|TestStrictJSONRejectsDuplicateAuthorityFields|TestVerifyGitHubActionsOIDCIdentity|TestVerifyAndConsumeGitHubActionsOIDCIdentity|TestJournalReplayRejectsDuplicateGitHubOIDCTokenIDs)' -count=1
# PASS (1.016s)

GOTOOLCHAIN=go1.27.4 \
GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache \
GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache \
GOWORK=off GOPROXY=off \
go test -race ./livecanary -run '^(TestVerifyAndConsumeGitHubActionsOIDCIdentity|TestJournalReplayRejectsDuplicateGitHubOIDCTokenIDs)' -count=1
# PASS (1.641s)

GOTOOLCHAIN=go1.27.4 \
GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache \
GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache \
GOWORK=off GOPROXY=off \
go vet ./livecanary
# PASS
```

This closes the local durable replay-state component. The helper is not yet
called by a broker or provider-effect path. Production key custody and JWKS
discovery/rotation, workflow OIDC permission, broker/effect integration, and
evidence of required environment reviewer approval remain queued. No real
token was requested; no GitHub, Scale Set, runner, credential, or host-service
operation was performed. Issue #1 stays OPEN, Project #2 stays In progress,
and the G01 Goal remains active.


### Offline GitHub OIDC JWKS parsing — 2026-12-19

`experiments/g01-scaleset/livecanary/github_oidc_jwks.go` now parses a bounded
JWKS document into the RSA public keys accepted by the offline RS256 verifier.
The parser rejects duplicate JSON members, oversized documents/keys, private
RSA parameters, ambiguous RSA key IDs, malformed base64url integers, weak or
invalid RSA parameters, and key metadata that cannot verify RS256. It accepts
other public key types as non-candidates so a mixed issuer key set can still
provide a compatible RSA signing key. Parsing follows the JWK Set structure in
[RFC 7517](https://www.rfc-editor.org/rfc/rfc7517).

GitHub's public OIDC discovery metadata advertises the issuer's JWKS endpoint
at `https://token.actions.githubusercontent.com/.well-known/jwks`
([discovery metadata](https://token.actions.githubusercontent.com/.well-known/openid-configuration)).
The package now also has a bounded source function: it requests only the fixed
discovery and JWKS HTTPS URLs, requires the advertised issuer and JWKS URI to
match those constants, uses Go's system certificate roots, rejects redirects,
and applies response-size and five-second timeout limits. It fetches fresh keys
on each call and has no stale-key fallback. These bytes are parsed by the
offline parser above.

No live issuer endpoint was called by this change or its tests, and no token
was requested. The source function is not wired into broker admission. System
CA trust is the current transport trust model; issuer-key custody and any
future trust-policy change, broker integration, workflow OIDC permission, and
reviewer-approval evidence remain queued for later work. The source tests use
an in-memory transport and confirm only the fixed URLs are requested, redirect
and invalid discovery responses fail closed, response limits are enforced,
and cancellation before or during response reading fails closed. Replay fixtures
derive approval expiry from the captured test time; the prior hard-coded 12:00
UTC approval expired when the wall clock passed 13:00.

Synthetic RSA fixtures verify that parsed keys feed the existing RS256 identity
verifier, including mixed public key sets and optional JWK metadata. Negative
coverage checks duplicate members and IDs, invalid use/key_ops/alg, malformed
modulus/exponent, private parameters, unsupported-only sets, oversized input,
and trailing JSON. With Go 1.27.4 and caches under `/Volumes/worktree`:

```sh
GOTOOLCHAIN=go1.27.4 \
GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache \
GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache \
GOWORK=off GOPROXY=off \
go test ./livecanary -run '^(TestParseGitHubActionsOIDCJWKS|TestVerifyGitHubActionsOIDCIdentity|TestVerifyAndConsumeGitHubActionsOIDCIdentity|TestJournalReplayRejectsDuplicateGitHubOIDCTokenIDs)$' -count=1
# PASS (0.477s)

GOTOOLCHAIN=go1.27.4 \
GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache \
GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache \
GOWORK=off GOPROXY=off \
go test -race ./livecanary -run '^(TestParseGitHubActionsOIDCJWKS|TestVerifyAndConsumeGitHubActionsOIDCIdentity|TestJournalReplayRejectsDuplicateGitHubOIDCTokenIDs)$' -count=1
# PASS (1.421s)

GOTOOLCHAIN=go1.27.4 \
GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache \
GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache \
GOWORK=off GOPROXY=off \
go test ./livecanary -count=1
# PASS (53.799s)

GOTOOLCHAIN=go1.27.4 \
GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache \
GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache \
GOWORK=off GOPROXY=off \
go vet ./livecanary
# PASS
```

The fixed-endpoint fetch layer and its verifier/replay integration were checked
separately:

```sh
GOTOOLCHAIN=go1.27.4 \
GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache \
GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache \
GOWORK=off GOPROXY=off \
go test ./livecanary -run '^(TestFetchGitHubActionsOIDCVerificationKeys|TestParseGitHubActionsOIDCJWKS|TestVerifyAndConsumeGitHubActionsOIDCIdentity|TestJournalReplayRejectsDuplicateGitHubOIDCTokenIDs)' -count=1
# PASS (0.760s)

GOTOOLCHAIN=go1.27.4 \
GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache \
GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache \
GOWORK=off GOPROXY=off \
go test -race ./livecanary -run '^(TestFetchGitHubActionsOIDCVerificationKeys|TestParseGitHubActionsOIDCJWKS|TestVerifyAndConsumeGitHubActionsOIDCIdentity|TestJournalReplayRejectsDuplicateGitHubOIDCTokenIDs)' -count=1
# PASS (1.891s)

GOTOOLCHAIN=go1.27.4 \
GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache \
GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache \
GOWORK=off GOPROXY=off \
go vet ./livecanary
# PASS
```

After the source-fetch changes, the full package suite also passed:

```sh
GOTOOLCHAIN=go1.27.4 \
GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache \
GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache \
GOWORK=off GOPROXY=off \
go test ./livecanary -count=1
# PASS (37.903s)
```

The key-source helper is deliberately not wired to broker/provider effects.
Its tests prove request construction and response validation with an in-memory
transport, not live DNS, TLS, issuer availability, or GitHub's key rotation
behavior. No runtime OIDC key request, token request, Scale Set, runner,
credential, or host-service operation was performed. Public issuer metadata
was consulted only to confirm the fixed discovery/JWKS URL values. Issue #1
stays OPEN, Project #2 stays In progress, and the G01 Goal remains active.


### Offline OIDC request capability and public admission policy — 2026-12-19

`github_oidc_request.go` now validates the job-scoped Actions OIDC request
capability, restricts its HTTPS endpoint to the Actions OIDC host pattern,
requests only the fixed `gh-runnerd-g01-admission-v1` audience, and bounds the
response. Redirects, preexisting audience parameters (including case aliases),
invalid capability values, non-JSON/duplicate/trailing responses, and malformed
compact tokens fail closed. `github_oidc_admission.go` derives expected claims
from the exact approved public GroupPolicy v3 record, refreshes issuer keys
before requesting a token, verifies the identity, and durably consumes `jti`
before returning. Synthetic tests cover the claim policy, request construction,
replay rejection, and environment capability parsing. GitHub documents that
Actions jobs need `id-token: write` to request an OIDC token and exposes the
request capability to the job ([OIDC reference](https://docs.github.com/en/actions/reference/security/oidc)).

This component is not connected to the executing broker path. The public
reusable runner workflow and its job both currently declare `permissions: {}`;
the caller proposal also declares `permissions: {}`. More importantly,
`experiments/g02-auth/broker_process.go` launches `g01-live` with only
`LANG=C` and `LC_ALL=C` (`invokeBrokerController`, `command.Env`), intentionally
stripping inherited credentials and the Actions OIDC request capability. A
production connection therefore needs a separately reviewed broker-mediated
token handoff and an appropriately scoped caller job permission. No environment
permission or subprocess inheritance was widened here. Until that handoff is
implemented and reviewed, the admission pipeline is only exercised with
synthetic key/token sources and must not be described as live admission.

With Go 1.27.4 and caches under `/Volumes/worktree`, the current worktree passed:

```sh
GOTOOLCHAIN=go1.27.4 \
GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache \
GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache \
GOWORK=off GOPROXY=off \
go test ./livecanary -run '^(TestGitHubOIDCPolicyFromApproval|TestAdmitGitHubActionsOIDCWithSyntheticSourcesConsumesBeforeReturn|TestReadGitHubActionsOIDCRequestCapabilityValidatesJobEnvironment|TestRequestGitHubActionsOIDCToken|TestValidateGitHubActionsOIDCTokenRequestURL|TestFetchGitHubActionsOIDCVerificationKeys|TestParseGitHubActionsOIDCJWKS|TestVerifyAndConsumeGitHubActionsOIDCIdentity|TestJournalReplayRejectsDuplicateGitHubOIDCTokenIDs)$' -count=1
# PASS (1.011s)

GOTOOLCHAIN=go1.27.4 \
GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache \
GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache \
GOWORK=off GOPROXY=off \
go test ./livecanary -count=1
# PASS (38.102s)

GOTOOLCHAIN=go1.27.4 \
GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache \
GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache \
GOWORK=off GOPROXY=off \
go test -race ./livecanary -run '^(TestGitHubOIDCPolicyFromApproval|TestAdmitGitHubActionsOIDCWithSyntheticSourcesConsumesBeforeReturn|TestReadGitHubActionsOIDCRequestCapabilityValidatesJobEnvironment|TestRequestGitHubActionsOIDCToken|TestFetchGitHubActionsOIDCVerificationKeys|TestParseGitHubActionsOIDCJWKS|TestVerifyAndConsumeGitHubActionsOIDCIdentity|TestJournalReplayRejectsDuplicateGitHubOIDCTokenIDs)$' -count=1
# PASS (2.120s)

GOTOOLCHAIN=go1.27.4 \
GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache \
GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache \
GOWORK=off GOPROXY=off \
go vet ./livecanary
# PASS
```

At the time of this OIDC-only verification, no live request, workflow
permission, GitHub write, runner/Scale Set, credential, or host operation had
occurred. Conditional Scale Set deletion support and broker-mediated OIDC
handoff were follow-up work at that point. The broker handoff status is
superseded by the implementation and verification below; conditional deletion
remains queued. Issue #1 remains OPEN, Project #2 remains In progress, and the
G01 Goal remains active.


### Offline broker OIDC capability handoff — 2026-12-19

The broker-to-controller OIDC handoff is now implemented in source and covered
with offline fixtures. The broker marks OIDC admission only for an experimental
controller invocation using the public GroupPolicy v3 profile, protocol v2
reusable-callee source, and a positive workflow run/actor identity. The child
still receives only `LANG` and `LC_ALL` by default. For that exact path, the
broker explicitly forwards only `ACTIONS_ID_TOKEN_REQUEST_URL` and
`ACTIONS_ID_TOKEN_REQUEST_TOKEN`, after bounding their sizes and rejecting line
breaks; missing or oversized values reject before the child starts. Management
credentials and all other parent environment variables remain excluded.

`g01-live` derives the admission policy from its selected public v3 controller
approval. After validating the signed handoff and durably recording its
consumption, it refreshes the fixed GitHub issuer keys, requests the fixed
audience token, verifies exact caller/reusable-callee identity and durably
consumes `jti` before reading the credential pipe. A failed admission leaves
credential bytes unread. Tests use synthetic request capabilities, key/token
sources and process fixtures only.

The currently deployed public caller and reusable-runner workflow still declare
`permissions: {}`. Consequently they do not currently provide the OIDC request
capability, and this broker path fails closed before child launch. Separate
inert successor templates are added below with `id-token: write` scoped only to
the caller's reusable-workflow job and the called canary job. They are not
installed, and the runner-group allowlist still names the existing worker SHA.
No deployed workflow permission was changed and no real token was requested.

The initial broker-process regression failed because the child did not receive
the two explicitly requested OIDC variables. After the scoped handoff change,
the targeted boundary checks passed with Go 1.27.4 and caches under
`/Volumes/worktree`:

```sh
GOTOOLCHAIN=go1.27.4 \
GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache \
GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache \
GOWORK=off GOPROXY=off \
go test . -run '^(TestBrokerHandoffForwardsOnlyOIDCCapabilityWhenRequested|TestBrokerHandoffRequiresBoundedOIDCCapabilityWhenAdmissionRequested|TestBrokerHandoffOIDCAdmissionRequiresPublicReusableV3Run|TestBrokerHandoffCarrierBoundedChildFailures|TestBrokerHandoffPostMintGuardAndPermanentAttempt)$' -count=1
# PASS (4.387s)

GOTOOLCHAIN=go1.27.4 \
GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache \
GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache \
GOWORK=off GOPROXY=off \
go test -race . -run '^(TestBrokerHandoffForwardsOnlyOIDCCapabilityWhenRequested|TestBrokerHandoffRequiresBoundedOIDCCapabilityWhenAdmissionRequested|TestBrokerHandoffOIDCAdmissionRequiresPublicReusableV3Run|TestBrokerHandoffPostMintGuardAndPermanentAttempt)$' -count=1
# PASS (6.379s)

GOTOOLCHAIN=go1.27.4 \
GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache \
GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache \
GOWORK=off GOPROXY=off \
go test ./livecanary -run '^(TestControllerExperimentV3|TestGitHubOIDCPolicyFromApproval|TestAdmitCurrentGitHubActionsOIDCRejectsMissingCapabilityBeforeNetwork|TestAdmitGitHubActionsOIDCWithSyntheticSourcesConsumesBeforeReturn|TestRequestGitHubActionsOIDCToken)' -count=1
# PASS (0.573s)

GOTOOLCHAIN=go1.27.4 \
GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache \
GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache \
GOWORK=off GOPROXY=off \
go test -race ./livecanary -run '^(TestControllerExperimentRequiresOIDCOnlyForPublicV3ReusableController|TestControllerExperimentV3OIDCAdmissionRunsBeforeCredentialRead|TestAdmitCurrentGitHubActionsOIDCRejectsMissingCapabilityBeforeNetwork|TestAdmitGitHubActionsOIDCWithSyntheticSourcesConsumesBeforeReturn|TestVerifyAndConsumeGitHubActionsOIDCIdentity|TestJournalReplayRejectsDuplicateGitHubOIDCTokenIDs)$' -count=1
# PASS (1.592s)

GOTOOLCHAIN=go1.27.4 GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache GOWORK=off GOPROXY=off go vet .
# PASS

GOTOOLCHAIN=go1.27.4 GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache GOWORK=off GOPROXY=off go vet ./livecanary
# PASS
```

Post-integration verification was run on this exact worktree with Go 1.27.4 and
caches under `/Volumes/worktree`:

```sh
GOTOOLCHAIN=go1.27.4 GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache GOWORK=off GOPROXY=off go test ./livecanary -count=1
# PASS (63.416s)

# From experiments/g02-auth:
GOTOOLCHAIN=go1.27.4 GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache GOWORK=off GOPROXY=off go test . -count=1
# PASS (107.449s)

GOTOOLCHAIN=go1.27.4 GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache GOWORK=off GOPROXY=off go test -race ./livecanary -run '^(TestControllerExperimentRequiresOIDCOnlyForPublicV3ReusableController|TestControllerExperimentV3OIDCAdmissionRunsBeforeCredentialRead|TestAdmitCurrentGitHubActionsOIDCRejectsMissingCapabilityBeforeNetwork|TestAdmitGitHubActionsOIDCWithSyntheticSourcesConsumesBeforeReturn|TestVerifyAndConsumeGitHubActionsOIDCIdentity|TestJournalReplayRejectsDuplicateGitHubOIDCTokenIDs)$' -count=1
# PASS (1.552s)

# From experiments/g02-auth:
GOTOOLCHAIN=go1.27.4 GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache GOWORK=off GOPROXY=off go test -race . -run '^(TestBrokerHandoffForwardsOnlyOIDCCapabilityWhenRequested|TestBrokerHandoffRequiresBoundedOIDCCapabilityWhenAdmissionRequested|TestBrokerHandoffOIDCAdmissionRequiresPublicReusableV3Run|TestBrokerHandoffCarrierBoundedChildFailures|TestBrokerHandoffPostMintGuardAndPermanentAttempt)$' -count=1
# PASS (9.444s)

GOTOOLCHAIN=go1.27.4 GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache GOWORK=off GOPROXY=off go vet ./livecanary
# PASS

# From experiments/g02-auth:
GOTOOLCHAIN=go1.27.4 GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache GOWORK=off GOPROXY=off go vet .
# PASS

git diff --check
# PASS
```

No push, PR, review, merge, deployed workflow permission change, real OIDC
request, runner/Scale Set, credential, or host operation occurred. Conditional
Scale Set deletion support remains queued. The deployed public workflow still
needs the reviewed OIDC successor, a matching runner-group workflow pin, and
readback; those steps do not block this local implementation work. Issue #1
stays OPEN, Project #2 stays In progress, and the G01 Goal remains active.


### Inert public workflow successor for OIDC admission — 2026-12-19

Added
`experiments/g01-canary-assets/canary-public-caller-oidc.proposal.yml.template`
and `canary-public-runner-oidc.proposal.yml.template` as an uninstalled
successor pair. Both keep workflow-level `permissions: {}` and grant only
`id-token: write` at the caller's reusable-workflow job and the called canary
job. The existing protected-repository, main-ref, caller-SHA, actor, first-run,
environment, and runner-group checks remain in the candidate. The caller
requires the future worker's reviewed full SHA. Existing public workflow files
and the exact deployed-worker snapshot remain unchanged. GitHub documents that
the job needs `id-token: write` to request a token and that reusable-workflow
permissions cannot be elevated beyond the caller's grant
([OIDC permissions](https://docs.github.com/en/actions/reference/security/oidc),
[reusable workflow permissions](https://docs.github.com/en/actions/reference/workflows-and-actions/reusing-workflow-configurations)).

The new static contract test first failed because the successor files did not
exist. After adding the inert proposals, the focused contract tests and
`actionlint` passed. With Go 1.27.4 and caches under `/Volumes/worktree`:

```sh
GOTOOLCHAIN=go1.27.4 GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache GOWORK=off GOPROXY=off go test ./scripts -run '^(TestG01PublicOIDCProposalScopesTokenPermissionToCanaryCall|TestG01PublicDispatchWorkflowFilesAreExactAndInertUntilProtected|TestG01CanaryCallerWaitsForProtectedEnvironmentBeforePinnedCallee)$' -count=1
# PASS (0.126s)

actionlint -no-color -ignore 'label "g01-0a91314103f04c8384fb6d82cb2273f7" is unknown' experiments/g01-canary-assets/canary-public-caller-oidc.proposal.yml.template experiments/g01-canary-assets/canary-public-runner-oidc.proposal.yml.template
# PASS

git diff --check
# PASS
```

This is local workflow evidence only. The successor pair is not installed in
`1XP-AI/gh-runnerd-public-canary`, its worker SHA is not approved, and group #3
still allowlists the previously read-back worker. No workflow was dispatched.
Keep the Goal active, issue #1 OPEN, and Project #2 In progress until the
remaining acceptance evidence is complete.


### Offline multi-reviewer environment policy alignment — 2026-12-19

The public canary environment currently has three eligible user reviewers,
while the v3 broker and controller observers previously required exactly one.
That mismatch would reject the configured environment and any approval from a
reviewer other than the one pinned in the old policy shape.

The v3 group policy now supports a sorted list of up to five additional user
IDs alongside its existing primary reviewer ID, preserving the existing
single-reviewer encoding. This covers GitHub's six-reviewer maximum, where one
configured reviewer is sufficient for approval ([deployment environment
rules](https://docs.github.com/en/actions/reference/workflows-and-actions/deployments-and-environments)).
Both broker and controller readback require the observed reviewer set to equal
the pinned set, reject duplicate, unlisted, or team reviewers, and accept one
or more approval records only when every approver is pinned, distinct, and not
the workflow actor. The local fixtures
cover the configured three-reviewer shape, approval by either additional
reviewer, multiple valid approvals, and wrong or duplicate identities.

The first policy-schema test failed because the strict v3 decoder rejected the
additional reviewer field. After implementation, the focused G02 policy and
broker-observer tests and G01 controller preflight test passed with Go 1.27.4
and caches under `/Volumes/worktree`. No live environment read, GitHub write,
workflow dispatch, runner, credential, or host operation occurred. Reviewer
IDs are recorded in the public environment readback above, but no current
operator-approved policy file was read or updated. This local implementation
does not change the environment or launch a canary.


### Public OIDC immutable-subject contract readback — 2026-12-19

Read-only `gh` readback reports public target `1XP-AI/gh-runnerd-public-canary`
was created at `2026-12-18T06:51:46Z` with repository ID `1501663024`; the
owner ID is `258160258`. Its OIDC customization endpoint returns
`use_default=true`, `use_immutable_subject=true`, and no custom
`include_claim_keys`. GitHub documents that repositories created after
2026-07-15 use immutable owner/repository IDs in the `sub` claim, and lists
`workflow_ref`, `workflow_sha`, `job_workflow_ref`, and `job_workflow_sha` as
supported claims ([OIDC reference](https://docs.github.com/en/actions/reference/security/oidc),
[reusable workflow claim semantics](https://docs.github.com/en/actions/how-tos/secure-your-work/security-harden-deployments/oidc-with-reusable-workflows)).

The expected environment subject is therefore
`repo:1XP-AI@258160258/gh-runnerd-public-canary@1501663024:environment:g01-public-canary-approval`.
The local verifier constructs that immutable subject from the supplied v3
approval's owner, repository and environment IDs and separately pins caller
and reusable-callee workflow refs and SHAs. This closes the subject-format assumption for the
read-back target. No workflow has requested a token, so actual issued claims,
runtime permission propagation, and end-to-end token verification remain
unobserved. The deployed workflows still use `permissions: {}`; inert OIDC
successors remain local. No setting or workflow was changed.


### Public v4/v3 controller OIDC admission guard — 2026-12-19

Deep review found a version mismatch in the controller's OIDC gate. The
selector accepts `PublicPolicy` versions 3 and 4, while the valid public
Free-plan profile is `PublicPolicy v4` with `GroupPolicy v3`. The guard checked
only `PublicPolicy v3`, so the accepted public v4/v3 controller path could
reach the credential read without OIDC admission.

Added a regression test for the valid v4/v3 combination. It first failed with
`valid public v4/v3 reusable controller did not require job-scoped OIDC
admission`. The guard now requires admission for controller mode, the public
GroupPolicy v3 profile, reusable-callee source, and either supported public
policy version. Legacy/private profiles and paired-terminal mode remain
outside this OIDC gate.

From `experiments/g01-scaleset`, with Go 1.27.4 and caches under
`/Volumes/worktree/.cache`:

```sh
GOTOOLCHAIN=go1.27.4 GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache GOWORK=off GOPROXY=off go test ./livecanary -run '^TestControllerExperimentRequiresOIDCForPublicV4ReusableController$' -count=1
# FAIL before implementation: public v4/v3 did not require OIDC admission

GOTOOLCHAIN=go1.27.4 GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache GOWORK=off GOPROXY=off go test ./livecanary -run '^(TestControllerExperimentRequiresOIDCForPublicV4ReusableController|TestControllerExperimentV3OIDCAdmissionRunsBeforeCredentialRead)$' -count=1
# PASS (0.329s)

GOTOOLCHAIN=go1.27.4 GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache GOWORK=off GOPROXY=off go test -race ./livecanary -run '^(TestControllerExperimentRequiresOIDCForPublicV4ReusableController|TestControllerExperimentV3OIDCAdmissionRunsBeforeCredentialRead)$' -count=1
# PASS (1.384s)

GOTOOLCHAIN=go1.27.4 GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache GOWORK=off GOPROXY=off go test ./livecanary -count=1
# PASS (33.099s)
```

No OIDC token was requested and no workflow, GitHub setting, runner,
credential, Scale Set, or host service was changed. This closes the local
version-selection bypass; live token issuance, exact source review, runtime
qualification, and canary execution remain unobserved or deferred.


### Public OIDC process-handoff fail-closed boundary — 2026-12-19

Follow-up review found that the controller selector supplied OIDC admission
for the supported public route, but the lower-level process-handoff create and
phase functions treated a missing admission callback as optional. A direct
internal call with a valid public `GroupPolicy v3` approval could therefore
consume the credential pipe and reach the API factory without OIDC admission.

The regression now uses the public canary approval shape and checks both create
and controller-phase handoffs. Before the fix, the create regression failed:
`public v3 handoff without OIDC admission crossed the API boundary: err=<nil>
factories=1`. The handoff boundary now rejects a missing callback for public
controller GroupPolicy v3 before reading credentials; injected admission errors
also remain fail-closed. Private/legacy and paired-terminal behavior is
preserved. Tests verify both public paths reject before credential consumption
or API construction.

From `experiments/g01-scaleset`, with Go 1.27.4 and caches under
`/Volumes/worktree/.cache`:

```sh
GOTOOLCHAIN=go1.27.4 GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache GOWORK=off GOPROXY=off go test ./livecanary -run '^(TestControllerProcessHandoffV3RejectsMissingOIDCAdmission|TestControllerProcessHandoffV3PhaseRejectsMissingOIDCAdmission|TestControllerProcessHandoffV3ConcurrentOnce|TestControllerProcessHandoffV3PhaseBinding|TestControllerExperimentV3OIDCAdmissionRunsBeforeCredentialRead|TestControllerExperimentRequiresOIDCForPublicV4ReusableController)$' -count=1
# PASS (0.741s)

GOTOOLCHAIN=go1.27.4 GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache GOWORK=off GOPROXY=off go test -race ./livecanary -run '^(TestControllerProcessHandoffV3RejectsMissingOIDCAdmission|TestControllerProcessHandoffV3PhaseRejectsMissingOIDCAdmission|TestControllerProcessHandoffV3ConcurrentOnce|TestControllerProcessHandoffV3PhaseBinding|TestControllerExperimentV3OIDCAdmissionRunsBeforeCredentialRead|TestControllerExperimentRequiresOIDCForPublicV4ReusableController)$' -count=1
# PASS (1.658s)

GOTOOLCHAIN=go1.27.4 GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache GOWORK=off GOPROXY=off go test ./livecanary -count=1
# PASS (40.920s)

GOTOOLCHAIN=go1.27.4 GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache GOWORK=off GOPROXY=off go vet ./livecanary
# PASS
```

`git diff --check` passed. No workflow, token, GitHub setting, runner,
credential, Scale Set, or host service was used or changed. This closes an
offline internal admission gap; conditional Scale Set deletion and the other
live qualification gates remain recorded follow-ups and did not stop this
local work. Issue #1 remains OPEN and Project #2 remains In progress.


### G01 core partition and public approval fixture correction — 2026-12-20

The official Go 1.27.4 G01 core gate initially timed out in its untagged
remainder partition at the existing 45-second package limit. The named
`TestInvalidOwnedProofCannotBeClearedBeforeFirstCleanup/inspect/nil_object/file_reopen`
phase passed in isolation in 1.501s, so the evidence did not attribute the
timeout to that case. The default G01 remainder now runs through the existing
disjoint test-name ranges, with examples and fuzz seeds in their own process.
Every test process retains `-race -count=1 -timeout=45s` and `./...` discovery;
the tagged tests and their 120-second process caps were unchanged by this core
partition. The later JIT expiry subpartitions are recorded below. The tooling contract
asserts each command and exact-once routing for sentinels across packages.

The first post-partition core run then exposed a stale public-environment
fixture in `TestSessionReplacementV3PreflightPermitsPublicApprovalReads`:
the policy pinned three reviewers while the fixture returned only one. The
fixture now derives all configured reviewers from the policy. Its process
handoff supplies a synthetic OIDC admission callback and verifies one callback
for the public v3 controller path; the separate missing-callback regressions
continue to cover fail-closed behavior. No production policy was relaxed.

Using Go 1.27.4 with cache and temporary files on `/Volumes/worktree`, offline
network resolution disabled, and no GitHub or host operations:

```sh
GOTOOLCHAIN=go1.27.4 GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache GOTMPDIR=/Volumes/worktree/.tmp/gh-runnerd-g01/go-tmp TMPDIR=/Volumes/worktree/.tmp/gh-runnerd-g01 GOWORK=off GOPROXY=off go test ./scripts -run '^TestToolingDefaultG01PartitionsRun$' -count=1
# PASS (110.133s)

cd experiments/g01-scaleset
GOTOOLCHAIN=go1.27.4 GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache GOTMPDIR=/Volumes/worktree/.tmp/gh-runnerd-g01/go-tmp TMPDIR=/Volumes/worktree/.tmp/gh-runnerd-g01 GOWORK=off GOPROXY=off go test -race -count=1 -timeout=120s -tags=g01_pair_fixture -run '^TestSessionReplacementV3PreflightPermitsPublicApprovalReads$' ./livecanary
# PASS (2.491s)

cd ../..
GOTOOLCHAIN=go1.27.4 GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache GOTMPDIR=/Volumes/worktree/.tmp/gh-runnerd-g01/go-tmp TMPDIR=/Volumes/worktree/.tmp/gh-runnerd-g01 GOWORK=off GOPROXY=off GOAUTH=off GOEXPERIMENT= OFFLINE_EXPERIMENT_MODULE=experiments/g01-scaleset OFFLINE_EXPERIMENT_PROFILE=core bash scripts/check-offline-experiments.sh
# PASS: offline experiment checks passed: 1 module(s)
```

The full core gate completed its race-instrumented untagged, command, tagged
fixture, and vet partitions. The failure was in the test fixture, not a live
acceptance result. The gate did not contact GitHub, dispatch a workflow, use a
runner or credential, create or delete a Scale Set, or access a host service.
Issue #1 stays OPEN and Project #2 stays In progress while live acceptance and
the conditional-delete capability remain outstanding.

The complementary JIT profile then exposed two further offline-fixture
issues. First, `TestJITBoundaryExpiryAtEveryAppend/before-jit/15` exhausted its
three-second per-case deadline when run as the fifteenth case in the complete
expiry family; the same case passed alone in 4.297s. The family is now divided
into eight disjoint invocations: before-JIT targets 1–5, 6–10, and 11–15;
JIT-loss targets 1–5, 6–10, 11–15, and 16; plus the slow-append witness. The
three-second per-case deadline, all 31 append targets, the slow witness, race
instrumentation, and each 120-second command cap remain intact. Routing tests
check each synthetic/current nested test name executes exactly once.

The first JIT profile also found that
`TestJITBoundaryV3PreflightPermitsPublicApprovalReads` used a public v3
approval without its synthetic process OIDC-admission callback. The fixture
now injects the callback and asserts one invocation; the isolated race test
passed in 3.071s. This is test-only wiring and does not weaken the missing
callback rejection tests.

The focused selector and tooling contracts passed, followed by the complete
JIT profile under Go 1.27.4. Output was `offline experiment checks passed: 1
module(s)`. All test/build caches remained under `/Volumes/worktree`; the
profile performed no GitHub, workflow, runner, credential, Scale Set, or host
service operation.

The follow-up tooling results and JIT invocation were:

```sh
cd experiments/g01-scaleset
GOTOOLCHAIN=go1.27.4 GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache GOTMPDIR=/Volumes/worktree/.tmp/gh-runnerd-g01/go-tmp TMPDIR=/Volumes/worktree/.tmp/gh-runnerd-g01 GOWORK=off GOPROXY=off go test -race -count=1 -timeout=120s -tags=g01_pair_fixture -run '^TestJITBoundaryExpiryAtEveryAppend$/^before-jit$/^1[1-5]$' ./livecanary
# PASS (17.480s)

GOTOOLCHAIN=go1.27.4 GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache GOTMPDIR=/Volumes/worktree/.tmp/gh-runnerd-g01/go-tmp TMPDIR=/Volumes/worktree/.tmp/gh-runnerd-g01 GOWORK=off GOPROXY=off go test -race -count=1 -timeout=120s -tags=g01_pair_fixture -run '^TestJITBoundaryV3PreflightPermitsPublicApprovalReads$' ./livecanary
# PASS (3.071s)

cd ../..
GOTOOLCHAIN=go1.27.4 GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache GOTMPDIR=/Volumes/worktree/.tmp/gh-runnerd-g01/go-tmp TMPDIR=/Volumes/worktree/.tmp/gh-runnerd-g01 GOWORK=off GOPROXY=off go test ./scripts -run '^(TestToolingG01ProfileRouting|TestToolingSessionReplacementPartitionDisjoint|TestToolingG01ProfileFailuresCleanUp)$' -count=1
# PASS (13.499s)

GOTOOLCHAIN=go1.27.4 GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache GOTMPDIR=/Volumes/worktree/.tmp/gh-runnerd-g01/go-tmp TMPDIR=/Volumes/worktree/.tmp/gh-runnerd-g01 GOWORK=off GOPROXY=off GOAUTH=off GOEXPERIMENT= OFFLINE_EXPERIMENT_MODULE=experiments/g01-scaleset OFFLINE_EXPERIMENT_PROFILE=jit bash scripts/check-offline-experiments.sh
# PASS: offline experiment checks passed: 1 module(s)
```


### Public canary settings and source readback — 2026-12-20

Read-only `gh` CLI calls confirmed the dedicated target remains public, its
default branch is `main` at `0e00fcbe3a11706a518ab107a1d6246095c742e7`, and
`G01_PUBLIC_CALLER_SHA` equals that commit. The caller and worker workflow
blobs are `3a0a85d9376fa3c5457b882a4fdbd3536bdaad49` and
`b2dc0819a8632bab6c75de72453f5c2ee5ae40f1`; the worker remains pinned by the
caller to `ac8314209e98298285d8a38861fed9d7ec7eb584`. The caller's fixed actor
ID `927149` matches the authenticated `jjangg96` account. The repository has
zero Actions runs. The installed worker only checks its disposable Linux
ARM64 environment and emits a heartbeat; it does not exercise Scale Set
creation, ACK, acquisition, JIT or drain.

Runner group #3 still selects only `1XP-AI/gh-runnerd-public-canary`, allows
public repositories, restricts workflows, and has zero registered runners.
The documented group-detail endpoint returns the selected workflow, and the
current `main` caller uses the same reusable-workflow pin:

`1XP-AI/gh-runnerd-public-canary/.github/workflows/canary-public-runner.yml@ac8314209e98298285d8a38861fed9d7ec7eb584`

The runner-group repository endpoint lists only the public canary. The earlier
`/workflows` subroute's 404 was a failed lookup path; the exact full-SHA
allowlist is now verified. Group #3 reports
`workflow_restrictions_read_only: false`. Default group #1 still has
public-repository access disabled and one runner. The target ruleset is active
on the default branch, and the approval environment's only deployment branch
is `main`; it retains the three configured reviewers and prevents self-review.

Installation `159941845` remains in selected-repository mode and reports
`metadata: read`, `actions: write`, and
`organization_self_hosted_runners: write`. The user confirmed saving access
for the public test repository only. The installation-repository read endpoint
still returns HTTP 403 because this `gh` identity lacks the `user` scope, so
that selection is not independently confirmed by the API. No additional auth
scope was requested. The organization-level runner-management permission
remains a least-privilege and broker-boundary follow-up.

#### Credential custody source trace

The current handoff narrows environment inheritance but does not keep tokens
inside the broker process. `experiments/g02-auth/broker.go:489-500` serializes
the installation and verification tokens into the handoff payload, and
`experiments/g02-auth/broker.go:590` clones it into controller handoff state.
The broker launches a separate
controller with an explicit environment (`broker_process_handoff.go:76-83,
118-126`) and writes that payload to the child's stdin
(`broker_process_handoff.go:142-153`). The controller reads and checks the
payload (`livecanary/controller_process_handoff.go:95-116`), then the create
path validates decoded credentials and passes them to its API factory
(`livecanary/controller_handoff_entry.go:32-45`). The source path transfers
tokens to the controller process; it does not establish whether a later worker
subprocess inherits them, because no Scale Set job has run. Broker-only custody,
production trust-root authority, and worker/runtime isolation remain separate
follow-up evidence. No provider or credential code changed for this record.

No workflow was dispatched or changed, and no runner, credential, Scale Set
or host service was used. Issue #1 remains OPEN and Project #2 remains In
progress. The unavailable workflow-list readback, App repository-list readback,
production provenance/trust-root, broker-only execution, conditional cleanup,
runtime/isolation/resource qualification, and separately authorized public
Scale Set/JIT canary remain unresolved.


### Pre-run App REST admission for the public controller — 2026-12-20

The worker's job-scoped OIDC token cannot bootstrap the Scale Set that must
start that worker. The public reusable-callee controller path now uses the
existing broker-signed App REST provenance instead: the broker's pinned
workflow observer verifies the preapproved run, actor, repository, SHA, ref,
workflow path, first attempt, full-SHA reusable callee, and v3 environment
reviewer policy/approval before signing. The broker repeats the final workflow
check after read-only preflight and before minting the management token. The
controller verifies the receipt and separate issuer binding before reading the
credential payload. For this exact reusable-callee source, the broker does not
forward `ACTIONS_ID_TOKEN_REQUEST_URL` or its request capability. Other public
controller sources retain the OIDC requirement.

The pinned Scale Set message still carries a candidate run ID and repository.
The listener compares those fields with the fixed run ID in the approved file,
then calls `SDKAPI.VerifyRun` before returning to the SDK ACK path; the journal
records the admitted request before the subsequent acquisition call. This
remains a one-shot, exact-run experimental path. It does not create a
foreground host service or establish production trust-root/signing-key
custody, and the management credential still crosses into the controller over
bounded stdin. Worker-side secret inheritance and runtime isolation remain
unproven until an authorized canary.

TDD red: before the implementation,
`TestControllerExperimentUsesSignedRunProvenanceBeforeCredentialHandoff`,
`TestControllerProcessHandoffV3AcceptsSignedRunProvenanceWithoutJobOIDC`, and
`TestControllerProcessHandoffV3PhaseAcceptsSignedRunProvenanceWithoutJobOIDC`
failed because the valid signed pre-run receipt was still rejected without a
worker-job OIDC capability. After the change, focused controller, handoff and
broker tests passed normally and under `-race`:

```sh
cd experiments/g01-scaleset
GOTOOLCHAIN=go1.27.4 GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache GOWORK=off GOPROXY=off go test ./livecanary -run '^(TestControllerExperimentUsesSignedRunProvenanceBeforeCredentialHandoff|TestControllerProcessHandoffV3AcceptsSignedRunProvenanceWithoutJobOIDC|TestControllerProcessHandoffV3PhaseAcceptsSignedRunProvenanceWithoutJobOIDC)$' -count=1
# FAIL before implementation: all three rejected the valid signed receipt without OIDC.

cd experiments/g01-scaleset
GOTOOLCHAIN=go1.27.4 GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache GOWORK=off GOPROXY=off go test ./livecanary -run '^(TestControllerExperiment|TestControllerProcessHandoffV3|TestControllerV3)' -count=1
GOTOOLCHAIN=go1.27.4 GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache GOWORK=off GOPROXY=off go test -race ./livecanary -run '^(TestControllerExperiment|TestControllerProcessHandoffV3|TestControllerV3)' -count=1

cd ../g02-auth
GOTOOLCHAIN=go1.27.4 GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache GOWORK=off GOPROXY=off go test . -run '^(TestBrokerHandoff|TestBrokerExperimentV3FinalGETFencesCalleeBeforeMintAndHandoff|TestBrokerExperimentV3RepeatsCalleeFenceAfterWritePreflight)$' -count=1
GOTOOLCHAIN=go1.27.4 GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache GOWORK=off GOPROXY=off go test -race . -run '^(TestBrokerHandoff|TestBrokerExperimentV3FinalGETFencesCalleeBeforeMintAndHandoff|TestBrokerExperimentV3RepeatsCalleeFenceAfterWritePreflight)$' -count=1
```

The complete offline experiment profiles were not rerun. The auth-boundary
change still needs an independent review before any PR/merge. No live workflow,
Scale Set, runner, credential, or host service was used; Default group #1 was
untouched. The user deferred the conditional-cleanup investigation. Issue #1
remains OPEN and Project #2 remains In progress.


### Complete G01 and G02 offline profiles — 2026-12-20

At `c3672bb54010a0ed09ef13821e14d721ff7b79ad`, the complete reviewed offline
profiles for G01 Scale Set and G02 authentication both passed with Go 1.27.4.
Each run used `scripts/check-offline-experiments.sh`, including its full race
test partitions, tagged synthetic command fixtures where applicable, and
`go vet`. Both commands exited 0. Go build, module and temporary caches were
kept on external worktree storage; host-specific paths are intentionally
omitted:

```sh
GOTOOLCHAIN=go1.27.4 GOCACHE="$WORKTREE_CACHE_ROOT/gh-runnerd-gocache" GOMODCACHE="$WORKTREE_CACHE_ROOT/gh-runnerd-gomodcache" GOTMPDIR="$WORKTREE_TMP_ROOT/g01/go-tmp" TMPDIR="$WORKTREE_TMP_ROOT/g01" GOWORK=off GOPROXY=off GOAUTH=off GOEXPERIMENT= OFFLINE_EXPERIMENT_MODULE=experiments/g01-scaleset bash scripts/check-offline-experiments.sh
GOTOOLCHAIN=go1.27.4 GOCACHE="$WORKTREE_CACHE_ROOT/gh-runnerd-gocache" GOMODCACHE="$WORKTREE_CACHE_ROOT/gh-runnerd-gomodcache" GOTMPDIR="$WORKTREE_TMP_ROOT/g02/go-tmp" TMPDIR="$WORKTREE_TMP_ROOT/g02" GOWORK=off GOPROXY=off GOAUTH=off GOEXPERIMENT= OFFLINE_EXPERIMENT_MODULE=experiments/g02-auth bash scripts/check-offline-experiments.sh
```

The R1 credentials module and root Public CI matrix were not part of this
recheck. These offline results do not satisfy live canary acceptance. Keep the
remaining live-only items recorded—production trust-root/key custody,
broker-only token custody and worker inheritance/isolation, provider-side
conditional cleanup (deferred by the user), runtime qualification, and
separate concrete public canary authorization—and continue safe offline G01
work without waiting on them. No workflow, GitHub setting, runner, credential,
Scale Set or host service was used; Default group #1 remains untouched. Issue
#1 remains OPEN and Project #2 remains In progress.


### Public canary configuration readback — 2026-12-20

Read-only `gh` checks confirmed `1XP-AI/gh-runnerd-public-canary` is public
with `main` at `0e00fcbe3a11706a518ab107a1d6246095c742e7`. The branch is
protected by active organization ruleset `Protect G01 public canary main`
(ID `29884877`). Repository variable `G01_PUBLIC_CALLER_SHA` matches that
commit. The public caller and runner workflows are active; the caller pins the
runner workflow to full SHA
`ac8314209e98298285d8a38861fed9d7ec7eb584`. The approval environment requires
reviewers, prevents self-review, and permits deployments from `main` only.

Runner group #3 selects only the public canary repository, allows public
repositories, and reports workflow restriction enabled; it has zero runners.
The group object explicitly lists exactly
`1XP-AI/gh-runnerd-public-canary/.github/workflows/canary-public-runner.yml@ac8314209e98298285d8a38861fed9d7ec7eb584`.
The separate selected-workflow-list endpoint returns HTTP 404, but the group
object provides the exact configured allowlist. The Actions run list is empty.
Default group #1 still has public repositories disabled and was not changed.
The GitHub App installation's repository-list API remains unavailable to the
current `gh` token; the user-confirmed UI selection includes the public canary
and excludes the private canary.

At the pinned worker commit, the fetched file's Git blob is
`b2dc0819a8632bab6c75de72453f5c2ee5ae40f1`, matching both the development
repository's canonical `.github/workflows/canary-public-runner.yml` and its
public-target fixture. `TestG01PublicDispatchWorkflowFilesAreExactAndInertUntilProtected`
passed with Go 1.27.4. This verifies source synchronization and the static
contract only; it does not establish runtime behavior.

This is configuration readback only. No workflow was dispatched, and no
runner, Scale Set, credential, or host service was used. The App repository-list
API limitation and live-only gates are tracked follow-ups; they do not stop
safe offline development. Issue #1 remains OPEN and Project #2 remains In
progress.


### Public v3 verification-token minimization — 2026-12-20

The G02 broker continues using the supplied verification token for its own
workflow provenance and final pre-mint checks. For the exact public reusable-
callee controller `create` path, it now omits that separate token from the
child's credential JSON. The controller uses the already repository-scoped App
installation token for workflow run, environment, approval, and job reads. The
fallback requires a valid public v3 group policy and no organization-wide
management scope; explicit verification credentials remain preferred. Other
profiles and handoff phases continue forwarding the separate credential.

TDD red: the new public preflight case first failed because a public v3
controller without the second token was rejected (`public preflight
accepted=false want=true`; `approval rejected`). The new broker-route test also
failed to build before its token-selection helper existed. After the fix, the
focused public preflight, full public run/environment/job observation, exact
preflight request-scope, and broker handoff tests passed normally and under the
race detector. `go vet ./livecanary` and `go vet .` also passed:

```sh
cd experiments/g01-scaleset
GOTOOLCHAIN=go1.27.4 GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache GOWORK=off GOPROXY=off go test ./livecanary -run '^(TestPublicFreePreflightRequiresPublicRepositoryGroupAndApproval|TestCredentialValidationAllowsInstallationTokenForPublicV3WorkflowReadsOnly|TestScopedPreflightRequestsPublicProfileIncludesApprovalReads|TestObservePublicRESTJobSelectsCanaryAfterEnvironmentApproval|TestObserveRESTJobRejectsSourceAndAttemptAmbiguity)$' -count=1
GOTOOLCHAIN=go1.27.4 GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache GOWORK=off GOPROXY=off go test -race ./livecanary -run '^(TestPublicFreePreflightRequiresPublicRepositoryGroupAndApproval|TestCredentialValidationAllowsInstallationTokenForPublicV3WorkflowReadsOnly|TestScopedPreflightRequestsPublicProfileIncludesApprovalReads|TestObservePublicRESTJobSelectsCanaryAfterEnvironmentApproval|TestObserveRESTJobRejectsSourceAndAttemptAmbiguity)$' -count=1

cd ../g02-auth
GOTOOLCHAIN=go1.27.4 GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache GOWORK=off GOPROXY=off go test . -run '^(TestBrokerChildVerificationTokenIsOmittedOnlyForPublicReusableCreate|TestBrokerHandoffUsesSignedRESTAdmissionForPublicReusableRun)$' -count=1
GOTOOLCHAIN=go1.27.4 GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache GOWORK=off GOPROXY=off go test -race . -run '^(TestBrokerChildVerificationTokenIsOmittedOnlyForPublicReusableCreate|TestBrokerHandoffUsesSignedRESTAdmissionForPublicReusableRun)$' -count=1
```

This narrows one token's exposure; it does not establish broker-only custody.
The installation/management token still crosses bounded stdin into the
controller, and worker inheritance/isolation remains unproven. The changed
credential boundary still needs the repository's independent security review
before any PR or merge. This is offline evidence only: no workflow, runner,
credential request, Scale Set or host service was used; Default group #1 is
untouched. The user-deferred conditional-cleanup investigation and live canary
remain open. Issue #1 remains OPEN and Project #2 remains In progress.

#### Broker-generated public create payload regression — 2026-12-20

Expanded `TestBrokerOfflineReusableCalleeReceiptReachesHandoff` from an
inspection-phase fixture to the public Free create profile. It now passes
through independent v4 grant selection, read-only provider preflight, public
workflow/environment approval observation, management-token preflight, final
workflow recheck and the broker's actual in-memory child handoff. The captured
child JSON contains the scoped installation token and omits the separate
verification-token field. This verifies the broker serialization path; it does
not establish broker-only installation-token custody or worker isolation.

The focused regression and the complete G02 module suite passed after this
fixture change. The complete run was non-race; the earlier focused token
selection/broker-route tests passed under the race detector. Commands:

```sh
cd experiments/g02-auth
GOTOOLCHAIN=go1.27.4 GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache GOWORK=off GOPROXY=off go test . -run '^TestBrokerOfflineReusableCalleeReceiptReachesHandoff$' -count=1
GOTOOLCHAIN=go1.27.4 GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache GOWORK=off GOPROXY=off go test ./... -count=1
```

No live provider, runner, Scale Set, credential request or host service was
used. The remaining broker-only custody and runtime gates stay recorded while
safe offline work continues; Issue #1 remains OPEN and Project #2 remains In
progress.

### Worker create-request credential separation — 2026-12-20

Extended the tagged paired controller/worker fixture to capture the actual
synthetic Docker create request. `TestPairedBaselineActualJournalsExecuteAndCollect`
now requires the request's `Env` to contain only
`ACTIONS_RUNNER_INPUT_JITCONFIG`, and checks that the body contains neither
`GITHUB_TOKEN` nor the controller's installation and workflow-verification
tokens. The same test exercises the paired Scale Set listener, JIT result,
worker request, and credential-free journals through the local HTTP/Unix-socket
fixtures.

```sh
cd experiments/g01-scaleset
GOTOOLCHAIN=go1.27.4 GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache GOWORK=off GOPROXY=off go test -tags=g01_pair_fixture ./livecanary -run '^TestPairedBaselineActualJournalsExecuteAndCollect$' -count=1
GOTOOLCHAIN=go1.27.4 GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache GOWORK=off GOPROXY=off go test -race -tags=g01_pair_fixture ./livecanary -run '^TestPairedBaselineActualJournalsExecuteAndCollect$' -count=1
```

Results: both passed (normal `35.745s`; race `38.265s`). This is offline
create-request evidence. It does not verify the environment inside a real
runner process or provide isolation from hostile code; the installation token
still reaches the trusted controller.
No real Docker daemon, runner, Scale Set, credential request, or host service
was used. Issue #1 remains OPEN and Project #2 remains In progress.

### Codex P2: clone OIDC journal records — 2026-12-20

GitHub Codex review of PR #214 at `3d07cfbe6058ba72b83552cc49ff136c05ad1274`
reported [one P2 finding](https://github.com/1XP-AI/gh-runnerd/pull/214#discussion_r4989585359):
`cloneEvent` left `GitHubOIDC` aliased, so mutating either an appended input or
an `Events()` snapshot could alter the in-memory replay ledger and admit a
duplicate token ID. The finding was reproduced before the fix: the snapshot
mutation and append-input regression tests both failed because the journal's
replay record changed.

Commit `9321cd9` fixes `cloneEvent` by copying the `GitHubOIDC` value. The
regressions verify that mutating both caller-owned inputs and returned snapshots
cannot change the journal state, and that the consumed token remains rejected.
The focused tests passed normally and with `-race`:

```sh
cd experiments/g01-scaleset
GOTOOLCHAIN=go1.27.4 GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache GOWORK=off GOPROXY=off go test ./livecanary -run '^(TestVerifyAndConsumeGitHubActionsOIDCIdentityRejectsJTIReplayAfterRestart|TestVerifyAndConsumeGitHubActionsOIDCIdentityRejectsPolicyApprovalMismatch|TestFileJournalAppendClonesGitHubOIDCConsumption|TestVerifyAndConsumeGitHubActionsOIDCIdentityAllowsOneConcurrentJTIUse|TestJournalReplayRejectsDuplicateGitHubOIDCTokenIDs)$' -count=1
GOTOOLCHAIN=go1.27.4 GOCACHE=/Volumes/worktree/.cache/gh-runnerd-gocache GOMODCACHE=/Volumes/worktree/.cache/gh-runnerd-gomodcache GOWORK=off GOPROXY=off go test -race ./livecanary -run '^(TestVerifyAndConsumeGitHubActionsOIDCIdentityRejectsJTIReplayAfterRestart|TestVerifyAndConsumeGitHubActionsOIDCIdentityRejectsPolicyApprovalMismatch|TestFileJournalAppendClonesGitHubOIDCConsumption|TestVerifyAndConsumeGitHubActionsOIDCIdentityAllowsOneConcurrentJTIUse|TestJournalReplayRejectsDuplicateGitHubOIDCTokenIDs)$' -count=1
```

The source fix is ready for updated-head review; no live operation was needed.
The user-deferred provider conditional-delete investigation remains recorded
for later and does not block this offline work. Issue #1 remains OPEN and
Project #2 remains In progress.
