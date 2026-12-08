# Inactive G01 workload assets

This directory supplies an auditable workload for the private live experiment.
It does not install or dispatch a workflow, create a runner group, launch a
worker, or authorize any live operation. G01 remains open until actual approved
server/runtime evidence is collected.

Before installing the caller, check the rendered file against the approved
private repository and require all five of these bindings:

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
   Read-only `gh api` metadata identifies the intended App's public bot account
   as `1xp-inc-g01-dispatch[bot]`, actor ID `363125080`, matching the current
   callee predicate at `3b6cbbdf774d095ba5bb1e95842b2c2722869cdc`. This proves
   the static App-to-account mapping only; no run has yet shown that the
   installation's token produced the expected REST actor.
4. Verify the **caller** path on protected `main` and its independently reviewed
   commit. Use that caller commit for `workflow_sha` in the controller approval.
   The branch and path checks in the YAML cannot establish its commit identity.
5. The current target is a private repository in `1XP-Inc` on GitHub Team.
   Required reviewers are unavailable for private repositories on Free, Pro,
   and Team plans. The current environment inventory contains only `copilot`,
   with no protection rules; referencing `g01-canary-approval` would create an
   unprotected environment, not an approval gate. Do not install this caller on
   the current target. A usable caller needs a separately reviewed approval
   path that prevents any Scale Set, runner, or broker credential operation
   until a trusted controller verifies and approves the exact workflow run,
   actor, caller commit, callee, and phase under provisioned trust roots. The
   current offline run-bound approval code does not establish that production
   trust path. If it is unavailable, keep the caller out
   ([GitHub environment documentation](https://docs.github.com/en/actions/how-tos/deploy/configure-and-manage-deployments/manage-environments)).

After a separately authorized dispatch, verify the observed run ID, expected
actor ID, caller commit and path, referenced callee and first attempt before
controller admission. Reject a canceled or superseded run and any rerun
(`run_attempt != 1`). A replacement pending run has its own ID and cannot use
the previous run's approval.

At private-target merge commit
`3b6cbbdf774d095ba5bb1e95842b2c2722869cdc`, the only workflow is the reusable
`.github/workflows/canary-runner.yml`; use this full commit SHA for step 1. The
callee checks the target repository, dispatch event, protected `main`, caller
path/ref, a fixed actor ID, and run number/attempt 1. The offline controller and
broker now compare the observed REST `actor.id` with `workflow_actor_id` from
the exact hash-bound controller approval before provenance admission. This
matches the actor value but does not prove that it represents the intended App
installation. The path/ref still does not identify an immutable caller commit,
and the run-number/attempt checks are one-shot filters rather than
authorization. The controller must still validate the observed caller commit
and run before broker admission.

The 2026-12-02 read-only inventory is recorded in
[`docs/evidence/g01-live-canary.md`](../../docs/evidence/g01-live-canary.md).
The target has no installed caller: `canary-runner.yml` is its only workflow
and is a reusable `workflow_call` callee. Runner group #3 selects only this
private repository, blocks public repositories, and restricts workflows. Its
group response explicitly reports `selected_workflows: []`, confirming the
allowlist is empty; `selected_workflows_url` is `null` and the queried
workflow-list endpoint returns 404. The group has zero runners. The target's
only Actions environment, `copilot`, has no protection rules. The reusable
callee remains
inactive until those external gates and the separate execution authorization
are satisfied.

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
