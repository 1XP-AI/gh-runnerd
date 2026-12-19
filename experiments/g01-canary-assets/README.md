# G01 canary workload assets

## Current Free-plan scope — read back 2026-12-19

The live-test target is the dedicated public `1XP-AI/gh-runnerd-public-canary`
repository. `1XP-AI/gh-runnerd` remains the development repository. Private-
repository canary execution is excluded because `1XP-AI` uses GitHub Free.
The public target's `main` is protected by active ruleset `29884877` at
`0e00fcbe3a11706a518ab107a1d6246095c742e7`. It contains the reviewed manual
caller and reusable worker. The caller invokes worker commit
`ac8314209e98298285d8a38861fed9d7ec7eb584` by full SHA; both workflows are
active, but the run inventory is empty.

Read-only `gh` checks confirm group #3 (`gh-runnerd-canary`) selects only the
public target, allows public repositories, restricts jobs to
`.github/workflows/canary-public-runner.yml@ac8314209e98298285d8a38861fed9d7ec7eb584`,
and has zero runners. Default group #1 remains `visibility: all`, with public
repositories disabled and workflow restrictions disabled; its runner inventory
contains one runner. No group setting was changed in this readback.

Environment `g01-public-canary-approval` requires reviewers `1xCL`, `sxk0160`,
and `TedChun3`, prevents self-review, and allows only `main`. Repository
variable `G01_PUBLIC_CALLER_SHA` matches the protected `main` SHA above.
The v3 policy schema can pin the exact numeric user-ID set and readback
compares the full configured set, accepting approval from any listed reviewer
other than the workflow actor. The 2026-12-19 read-only account lookup maps
them to `1xCL=4981174`, `sxk0160=7474634`, and `TedChun3=78071394`; the policy
values are primary reviewer `4981174` and sorted additional reviewers
`[7474634, 78071394]`. No operator-approved approval file has been updated to
these IDs. Re-read the environment before a live canary.
Installation `159941845` for `1xp-gh-runnerd-test` reports selected-repository
mode and permissions `metadata: read`, `actions: write`, and
`organization_self_hosted_runners: write`. The user confirmed saving only the
public test repository in that selection. The installation-repository API
still returns 403 without the `user` scope; no additional scope was requested.

The canonical worker source is
`.github/workflows/canary-public-runner.yml`. The test repository's worker at
`ac8314209e98298285d8a38861fed9d7ec7eb584` was read back with `gh`; its Git blob
is `b2dc0819a8632bab6c75de72453f5c2ee5ae40f1` and its bytes match this source.
The development repository keeps the canonical worker source and inert caller
templates; it must not host an active canary caller. The deployed caller checks
the exact repository, protected `main`, caller path and SHA, actor ID `927149`,
and first run attempt. The reusable worker repeats the identity checks, waits on
`g01-public-canary-approval`, and uses group #3. It has no checkout, external
action, secret reference, or network command; it checks a disposable ARM64
runner and emits a bounded heartbeat.

This installed worker is an admission/runtime smoke for an already registered
runner. It does not call the Scale Set SDK or management APIs, create a runner
or JIT configuration, or exercise acquisition, ACK, or drain. The canary has
not run; no runner is registered in group #3. Do not dispatch until production
provenance/trust roots, broker-only execution, conditional cleanup, trusted
runtime/isolation/resource qualification, and separate concrete authorization
for the exact live experiment are resolved. No workflow, runner, JIT
configuration, credential, host service, or group setting was changed during
this readback.

## Local OIDC workflow successor — not installed

The current caller and reusable worker still have `permissions: {}`. That
prevents the earlier job-scoped OIDC admission proposal from running. The
selected pre-run controller path now uses a signed App REST receipt instead, so
these templates are not required for it. An inert OIDC successor pair lives in
`canary-public-caller-oidc.proposal.yml.template` and
`canary-public-runner-oidc.proposal.yml.template`. It grants `id-token: write`
only to the reusable-workflow call and canary job, and requires a new reviewed
worker SHA. The deployed worker snapshot and group #3's existing exact-SHA
allowlist are unchanged. Do not treat this pair as installed or run it until its
caller and worker receive the required review and the group allowlist is updated
to the reviewed worker commit. Live canary execution still requires separate
concrete authorization.

