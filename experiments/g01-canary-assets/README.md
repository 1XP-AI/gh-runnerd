# Inactive G01 workload assets

## Current Free-plan scope — 2026-12-18

The live-test target is the already-public `1XP-AI/gh-runnerd` repository.
Private-repository canary execution is excluded from this scope because
`1XP-AI` uses GitHub Free. Public protected-branch/ruleset and required-reviewer
environment controls are available on Free, but the current public `main` is
not protected and the existing G01 approval environment is not configured.

Keep these assets inert until the public route passes independent review and
its live configuration is verified under separate authorization. The route
must use only manual `workflow_dispatch`, a protected
`main`, an explicit public-repository check, exact actor and first-attempt
checks, a caller SHA/path bound to the repository variable
`G01_PUBLIC_CALLER_SHA`, a pinned callee, broker-verified environment approval,
and the existing
non-Default runner group #3 (`gh-runnerd-canary`) restricted to the exact public
workflow. Reconfigure #3 to select only `1XP-AI/gh-runnerd`, allow public
repositories, and retain workflow restrictions; remove the private canary from
its selected repositories. This reuses the existing group instead of requiring
creation of another organization group. If GitHub Free blocks the change, stop
without upgrading, creating a group, or changing Default #1. Do not run fork or
pull-request code on the self-hosted worker, expose secrets in public
logs/artifacts, or repurpose Default group #1. No live setting has been changed
under this plan; the current #3 configuration remains private-only pending
separate authorization. This scope update does not authorize any live GitHub,
runner, credential, Scale Set, or host-service operation.

The issue branch stages the public manual caller and reusable worker in
`.github/workflows/canary-public-caller.yml` and
`.github/workflows/canary-public-runner.yml`. Both job guards require this
public repository, protected `main`, the exact caller path, the caller commit
SHA recorded in `G01_PUBLIC_CALLER_SHA`, actor ID `927149`, and the first run
attempt. An unset or mismatched variable makes both jobs skip. After the caller
workflow is merged, set the variable to the commit SHA that contains that
workflow file; update it when the caller file changes. The worker itself waits
on `g01-public-canary-approval`, so review gates the self-hosted job. The
controller separately verifies the configured required reviewer, protected
branch rule, recorded approval, caller SHA and path, run ID, actor, and first
attempt before creating a Scale Set. The worker is pinned to full commit SHA
`ca0f1b32494eeee27296dedd9e098c0d1488f949` and uses only group
`gh-runnerd-canary`; merge must preserve that commit. It has no checkout,
external action, secret reference, or network command; it checks the disposable
ARM64 runner and emits a bounded heartbeat.

These files still fail closed in the current live configuration: public `main`
is unprotected, the approval environment has no required reviewer, the caller
SHA variable is not set, and group #3 is private-only and does not select this
worker SHA. The GitHub App installation also still includes the private canary
repository per the supplied settings screenshot. Do not change Default group
#1. Protect `main`, configure the required-reviewer environment, set the caller
SHA variable after merge, narrow the App installation to the public repo, and
configure only group #3 for the public repo and exact worker SHA before any
separately authorized canary. No public or private canary was dispatched.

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
actor/path/ref checks do not bind an immutable caller commit. The alternative
below keeps caller and callee in the same public repository; it changes the
trust boundary and is not authorized for installation or execution.

### Public same-repository workflow candidate — offline implementation

The templates `canary-public-caller.proposal.yml.template` and
`canary-public-runner.proposal.yml.template` put both workflows in public
`1XP-AI/gh-runnerd`. This avoids the public-caller/private-callee restriction
and keeps the caller and callee in one repository. Versioned broker and
Scale Set policies now admit this profile only when the target and dedicated
group are public-enabled, the caller and callee SHAs match their approvals,
and the exact required-reviewer environment has approved the run. These checks
have offline positive and negative fixtures; they do not verify the live
GitHub configuration.

Before any installation or dispatch, the proposed route requires all of the
following:

1. An active ruleset on the public repository's `main` that requires a reviewed
   pull request. Verify that `github.ref_protected` is true on the exact caller
   run. GitHub Free supports rulesets for public repositories.
2. Reconfigure existing non-Default group #3 (`gh-runnerd-canary`); do not
   create a new organization runner group. Keep `Default` #1 unchanged. Select
   only `1XP-AI/gh-runnerd`, enable public-repository access, keep workflow
   restrictions enabled, and allow only
   `1XP-AI/gh-runnerd/.github/workflows/canary-public-runner.yml@<full SHA>`.
   Remove private `1XP-AI/gh-runnerd-canary` from group #3. Do not register a
   runner until the group and workflow policy have been independently reviewed.
3. A configured `g01-public-canary-approval` environment with required
   reviewers. The YAML reference alone does not create an approval gate.
4. Limit the existing `1xp-gh-runnerd-test` App installation's selected
   repositories to `1XP-AI/gh-runnerd`; private `gh-runnerd-canary` is not part
   of the live-test scope. Keep this App out of workflow dispatch.
5. Replace `G01_APPROVED_ACTOR_ID` with the specifically authorized numeric
   actor ID. The trusted controller must bind the exact caller SHA, run ID,
   actor, callee path/SHA, and first attempt before the canary job can reach the
   Scale Set. Keep all App credentials in the trusted controller; the public
   workflows receive none.
6. Keep pull-request validation on hosted runners. The public canary caller
   has only `workflow_dispatch`, and the reusable job requires the protected
   `main` ref, exact workflow path, approved actor, and first attempt.

GitHub warns that self-hosted runners should almost never be used for public
repositories because untrusted pull-request code can compromise a persistent
runner. The selected-repository group, single reusable-workflow allowlist,
protected `main`, and dispatch-only caller reduce exposure, but they do not
provide hostile-code isolation. If those controls cannot be established and
verified, do not use this route. No group, ruleset, environment, repository,
runner, credential, workflow, or Scale Set setting was changed; no workflow was
dispatched. Default #1 remains untouched; group #3 remains in its recorded
private-only state until separately authorized reconfiguration.

The initial static contract test checked the workflow template only. The newer
offline observer tests cover repository visibility, public runner-group
admission, environment reviewer configuration, self-review rejection, branch
policy, exact approval identity, and caller/callee provenance. They still do
not verify live branch protection, runner-group settings, environment state,
actor identity, production trust roots, runtime isolation, or canary behavior.
Independent review remains required before treating this proposal as ready.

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
