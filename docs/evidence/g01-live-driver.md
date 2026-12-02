# G01 controller phase driver

Status: **implemented and tested offline; no live authorization or live result**.
This is a controller slice of the [live-canary plan](g01-live-canary.md), not
completion of G01. The original fixture remains permanently loopback-only. The
separate command is compiled only with `-tags=g01_live`. Public CI has no
credentials. The adopted profile selects SDK `v0.5.0` and Go `1.27.4`; see the
[changed-boundary evidence and review status](g01-sdk-v05-adoption.md). Legacy
`--execute-approved-canary` and `--execute-approved-paired-terminal` flags are
hard refusals before approval/state reads, credential stdin, journal access, SDK
construction or Docker. `--plan` is informational only. The separate signed
experimental handoff remains disabled by empty compiled policy unless reviewed
build authority is supplied; unresolved provenance, trust-root and conditional
cleanup gates still prohibit live execution.

For an App with organization runner-management permission and no repository
access, the controller and broker approvals must explicitly select matching
`management_scope: "organization-only"`; the handed-off credentials carry that
scope and empty metadata permission. The [scope ledger](g01-organization-management-scope.md)
records exact group-policy checks and compatibility limits. Omitted/empty scope
retains the existing selected-repository/metadata-read contract. Scope changes
cannot renew or reuse an existing experiment's authority.

The offline `GroupPolicy` v2 input requires matching independently approved
organization ID and exact same-repository reusable-workflow literal in broker
and controller approvals. Both preflights require the selected group to restrict
workflows to that one literal. Whenever an approval carries a nonempty
`GroupPolicy`, the independently compiled `PublicPolicy` must be v3 and bind the
provider-reported reusable callee; caller-only v1/v2 grants are refused. The
empty `GroupPolicy` retains only the legacy caller-only v1 selection path; a v2
grant without a nonempty group policy fails closed. The broker group read occurs
after its existing management-token mint. Group policy alone does not establish
provider callee metadata, scheduler enforcement, private runtime behavior or
live authorization. Empty compiled policies grant no authority.

## Executable scope

One command executes one named phase. The driver never launches a worker, opens
Docker, pulls an image, dispatches/cancels/reruns a workflow, enrolls an App, calls
`RemoveRunner`, or invokes another executable. No environment variables supply
credentials. JIT is never printed, saved or forwarded. One stable worker name
and one unknown reservation exhaust the budget.

| Phase | Behavior |
|---|---|
| `create` | Verify private repository/group policy, record the initial runner-ID inventory, prove the nonce name absent, journal intent and create one scale set. Lost results quarantine; discovery never authorizes adoption/retry. |
| `before-ack` | Create one owned session, run the supported listener at capacity 1, verify a controlled job, stop before DELETE, then close only that known owned session. |
| `after-ack` | Stop after successful ACK, before caller acquisition/lifecycle continuation; record the barrier and close the known owned session. |
| `before-acquire` | ACK, then stop before acquisition POST; close the known owned session. |
| `acquire-loss` | Journal exactly one request ID/intent, call `AcquireJobs` once, record only a response success boolean, suppress its application result, retain session/reservation and quarantine. |
| `jit-loss` | Verify the stable worker name absent, journal one JIT intent, call once, record a response success boolean, discard JIT/result identity and quarantine the reservation. No worker starts. |
| `inspect` | Durably classify owned statistics and runner lookup evidence; retain a reference ID only after exact ownership checks. Unsafe observations return quarantine. No observation releases reservations or uncertainty. |
| `cleanup` | Require an exact create receipt, nonce name/label and group, no work/statistics/runner fence or observed job IDs, no JIT/acquisition attempt, no unresolved session/intent, all-zero statistics and an unchanged complete runner-ID inventory. Deletion must use the conditional `ConditionalScaleSetDeleter` contract with a fresh provider version/ETag (or equivalent atomic capability); the pinned SDK's unconditional delete remains quarantined. |

Each SDK/REST operation has a 30-second deadline; each phase is bounded by ten
minutes and approval expiry, whichever comes first. Each phase is one-shot. An
empty poll is **unresolved**, never a passed barrier. The high-level listener
calls Scale before ACK; fault barriers use its public client interface.
Adapter deadlines remain effective for cancellation-independent SDK ACK.
This caller explicitly acquires after ACK; v0.5.0 does not auto-acquire or call
the old lifecycle interface. The `acquire-loss` probe permits exactly one
request after that ACK. Observed
job IDs remain reserved across later inspection and stale-zero counts; this
harness has no terminal-job reconciliation. Unexpected work kinds or an empty
message with any nonzero statistics quarantine rather than authorize safe close.
Counts alone never prove ownership or absence of an individual job.

