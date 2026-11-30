# Inactive G01 workload assets

This directory supplies an auditable workload for the private live experiment.
It does not install or dispatch a workflow, create a runner group, launch a
worker, or authorize any live operation. G01 remains open until actual approved
server/runtime evidence is collected.

Before use, replace `__G01_OWNER_NONCE__` with the fixed non-secret nonce from
the approved controller manifest. Replace the example `uses` reference
`OWNER/REPO/.github/workflows/REVIEWED_CALLEE.yml@FULL_SHA` with the exact
same-repository reusable-workflow path pinned to the reviewed full SHA. This
caller has no dispatch inputs; its workflow path and owner nonce cannot be
overridden through inputs. The caller job itself requires `workflow_dispatch`
from the protected `main` ref and exact rendered caller path. The callee and
broker still enforce their own workflow identity and approval bindings. Place
the rendered caller in the approved **private** repository. Independently
review both workflows at their immutable commits before use, then bind the
caller and callee workflow identities plus the actual run ID in the controller
manifest. The group must allow only that private repository and exact reusable
workflow.

The currently merged private-target callee compares `github.workflow_sha` with
a mutable repository Actions variable; this is not an immutable caller binding.
A private-target PR proposes removing that check but does not add a caller. A
future caller must pin the merged callee by full SHA, and the organization
runner-group allowlist and independent G01 v2 `GroupPolicy` must match that
exact path and SHA. The group remains restricted with an empty workflow list.
No protected execution approval environment is configured, so no caller is
active. This template is not authorization to run.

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

The inactive caller template has only manual dispatch, no inputs, an immutable
full-SHA reusable-workflow reference, and no token grants or secrets. Its fixed
concurrency group allows one active and one pending run; a newer pending run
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

## Current image byte qualification — 2026-10-25

The named private target offers runner `2.338.0`. The official ARM64 archive,
image index/platform/config and all ten layer digests have now been verified,
including equality of six selected runner/Node files in the archive and final
layer view. The worker pin selects ARM64 manifest
`sha256:9644537b29b4799cb752a2f23a45a1e603cf74c3c5998241a1533f0e8c3dc649`.
See the [single runner checkpoint](../../docs/evidence/g01-runner-release-checkpoint.md#2026-10-25-target-offer-archive-and-image-bytes)
for exact byte identities, scope and remaining runtime gates. No Docker daemon,
container or runner was executed; the template remains inactive. The following
older metadata is historical and is no longer the active worker pin.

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

Static inspection confirms the inactive caller has only manual dispatch and a
local reusable-workflow reference; it has no inputs, shell steps, external
actions, checkout or token grants. It has not been installed or executed on
GitHub.