This successor is permission-only, not an executable OIDC admission path. The
caller has no steps; the worker only checks its ARM64 environment and emits a
heartbeat. Neither template requests an OIDC token or invokes the trusted
controller/broker or `g01-live`. Granting `id-token: write` alone therefore
does not establish production workflow provenance, start the controller, or
exercise Scale Set creation, ACK, acquisition, JIT, or drain.

The selected local pre-run controller path no longer depends on that worker
OIDC token. The broker's sealed reusable-callee grant uses its independent App
REST observer to verify the exact run, callee, environment policy, and approval
before signing the handoff receipt. The controller verifies that receipt and
its separate credential binding before reading the management payload. This
allows the controller to create the Scale Set before the target self-hosted job
starts. The workflow templates remain inert and are not installed.

## Controller bootstrap and message transport

An OIDC token requested from this self-hosted job is available only after the
Scale Set has assigned and started its runner. It cannot authorize the Scale
Set creation or JIT needed to start that same job. `id-token: write` is not a
bootstrap signal, and adding an OIDC request step to the worker would not fix
that ordering.

The selected `actions/scaleset` v0.5.0 listener provides the inbound job path:
its `JobAvailable` message carries the workflow run ID, runner request ID, and
repository identity. The listener calls the `Scale` callback before
`DeleteMessage`; the current G01 drain callback checks the exact run/repository
and calls the App API run verifier before returning to the SDK ACK path
(`experiments/g01-scaleset/livecanary/drain_driver.go`). This message is a
candidate input, not authority by itself. The broker must compare it with a
reviewed policy and independently observed run, workflow, group, and environment
approval before ACK, acquisition, or JIT.

`g01-broker` remains a one-shot executable and its approval/policy binds a fixed
run ID. The public reusable-callee path now admits the controller through the
broker-signed App REST receipt instead of inheriting job-scoped OIDC capability.
The broker verifies the exact run and environment before minting management
authority; the controller verifies the receipt and issuer binding before it
reads that authority. The existing Scale Set message loop still checks the
same run/repository and calls App REST verification before ACK, then journals
the accepted request before acquisition. Trust-root provisioning and signing
key custody remain unresolved, as do live worker/runtime qualification and
separate concrete authorization. No workflow was dispatched and no canary
execution is claimed by this design note.

---

## Archived private-target proposal — excluded from current scope

The templates in this section record the earlier private live-test proposal.
They are not current instructions and must not be rendered, installed, or
dispatched. Private-repository canary execution is excluded from the current
Free-plan goal. This archive does not authorize any live operation.

The earlier G01 target was private `1XP-AI/gh-runnerd-canary`; private-repository
execution is now excluded. The public-source route below remains an offline
candidate, not a configured live target.
The existing
`1xp-gh-runnerd-test` App is owned and installed in `1XP-AI`. As of the
2026-12-16 update below, its installation grants `actions: write`,
`metadata: read`, and `organization_self_hosted_runners: write`, with repository
access limited to `1XP-AI/gh-runnerd` and `1XP-AI/gh-runnerd-canary`. This
combines dispatch and organization runner-management authority in one App; do
not mint a token or use it for dispatch until that combined authority and the
caller path receive the required security review. Do not use or modify
resources in another organization for this goal.

Before treating this template as installable or authorizing any caller run,
check the rendered file against the approved private repository and require all
five of these bindings:

1. Replace the entire sample `uses` value with the same repository's reviewed
   reusable-workflow path at its full 40-character commit SHA. Match that
   **callee** path and SHA against both the provider runner-group allowlist and
   the independently approved G01 v2 `GroupPolicy`.
2. Replace `__G01_OWNER_NONCE__` with the approved fixed non-secret nonce.
   Reject a file containing any template placeholder, including `OWNER/REPO`,
   `REVIEWED_CALLEE` or `FULL_SHA`.