Every statistics-bearing create, owned read, session response, poll and nonnil
discovery result uses the same durable work fence. Nonnegative available/assigned
demand blocks later cleanup while allowing the controlled probe. Acquired/running
work, any runner count, negative counts or missing required statistics quarantine
new effects. Required statistics include a present poll/discovery object and an
optional embedded session set when that set is present; a nil poll/discovery
object or absent embedded set is not itself observed work. A present runner
lookup also fences capacity, recording its ID only after exact ownership checks.
Later zero/absent responses and successful inspection never release these fences.
A nil poll reaches the no-message path only when earlier session/read evidence
permits the controlled probe; it cannot override unsafe evidence, and prior
demand remains a permanent cleanup fence.
An owned read validates the exact set ID/name/group and ownership label before
completing its durable result. Invalid metadata remains unresolved even if a
later response matches and reports zero; it never replaces the create receipt.

The preceding credential-input wait accepts only the broker's stdin pipe and is
separately capped at thirty seconds and approval expiry; terminal and regular
file descriptors are refused. The helper duplicates the owned pipe, marks it
nonblocking before wrapping it in a fresh Go file, and requires read-deadline
support. This is necessary because closing a plain inherited blocking stdin
does not reliably interrupt its read. No later `Fd()` call changes the prepared
reader back to blocking mode. Input remains limited to 16 KiB; timeout occurs
before any SDK/API construction, and refusal releases the journal lock. Actual
inherited-stdin test subprocesses reproduce both blocked and complete input;
testing only a Go-created pipe missed the original failure. No real controller
or API ran, and this input timeout does not cancel remote work.
A further actual inherited named-FIFO regression (`e412f3f`) reproduced Darwin
missing the final EOF notification when the writer closed after the payload
had already been consumed. Short read-deadline probes now retry nonblocking
reads within the original context deadline; a probe timeout is never accepted
as EOF. The tagged CLI race suite passed three repetitions after this fix.
PR33 separately adds both reviewed tagged G01 CLI packages to the hosted offline
test list. No live approval, credentials or self-hosted runner enters that CI.