3. Set `workflow_actor_id` in the controller approval to the intended numeric
   Actions run actor ID. The G01 and broker observers compare it with the
   workflow-run response's `actor.id`; the controller approval digest carries
   this expectation into signed provenance. This confirms the observed actor
   matches the approval ([workflow-run API](https://docs.github.com/en/rest/actions/workflow-runs#get-a-workflow-run)).
   Bind the approval to the exact actor from the observed workflow run. The
   App's public bot profile is `1xp-gh-runnerd-test[bot]` (ID `326329558`), but
   that metadata alone does not prove the actor ID on an Actions run. Verify
   the run's `actor.id` after a separately authorized dispatch.
4. Verify the **caller** workflow commit and path, then bind the exact commit as
   `workflow_sha` in the controller approval. A branch/ref check alone does not
   establish immutable caller identity.
5. The current `1XP-AI` target is private on the Free plan. Its `main` reports
   `protected: false`, it has no Actions environments, and the allowed callee
   requires `github.ref_protected == true`. GitHub's private branch-protection
   endpoint requires Pro, while organization rulesets require Team. The user
   has directed that `1XP-AI` not be upgraded and the repository remain private.
   Referencing `g01-canary-approval` would not create a protection gate. Keep
   this caller template inactive until a separately reviewed, plan-compatible
   caller-approval path binds the exact workflow run, actor, caller commit,
   callee, and phase under provisioned trust roots. The offline run-bound
   approval code alone does not establish that production trust path. Do not
   remove the current fail-closed guard to make dispatch pass.

After a separately authorized dispatch, verify the observed run ID, expected
actor ID, caller commit and path, referenced callee and first attempt before
controller admission. Reject a canceled or superseded run and any rerun
(`run_attempt != 1`). A replacement pending run has its own ID and cannot use
the previous run's approval.

## Target recheck — 2026-12-09 (historical snapshot)

The current read-only `gh` evidence is recorded in
[`docs/evidence/g01-live-canary.md`](../../docs/evidence/g01-live-canary.md).
The active runner group #3 selects only `1XP-AI/gh-runnerd-canary`, blocks
public repositories, and allows exactly
`.github/workflows/canary-runner.yml@e9bc03f29f5c69dec5526bb79f87e62f8851cb58`.
The `main` caller invokes that full-SHA callee, but `main` is not protected and
the callee's `github.ref_protected` guard therefore fails closed. The target
has no Actions environments, no registered runners, and no run of the selected
`canary-runner.yml` workflow. A successful 2026-09-16 macOS ARM64 baseline run
belongs to an older workflow and does not qualify the current Linux ARM64
Scale Set canary.

The workflow-run actor must be verified from the exact observed run and bound
to its authorization. The 2026-12-16 App bot profile lookup does not establish
the actor of an Actions run. The caller/callee remains inactive until the
branch-protection dependency is resolved through a separately reviewed,
plan-compatible authorization design and all live trust, runtime, cleanup and
experiment-authorization gates pass.

### Current 1XP-AI App installation — 2026-12-16

The user approved the existing `1XP-AI/1xp-gh-runnerd-test` App permission
update and saved its installation repository selection. Read-only `gh` output
reports installation `159941845` with `actions: write`, `metadata: read`, and
`organization_self_hosted_runners: write`. The supplied post-save screenshot
shows selected-only access to exactly `1XP-AI/gh-runnerd` and
`1XP-AI/gh-runnerd-canary`. A public bot-profile lookup reports
`1xp-gh-runnerd-test[bot]` as ID `326329558`; no workflow run has established
that this is the actor ID observed by the controller.

The installation now has Actions write access to both selected repositories as
well as organization runner-management write access. This is broader than a
canary-only dispatch App. Independent Luna Max review on 2026-12-16 rejected
this combined App as the dispatch principal with two P1 findings: its key can
exercise both Actions dispatch and organization runner-management authority,
and the mutable caller ref does not bind an immutable caller commit. Narrowing
one installation token does not remove the key holder's broader authority.
Keep this App out of dispatch. No private key or installation token was
created, and no App-backed workflow run was created or used.

The separate App described below remains unimplemented; it was not created or
installed. The existing App's permission update does not resolve the target's
unprotected `main`, absent environment, production provenance/trust-root,
broker-only execution, conditional cleanup, runtime/isolation/resource, or
separate live-canary authorization gates.

### Required least-privilege dispatch design — not implemented

The safe dispatch design uses a separate App owned by `1XP-AI` and installed
only on `1XP-AI/gh-runnerd-canary`, with `Actions: write` as its only requested
repository permission and no organization-level permissions. GitHub requires
that permission for the workflow-dispatch API. This App has not been created or
installed. Keep its key in the trusted dispatch boundary and never pass it to a
job; mint a short-lived installation token scoped to this repository and the
Actions permission for dispatch.
([dispatch permission](https://docs.github.com/en/rest/actions/workflows),
[installation-token narrowing](https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/generating-an-installation-access-token-for-a-github-app))

This would replace the current protected-ref assumption with a new caller
authorization design. The caller and callee would need to bind the dispatch
App's verified bot actor, exact repository/path/ref and first attempt; the
controller must preapprove the caller SHA, then independently bind the returned
run ID and observed caller commit before any Scale Set or JIT operation. The App
actor must be known from its App metadata and confirmed against the exact
workflow-run `actor.id`; it must not be inferred from the existing
runner-management App. The independent review rejected simply deleting
`github.ref_protected`, because the pinned callee alone does not bind the
mutable caller. The offline proposal templates and focused contract test now
encode repository/path/ref, dispatch-App actor and first-attempt guards. They do
not implement App-backed dispatch, verify an actual App actor, or establish
production trust roots. The templates do not authorize dispatch or canary
execution. Both proposal job guards retain `github.ref_protected == true`; the
current private Free-plan `main` is unprotected, so they fail closed on this
target. Do not remove this guard to make them run.

Independent Luna Max review on 2026-12-16 returned HOLD for this private-target
route. A public caller cannot invoke this private reusable callee, and
actor/path/ref checks do not bind an immutable caller commit. At the time, the
alternative below had not been authorized for installation or execution. The
current public test target is defined in the scope section above.

### Public test target and remaining qualification — read back 2026-12-19

The caller and reusable worker are deployed in the separate public
`1XP-AI/gh-runnerd-public-canary` test repository. The development repository
contains the canonical worker source and inert caller templates. Keeping both
deployed workflows in the test repository satisfies the current G01 policy
contract, which binds caller and callee to one repository. Exact current
settings and readback are recorded in
[`docs/evidence/g01-live-canary.md`](../../docs/evidence/g01-live-canary.md).

Read-only checks verify the ruleset, selected-only public runner group, exact
reusable-worker SHA, required-reviewer environment and caller SHA variable. The
App installation metadata is verified; the user confirmed its selected
repository is only the public test target, while the API endpoint to enumerate
those repositories is unavailable without the `user` scope. Group #3 has no
registered runners and the workflow run inventory is empty. Default group #1
was not changed.

The deployed caller is `workflow_dispatch` only and statically checks the public
repository, protected `main`, caller path/SHA, actor ID and first attempt. Its
worker repeats the identity checks and waits for the required-reviewer
environment. Runtime `github.ref_protected` and the runner environment have not
been observed in a run. Pull-request validation stays on hosted runners.

The worker is an admission/runtime smoke for an already registered runner. It
does not call the Scale Set SDK or management APIs, create a runner or JIT
configuration, or test ACK, acquisition or drain. Before any Scale Set/JIT
canary, the trusted controller must authenticate caller provenance and trust
roots, bind the exact caller SHA, run ID, actor, callee path/SHA and first
attempt before remote effects, and keep App credentials in the controller.
Provider-side conditional cleanup and trusted runtime/isolation/resource
qualification remain open. Public self-hosted execution has security risks;
the selected-repository group, single-workflow allowlist, protected branch and
dispatch-only caller reduce exposure but do not prove hostile-code isolation.
Do not register a runner or dispatch until those gates and separate concrete
authorization for the exact experiment are satisfied. No workflow was
dispatched; Default #1 remains untouched.

The focused offline contract tests cover repository separation, workflow pins,
public runner-group admission, environment reviewer configuration, self-review
rejection, branch policy, approval identity and caller/callee provenance. They
do not verify live provider behavior, runtime identity, isolation or canary
execution.

Sources: [public repository ruleset availability](https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-rulesets),
[runner group repository and workflow restrictions](https://docs.github.com/en/actions/how-tos/manage-runners/self-hosted-runners/manage-access),
[protected-ref context](https://docs.github.com/en/actions/reference/workflows-and-actions/contexts#github-context),
and [self-hosted runner security guidance](https://docs.github.com/en/actions/reference/security/secure-use).

### Independent review result — 2026-12-17

Independent GPT-5.6 Luna Max review returned **HOLD** for local proposal
`e1b49dc`. Preserve it as an inert proposal only. The focused static test does
not establish a supported broker route or authorize any GitHub setting or
workflow run.

- **A — repository and group policy:** `livecanary/sdk.go` requires the
  installed and current repository to be private and rejects a runner group
  with public access enabled. `g02-auth/broker_api.go` also requires a private
  repository. The public proposal therefore fails before Scale Set creation.
  Supporting it needs a versioned policy change and independent security
  review.
- **B — caller source binding:** `FULL_SHA` pins only the reusable callee. The
  template and its test do not bind the approved public caller `head_sha`.
  Existing private-run verification compares observed `head_sha` with the
  controller approval, but the public route has no contract or mismatch tests
  proving how that expected SHA would be chosen and enforced.
- **C — approval state:** the candidate environment is on a hosted job. Broker
  preflight verifies run identity/status and callee reference, but does not
  observe the environment deployment or approval-job result. A YAML
  environment reference is not broker admission evidence.

#### C follow-up — the read-only GitHub evidence exists

GitHub exposes a read-only approval-history endpoint for the exact workflow
run: `GET /repos/{owner}/{repo}/actions/runs/{run_id}/approvals`. Its response
records the approval state, environment(s), and approving user. The broker can
require an `approved` record for the single expected environment on the exact
approved run, then match the approving user ID to the configured reviewer
policy. `GET /repos/{owner}/{repo}/environments/{environment_name}` returns
the environment protection rules, including required reviewer IDs and the
self-review setting. Environment branch restrictions are available in the
environment response and deployment branch-policy endpoints. These reads use
Actions repository permission `read`; they do not require `Deployments: write`.

This makes C implementable as a fail-closed broker contract. It does not close
C yet: the broker has no such observer or positive/negative fixtures, and the
public route still lacks versioned repository/group admission and caller-SHA
selection. A future implementation must pin the expected environment, reviewer
identity, and allowed branch policy in independently compiled policy, then
verify current environment configuration and the exact run's approval before
any management-token mint or Scale Set effect. Missing, duplicate, stale,
pending, rejected, wrong-environment, wrong-reviewer, or malformed evidence
must fail closed. Keep this public proposal inactive until those changes pass
independent security review.

Sources: [workflow-run approval history](https://docs.github.com/en/rest/actions/workflow-runs#get-the-review-history-for-a-workflow-run),
[get an environment](https://docs.github.com/en/rest/deployments/environments#get-an-environment),
[get pending deployments](https://docs.github.com/en/rest/actions/workflow-runs#get-pending-deployments-for-a-workflow-run),
and [deployment branch policies](https://docs.github.com/en/rest/deployments/branch-policies).

The current private target remains separate: private `main` is unprotected and
its pinned callee requires `github.ref_protected`, so its current workflow also
fails closed. Exact offline evidence still needed before another route can be
proposed is a reviewed A policy, route-specific exact caller-SHA positive and
negative tests for B, and implementation plus positive/negative tests for the
broker-verifiable C contract above. No broker, SDK, or workflow policy source
was changed for this HOLD. Default #1 and private group #3 are unchanged; issue
#1 stays OPEN and Project #2 stays In progress.

The focused test first failed on the missing actor and first-attempt guards;
after they were added to both proposal templates, the selected `scripts` tests
passed. `actionlint` also passed after ignoring only the expected unknown
private self-hosted runner label. These results validate the local YAML
contract, not App installation, actor identity, controller dispatch, or runtime
behavior. Commands used:

```sh
GOTOOLCHAIN=go1.27.4 go test ./scripts -run '^(TestG01CanaryWorkflowIsPhaseAgnostic|TestG01CanaryCallerWaitsForProtectedEnvironmentBeforePinnedCallee|TestG01DispatchAppProposalPinsCallerIdentityAndCallee)$' -count=1
actionlint -no-color -ignore 'label "g01-0a91314103f04c8384fb6d82cb2273f7" is unknown' experiments/g01-canary-assets/canary-dispatch-app.proposal.yml.template experiments/g01-canary-assets/canary-runner-dispatch-app.proposal.yml.template
```

On 2026-12-16, the contract test was strengthened to require the protected-ref
guard in both App proposal workflows. Before the template change it failed on
both missing guards; after restoring the guards, the focused test passed with
Go 1.27.4. `actionlint` and `git diff --check` passed. Go build and module
caches were kept outside the project workspace. This is static fail-closed
evidence only; no GitHub setting, App, credential, workflow run, runner, Scale
Set, or host service was changed or used.

The workflow is phase-agnostic: it keeps `workflow_dispatch` but defines no
dispatch inputs at all, and its run name contains no phase. Do not infer a
controller phase from the run name or workflow inputs. The offline contract
has the controller approval identify one exact workflow run ID and an allowed
phase set; a signed broker provenance receipt binds the approval digest, that
run ID and the selected controller phase for an invocation. This fixture evidence does not
establish a production-authenticated provenance source or reviewed trust-root
provisioning/rotation authority. The provider-side conditional-delete gate also
remains unresolved. This change closes neither gate and authorizes no live
execution.

The rendered caller accepts manual dispatch without inputs and invokes the
reviewed callee by commit SHA. Before the reusable call, its separate
`approval` job references the protected `g01-canary-approval` environment and
the `canary` job needs that approval job. The YAML reference itself does not
prove that reviewers or branch restrictions are configured. The caller
requests no repository token permissions and passes no explicit secrets. Its
fixed concurrency group allows one active
and one pending run. A newer pending run
can replace the previous pending run, while the active run is not canceled
([GitHub concurrency behavior](https://docs.github.com/en/actions/concepts/workflows-and-actions/concurrency)).
Its job condition also requires the protected `main` ref and exact caller path.
The callee has one job, no repository checkout, third-party action or service
container, and emits 60 harmless heartbeat lines plus a completion marker. The
ten-minute job timeout is an upper bound on one disposable job, not permission
to terminate existing work. Separately, the controller run plan caps its queue
at two jobs and admits one worker.

The callee bootstrap check requires a non-root Linux ARM64 worker. It checks only
that `ACTIONS_RUNNER_INPUT_JITCONFIG`, `GH_TOKEN`, `GH_HOST`,
`GH_ENTERPRISE_TOKEN` and `GH_APP_PRIVATE_KEY` are absent, then prints a fixed
success marker; it does not inspect runner credential files. These checks do
**not** prove that every possible secret channel is absent, erase the original
JIT environment, or establish hostile-workload isolation. Controller
credentials must never be passed to the worker. Its private filesystem and
container metadata still require protected access and owned cleanup.

An executor and its cleanup/secret-transport path require independent review
before this workload is run. In particular, the official runner image contains
a Docker client and passwordless sudo: do not mount a host Docker socket,
controller home, credentials or other host paths. A later executor must pin an
ARM64 image digest, enforce the approved CPU/memory/process bounds, suppress raw
runner diagnostics, and retain unknown/busy resources. The controller-only
canary driver does not implement that executor.

Sources: [runner image source at v2.338.0](https://github.com/actions/runner/blob/197ca027b90de199464dee3bb9ff198a1db60967/images/Dockerfile)
and [official runner image](https://github.com/actions/runner/pkgs/container/actions-runner).
See the [2026-12-02 upstream release refresh](../../docs/evidence/g01-runner-release-checkpoint.md#2026-12-02-upstream-runner-release-refresh)
before selecting any runner for a future canary.

## Last target-offer snapshot — 2026-10-25

On 2026-10-25, the named private target offered runner `2.338.0`. The official
ARM64 archive,
image index/platform/config and all ten layer digests have now been verified,
including equality of six selected runner/Node files in the archive and final
layer view. The worker pin selects ARM64 manifest
`sha256:9644537b29b4799cb752a2f23a45a1e603cf74c3c5998241a1533f0e8c3dc649`.
See the [single runner checkpoint](../../docs/evidence/g01-runner-release-checkpoint.md#2026-10-25-target-offer-archive-and-image-bytes)
for exact byte identities, scope and remaining runtime gates. This is the last
observed target offer, not a current availability observation. The 2026-12-02
refresh byte-qualified the upstream `v2.338.2` ARM64 archive and GHCR image,
including its layer digests; see the [runner checkpoint](../../docs/evidence/g01-runner-release-checkpoint.md#2026-12-02-upstream-runner-release-refresh).
Those upstream bytes do not establish that the target offers `v2.338.2` or that
it is qualified for the target runtime. The active `liveworker.ImageReference`
therefore remains pinned to the `v2.338.0` manifest until a fresh target offer
and runtime inputs are checked. No Docker daemon, container or runner was
executed; the template remains inactive. The following older metadata is
historical and is no longer the active worker pin.

## Registry metadata observed on 2026-09-07

Read-only GHCR manifest requests for `ghcr.io/actions/actions-runner:2.337.0`
returned index digest
`sha256:e5496277be5d09bc968b3d64911b74e219ac4a3f2edce956a3ecf9271bea1ef4`
and Linux ARM64 manifest digest
`sha256:f5a0d9a3d857315f2aed7075a02a29f46927ad198221c3b1c66585ae9fe36c0d`.
A future reviewed executor can bind that immutable ARM64 reference. No image
layers were downloaded or executed by this metadata check. The tag's source
Dockerfile and registry metadata are not a claim that runtime contents or the
runner binary digest have been measured; verify the pinned runtime before live
admission and record that evidence separately.