Creation requests `RunnerSetting.DisableUpdate=true` using the pinned SDK's
[`RunnerSetting` field](https://github.com/actions/scaleset/blob/af394d86c0d5024225238b0209043c70193bcfe6/types.go).
The returned create object must confirm it; false or omitted settings quarantine
the uncertain create without retry. The driver reads the owned scale set again
before session/JIT phases and refuses those effects if updates are enabled.
Read-only inspection remains available. Empty cleanup is only available through
the conditional deletion contract described in the [live safety follow-up](g01-live-safety-followup.md); inventory-before-delete and
inventory-after-delete checks alone do not authorize deletion, and the pinned
SDK adapter therefore remains quarantined for cleanup.
This closes an update path that an image digest alone cannot constrain; it does
not prove the service honored the setting or prevent concurrent administrator
changes after the read. Actual bootstrap/version evidence is still required.

Offline regression evidence: the tests first failed because creation allowed
updates, an unconfirmed response succeeded, and setting drift admitted work.
The corrected tests pass, including the pinned SDK's JSON request at the
loopback server and all existing phase barriers. No live setting was changed.

The paired canary experiment supports an explicitly retained Scale Set. Set
`retain_scale_set` to `true` in the controller approval before generating
the per-run grants. The broker and controller each select a v3 policy grant
for the exact approval bytes, workflow run, pinned reusable workflow and
runner group. Create and paired-terminal require separate signed handoffs.
Editing the flag after preparing a grant invalidates that grant. After confirming the job finished, it closes its session,
removes the owned worker and rechecks the owned set and runner inventory. Its
journal reports `scale-set-retained` with the set still present. On uncertainty
the result remains unresolved. Standalone cleanup refuses this approval even
after renewal. This path has been exercised against offline fixtures. Live qualification and
Mac installation require separate authorization.

Known session closure is automatic only at a safe planned barrier. These probes
measure close/new-session behavior, **not crash restart of the same session**.
Rehydration and general session replacement remain unimplemented. A surviving
session receipt blocks subsequent mutations after restart. A changed session ID
also quarantines; the driver never deletes the replacement session.

## Authority split and its limits

Before scale-set mutation, read-only GitHub API checks require an installation
token scoped to exactly one matching private, non-fork repository and a
nondefault, noninherited runner group with selected-only visibility, public
repositories disallowed and exactly that repository selected.

Before ACK, a **separate controller-only Actions-read authority** verifies the
explicit workflow run ID and approved head SHA, the selected branch by matching
`head_branch` to the signed `refs/heads/...` workflow ref, `in_progress` status,
first run attempt, exact workflow file, `workflow_dispatch` event, approved
`actor.id`, and same private repository/head-repository IDs. GitHub's REST
`path` includes a workflow-definition ref suffix (`workflow.yml@ref`); the
observer checks its file path separately because that ref can differ from the
branch selected for dispatch. Tags and pull refs are rejected because
`head_branch` cannot distinguish them from same-named branches. This does not
broaden the G02 production App. Supply a separate temporary canary App token or
another separately approved read-only verification authority. Dispatch remains
outside the driver. The workload must be reviewed at that SHA; see the inactive
[workload asset](../../experiments/g01-canary-assets/README.md).

The trusted broker supplies issuance metadata: App/installation IDs, organization,
expiry and permission facts. Mismatches, expired tokens and a shared token for
both authorities are rejected. **These issuance facts are broker attestations.**
GitHub's installation repository API independently proves installation access
and repository scope, but does not introspect the token's App ID, installation
ID or complete permission set. The broker and its issuance record still need
review before execution; do not describe those IDs as independently observed.

The SDK constructor is named `NewClientWithPersonalAccessToken`; pinned source
passes its supplied token unchanged as Bearer authentication to the registration
endpoint. This driver supplies an existing installation token, not a PAT.
GitHub documents installation-token support for
[organization registration tokens](https://docs.github.com/en/rest/actions/self-hosted-runners#create-a-registration-token-for-an-organization)
and [installation repository access](https://docs.github.com/en/rest/apps/installations#list-repositories-accessible-to-the-app-installation).
This source/REST compatibility has not yet been exercised live here. The SDK
internally obtains temporary registration/Actions admin credentials even when
its first public method is a read; approval must include this controller-only
authentication flow. It never enrolls an App.

Transport permits only direct TLS to `api.github.com` or exact approved Actions
hostnames. No proxy, redirect, raw SDK error or retry logger is allowed. Unknown
hosts fail closed. Every REST/SDK response body, including error bodies, has a
fixed **1 MiB decoded-body budget**. Known oversize lengths are refused immediately;
chunked/unknown lengths and gzip decoding consume at most that budget plus one
detection byte, then fail instead of accepting a truncated prefix. This budget
is ample for this one-worker/two-job controller experiment, not a general fleet
API limit. An oversized result after an effect retains ambiguity and cannot retry.

HTTP retries are explicitly zero. The live transport also rejects **all PATCH
requests before network transmission**: no phase intentionally PATCHes, and this
prevents the SDK's automatic 401 session refresh from changing the queue and
retrying an ACK on a replacement session before the adapter can fence it. A 401
now stops/quarantines this live slice; refresh is intentionally unsupported.
The original offline SDK refresh contract evidence remains unchanged. Public
output uses fixed categories, never input/error values.

## Private approval and invocation

Use a new controller-owned directory with mode `0700`. The approval is a regular,
non-symlink, single-link file with mode `0600`. The placeholder below is invalid
and grants no authorization. Fill actual independently reviewed values and only
the approved phases; expiry must be within 24 hours. Stable ownership cannot
change. Explicit recovery renewal may only extend expiry and restrict phases to
`inspect`/`cleanup`; see the journal contract below.

Before a separately approved invocation, the operator must explicitly prepare
`<OS-account-home>/.gh-runnerd-g01-experiment` as a controller-owned, nonsymlink
`0700` directory. The effective UID's OS account home must be owned and not
writable by group/others. This root is fixed; `HOME`, `XDG_STATE_HOME`, approval
fields and `--state-dir` cannot select another one. Missing/unsafe roots refuse
before remote effects. The binary requires `CGO_ENABLED=1` and must not use the
`osusergo` tag; unsupported account-lookup builds refuse before journal creation.
No real root was prepared for the synthetic tests.

The first experiment permanently pins stable approval ownership plus the exact
state-directory and journal inodes in that root. It stays pinned after process
close, successful deletion or uncertain outcomes. A later distinct experiment
cannot proceed until a separately implemented and reviewed reconciliation exists;
never delete the pin or journal to retry. This bounds the controller's scale-set
experiment across state directories for this UID. Independent worker journals
still enforce only one container each; integrated/global worker admission remains
an open gate.

```json
{
  "app_id": 0,
  "installation_id": 0,
  "organization": "APPROVED_ORGANIZATION",
  "repository": "APPROVED_PRIVATE_REPOSITORY",
  "repository_id": 0,
  "runner_group_id": 0,
  "owner_nonce": "NEW_32_LOWERCASE_HEX_NONCE",
  "harness_sha": "REVIEWED_40_HEX_COMMIT",
  "workflow_sha": "REVIEWED_40_HEX_WORKFLOW_COMMIT",
  "workflow_ref": "refs/heads/APPROVED_BRANCH",
  "workflow_path": ".github/workflows/canary.yml",
  "workflow_run_id": 0,
  "workflow_actor_id": 0,
  "controller": "APPROVED_TRUSTED_CONTROLLER_ALIAS",
  "expires_at": "2000-01-01T00:00:00Z",
  "actions_hosts": ["EXACT_APPROVED_ACTIONS_HOST"],
  "phases": ["create", "before-ack", "inspect", "cleanup"]
}
```

Whenever `workflow_run_id` is positive, `workflow_actor_id` must also be
positive and match that run's REST `actor.id`. If the approval does not name a
workflow run, leave both values at zero.

The controller alias is maintainer attestation, not machine identity/isolation
enforcement. The controller account must be trusted. A same-UID attacker can
alter state; permissions/locks do not isolate hostile jobs. Keep approval,
journal and credentials outside repository/shared directories and worker mounts.

For the current Go 1.27.4 profile, build from a clean **standalone clone with a
real `.git` directory**, detached at the reviewed SHA, and write the binary
outside the checkout. The linked-worktree `.git`-file VCS-stamping failure was
observed with Go 1.26.8; it remains historical evidence and does not qualify Go
1.27.4. A local clone of the reviewed repository is sufficient and needs no live
API.

```sh
cd experiments/g01-scaleset
GOEXPERIMENT= CGO_ENABLED=1 GOTOOLCHAIN=go1.27.4 go build -buildvcs=true -trimpath -tags=g01_live -o "$G01_PRIVATE_BINARY" ./cmd/g01-live
"$G01_PRIVATE_BINARY" --plan  # offline plan check; no live authorization
go version -m "$G01_PRIVATE_BINARY"
```

Live execution rejects a mismatched Go version, SDK pin, dirty build or embedded
VCS revision. Building, merging or running `--plan` is not authorization, and
`--plan` performs no credential read or remote operation. The legacy direct
controller and paired flags now return
`canary quarantined; broker provenance is required` immediately after argument
parsing, before opening approval/state files, reading credential stdin, touching
the journal, constructing an SDK client or creating Docker. The standalone
`g01-worker --execute-approved-worker` flag similarly refuses before approval,
JIT stdin, journal or Docker access. `Driver.Run` and public
`RunPairedTerminal` reject direct local calls; package tests reach their private
cores only through `_test.go` helpers with synthetic adapters. The only
controller execution path is the signed handoff entry, whose compiled policy is
empty by default and whose production authority, trust roots and live operation
remain unresolved. There is no supported direct-execution invocation to run.

The latest published `actions/scaleset` release remains v0.5.0 as of
2026-12-01. At pinned source commit
[`af394d8`](https://github.com/actions/scaleset/blob/af394d86c0d5024225238b0209043c70193bcfe6/client.go#L641-L663),
`DeleteRunnerScaleSet` accepts only a Scale Set ID, builds an unconditional
DELETE request, and accepts HTTP 204. The SDK method has no revision or ETag
input; this source audit does not establish whether the service honors an
undocumented conditional header. `SDKAPI` no longer exposes the ID-only delete.
Generic cleanup and the paired deletion path require `ConditionalScaleSetDeleter`.
With the pinned adapter, paired deletion stops before Docker. The signed
retention path can proceed to worker cleanup and verifies the surviving set.
The `g01_pair_fixture && !g01_worker` adapter is loopback-only and exercises an
`If-Match` contract against a synthetic HTTPS provider. Its passing replacement
test proves the fixture rejects a changed ETag; it does not prove GitHub provides
the required server-side version semantics or bind a runner inventory update to
that version. Do not substitute a raw REST delete or observe-then-delete path
without an authoritative provider contract. No live delete or API call was made.

On 2026-12-01 the focused guard tests passed under Go 1.27.4 with module
proxy and checksum lookup disabled and pre-existing external-volume caches
(package 0.195s):

```sh
go test -run '^(TestPinnedSDKDoesNotAdvertiseConditionalCleanupWithoutFence|TestSDKAPIDoesNotExposeUnconditionalScaleSetDelete|TestProductionApprovalRejectsUnboundScaleSetRetention|TestRetentionRequiresExactReusableHandoff)$' -count=1 ./livecanary
```

The tests confirm the local SDK adapter does not expose an unfenced delete and
that retention stays bound to the approved reusable handoff. They do not test
the GitHub service's conditional-header semantics. Build and module caches were
on the external worktree volume. The checks used the pinned local toolchain with
`GOTOOLCHAIN=local`, `GOPROXY=off`, `GOSUMDB=off`, `GOWORK=off`, and `GOAUTH=off`;
the downloaded toolchain and dependencies were already checksum-verified and
cached before this offline rerun.

### Signed-retention offline experiment — 2026-12-02

The authorized offline retention experiment passed with Go 1.27.4, `GOTOOLCHAIN=local`,
`GOPROXY=off`, `GOSUMDB=off`, `GOWORK=off`, and `GOAUTH=off`. Module and build
caches were on the external worktree volume. The focused approval and handoff
checks passed (`0.202s`):

```sh
go test ./livecanary -run '^(TestProductionApprovalRejectsUnboundScaleSetRetention|TestRetentionRequiresExactReusableHandoff)$' -count=1
```

The paired-terminal fixture checks passed (`2.633s`):

```sh
go test -tags g01_pair_fixture ./livecanary -run '^(TestPairedTerminalRetainsOwnedScaleSet|TestPairedTerminalRetentionRechecksOwnedSet|TestPairedTerminalRetentionSurvivesApprovalRenewal)$' -count=1
```

These synthetic fixtures confirm exact reusable-callee binding, worker cleanup
with the Scale Set retained, terminal evidence that does not claim Scale Set
deletion, post-cleanup inventory rechecks, and retention-policy stability across
approval renewal. They do not exercise GitHub APIs or qualify a live runner.

## Offline execution-boundary checkpoint — 2026-11-03

At implementation commit `f854496`, with only the two evidence documents
modified in the worktree, the official G01 checker passed both reviewed
profiles using the pinned local Go 1.27.3 darwin/arm64 toolchain, with
`GOTOOLCHAIN=local`, `GOPROXY=off`, `GOSUMDB=off`, and task-scoped temporary/build
storage on the external worktree volume. The machine-specific absolute paths are
omitted from this committed evidence. These are the sanitized invocations; `GO`
selected the pinned Go 1.27.3 binary, and `TMPDIR`/`GOCACHE` pointed to the
task-scoped external-volume directory for each run. `GOMODCACHE` selected the
pre-populated local module source cache, so the checks required no downloads:

```sh
GO=/path/to/go1.27.3/bin/go \
TMPDIR=/path/on/external-volume/g01-check \
GOCACHE=/path/on/external-volume/g01-check/gocache \
GOMODCACHE=/path/to/prepopulated/module-cache \
GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off \
OFFLINE_EXPERIMENT_MODULE=experiments/g01-scaleset \
OFFLINE_EXPERIMENT_PROFILE=core \
bash scripts/check-offline-experiments.sh
# exit 0: offline experiment checks passed: 1 module(s)

GO=/path/to/go1.27.3/bin/go \
TMPDIR=/path/on/external-volume/g01-check \
GOCACHE=/path/on/external-volume/g01-check/gocache \
GOMODCACHE=/path/to/prepopulated/module-cache \
GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off \
OFFLINE_EXPERIMENT_MODULE=experiments/g01-scaleset \
OFFLINE_EXPERIMENT_PROFILE=jit \
bash scripts/check-offline-experiments.sh
# exit 0: offline experiment checks passed: 1 module(s)
```

The `core` profile includes default package race tests, tagged CLI race/vet,
paired fixture partitions and final vet. The `jit` profile includes the bounded
JIT-boundary storage, expiry, admission and physical partitions. No hosted CI,
GitHub write, Scale Set, runner, credential, Docker or host-service operation
was performed. Issue #1 remains OPEN and Project #2 remains In progress.

Requalification notes: an initial attempt with `GOPROXY=off` and an empty
configured external `GOMODCACHE` stopped during module setup before the affected
tests ran. It was rerun with the pre-populated local module cache and downloads
still disabled. The existing one-second `close-2` expiry fixture missed its
injection point in 2 of 10 race repetitions; only that final intent's fixture
deadline was extended to five seconds, then it passed three focused repetitions.
The paired original-deadline fixture also failed once at its five-second setup
bound in the full partition; its diagnostic now reports each assertion, its
test-only bound is ten seconds, and the final full core profile passed. These
changes address fixture scheduling; they do not relax runtime deadlines or
authorize a live operation.

## Journal and evidence

`journal.jsonl` is private controller state, not a public report. It contains raw
numeric request/resource IDs, counts, session UUIDs, operation ordering and
approval/inventory digests. Exclusive journal and permanent-admission inode locks
serialize processes. The claim, containing directories and every intent/result
are synced; directory sync is retried on each reopen. The Driver.Run authorizer
checks current ownership and takes an exclusive lease before preflight. Torn
tails, symlinks, hardlinks, permissive modes and changed stable ownership fail
closed without repair/truncation. Crash after intent or failed result write
retains uncertainty. Only publish manually reviewed aliases/sanitized timelines.

Work-bearing reads also persist intent before contacting the service and write
their category in the result. A failed observation write must retain uncertainty
across restart. Valid create/session identities and their categories share one
result before the driver returns quarantine. Inspection makes no remote mutation
but records its observations durably, including when previous work is uncertain.

The version1 header separates stable ownership from explicit phase/expiry
authority. With the same ownership, a new approved expiry must be later and the
new phases may contain only `inspect` and `cleanup`. The renewal is durable before
observation, cannot restore older authority or add new-work phases, and never
clears attempts, observed jobs or uncertainty. A changed harness SHA, nonce or
any field except expiry/phases is rejected. Legacy headers are retained/refused
without migration; no live legacy journals exist. This is trusted-code execution
discipline, not isolation from hostile Go callers or same-UID code.

TDD red commit `889d5f3` compiled and failed creation without durable intent,
retry after ambiguous creation across restart, and failed authority bypass.
Green checks cover those cases plus pinned SDK listener barriers, one reservation,
locking/restart/torn tails, ownership, workload policy, secret-bearing failures,
empty cleanup, replaced sessions, TLS restrictions and offline CLI refusal. A
later failing check caught empty polls counted as success and missing distinction
between server receipt and application suppression; both were fixed.

Independent review reproduced a further blocking case: ACK received 401, SDK
PATCH returned a replacement session, and the SDK sent ACK to that replacement
before the adapter's post-call ID check. The transport PATCH fence fixes it;
the actual pinned-SDK regression now observes one original ACK attempt, zero
PATCH requests reaching the server, zero replacement ACKs and retained uncertainty.
Response-budget red tests separately rejected the original unbounded behavior
for successful/error and known/chunked bodies. Green tests additionally prove
the budget-plus-one read bound, gzip coverage, and quarantine/no retry after
oversized SDK creation success/error responses.

Historical validation record (Go 1.26.8; retained as executed, not the current
Go 1.27.4 profile):

```sh
GOTOOLCHAIN=go1.26.8 go test -race -count=1 -timeout=45s ./...
GOTOOLCHAIN=go1.26.8 go test -race -tags=g01_live -count=1 -timeout=45s ./...
GOTOOLCHAIN=go1.26.8 go vet -tags=g01_live ./...
```

Actual commands/results and reviewed head are recorded in the focused PR. No
live phase has run. Worker baseline/JIT bootstrap, idle/busy assignment and
deregistration races, session restart/replacement, runtime ownership/cleanup and
sanitized server evidence remain outstanding. No override permits cleanup after
JIT/acquisition ambiguity. A separate exact owned-resource cleanup procedure
requires review/authorization; never delete the journal to obtain a retry.
G01 and dependent production integration remain unresolved.
