# G01 disposable worker harness

Status: the `liveworker` library is tested with synthetic Unix HTTP servers;
the tagged standalone CLI is plan-only and refuses execution. This is a bounded
continuation of [issue 1](https://github.com/1XP-AI/gh-runnerd/issues/1), not live
approval or a production provider. G01's GitHub protocol, worker and cleanup
evidence gates remain open. The later [runner byte-verification
checkpoint](g01-runner-release-checkpoint.md#2026-10-25-target-offer-archive-and-image-bytes)
qualifies the current image's static contents. No Docker daemon, container,
runner registration or workflow has been used for runtime verification.

## Executable scope

The `g01_worker`-tagged `cmd/g01-worker` currently has no standalone Docker
execution path. `--plan` prints the offline plan. `--execute-approved-worker`
exits with status 1 and `standalone worker execution disabled; signed controller
handoff is required`. The approval, state-directory and phase flags do not enable
execution: this command does not read an approval or journal, consume JIT, or make
Docker requests. The paired experimental path enters through `cmd/g01-live` and
its signed process handoff (`livecanary/controller_experiment.go` and
`livecanary/controller_process_handoff.go`); this standalone CLI is not that
entry point and cannot bypass it.

The phase table summarizes `liveworker` paired operations exercised by synthetic
tests. `WithPairedExecution` accepts a caller-supplied controller-check callback;
the library does not establish signed authority by itself. The G01 `g01-live`
path reaches paired execution only after its signed controller handoff checks.
This is not an invocation guide for the standalone CLI. No current
`cmd/g01-worker` command can perform these phases.

| Library phase | Effect and prerequisite |
| --- | --- |
| `create` | Require a matching handoff receipt and JIT from the caller; verify daemon and preloaded image, persist intent, submit one create request, then persist its returned immutable ID. |
| `start` | Inspect only the journaled ID and verify its complete profile. Require `created`, persist start intent and submit one start request. |
| `inspect` | Recheck daemon/image and inspect the journaled ID. Record only an allowlisted status. Observation never clears an uncertain effect. |
| `cleanup` | Recheck exact ID, ownership and profile. Only `created` or `exited` may be removed with `force=false&v=false`; active, unknown or mismatched resources stay reserved. |

The tested library contract does not pull/build an image, discover containers by
label, stop/kill a worker, restart it, capture its logs, prune resources or change
Docker contexts. It never creates a second worker under the same journal, even
after successful cleanup. The public journal opener additionally holds a
permanent controller-UID admission claim across state directories, nonces and
runtime choices. The operator explicitly prepares the owned nonsymlink `0700`
directory `<OS-account-home>/.gh-runnerd-g01-worker-experiment`. Its location
comes from native effective-UID account lookup, never HOME/XDG, approval or a
flag. Unsupported `!cgo`, `osusergo` or Android builds refuse before preparing
a journal. This work did not prepare the real directory or contact a daemon.

The `0600`, single-link claim pins stable approval ownership plus the exact
state-directory and journal device/inode pairs. It is locked for the journal
lifetime, synced with its root and parent, and rechecked before each paired worker
operation.
Closing or crashing the process, an unknown result and successful cleanup never
release/reassign the claim. Only the same owned journal can reopen, retaining
all existing uncertainty and restricted inspect/cleanup renewal rules. A copied
journal, replaced claim or different state/ownership cannot create a new worker.
The cap applies to this controller UID; other administrator-controlled accounts
are not coordinated by it. This is the finite G01 experiment limit, not production
fleet admission or resource scheduling. The paired approval binding and
one-worker path have offline synthetic coverage; their live qualification and
the actual one-worker baseline remain open gates.

A lost create/start/delete response or a failed result
write retains the intent and forbids subsequent mutations. A returned create
warning also quarantines the worker, retaining its known ID for inspection.
Unknown create with no durable ID requires private operator reconciliation; this
slice cannot discover or adopt that container. A missing container is an error,
not evidence that GitHub's runner/job is absent.

## Fixed worker profile

The only accepted image reference is the reviewed Linux ARM64 manifest:

```text
ghcr.io/actions/actions-runner@sha256:9644537b29b4799cb752a2f23a45a1e603cf74c3c5998241a1533f0e8c3dc649
```

The corresponding verified registry config digest is
`sha256:5149aa9f00e2f5f0bbb0d5127cf31aea260e45e559d3d2f3d829623439660eae`.
All ten layer digests and the selected runner/Node bytes have been checked
without extraction or execution. The approval also pins the local image config
ID; this image has not yet been loaded or measured on an approved runtime. Preflight requires
both IDs, Linux/ARM64 metadata and the exact repository digest to agree; it never
fetches missing image layers. See the separately reviewed canary assets for the
registry metadata provenance.

The invocation is fixed to entrypoint `/home/runner/bin/Runner.Listener`, command
`["run", "--once"]` and working directory `/home/runner`. Runner v2.338.0 reads
`ACTIONS_RUNNER_INPUT_JITCONFIG` through its supported command-input path. Its
listener supports `--once`, although that option is deprecated; this experiment
uses the pinned behavior to exit after one job. The image has no default runner
invocation, and its `run.sh` wrapper contains a restart loop, so that wrapper is
not used. No shell is involved in passing JIT.

The fixed Docker profile uses UID/GID `1001:1001`, 1 CPU, 1 GiB memory,
`MemorySwap=Memory`, 256 PIDs, all capabilities dropped and
`no-new-privileges:true`. It uses a writable disposable root filesystem, private
IPC/cgroup namespaces and the ordinary bridge network. There are no bind mounts,
image volumes, shared PID/IPC namespaces, extra groups, devices, published ports
or Docker socket. Healthchecks are disabled, restart policy is `no`,
`AutoRemove=false`, and the log driver is `none`. Standard masked/read-only
kernel paths are explicit. Before start or cleanup, the complete returned
configuration must match, including exactly one bridge attachment; missing/empty
network maps and unexpected nonzero configuration fields fail closed.
Real daemon normalization of this conservative profile is still unverified.

The image contains sudo and Docker client programs. Dropped capabilities,
no-new-privileges and absence of the daemon socket are part of the required
profile, not proof of hostile-code isolation. The ordinary bridge permits
outbound network access. Only the separately reviewed harmless private workflow
is within scope.

**A pinned image alone does not pin running runner code.** Approval requires
`runner_updates_disabled=true`, an operator/controller attestation that the
owned scale set was created and read back with `DisableUpdate=true` before JIT
issuance. The worker cannot query or prove that GitHub setting. The separate
controller integration and its evidence are required before actual bootstrap;
setting this boolean without that evidence is not a substitute.

## Runtime and secret boundaries

The paired worker runtime connects directly to one approved absolute Unix socket.
It ignores Docker/environment contexts and proxies, rejects symlinks, requires
ownership by the controller's current UID and denies group/other write bits
(`0022`). It accepts read/execute bits such as mode `0755`: Apple's Unix-domain
`connect(2)` contract uses write access to the named socket. A read-only inventory
observed `0755` on the current Desktop endpoint; synthetic tests verify the
permission rule, but the worker harness has not contacted that daemon. No socket
mode or owner is changed.
This is a private-controller ownership requirement, not proof against an
adversarial socket administrator or ACL changes.

The client pins the socket's file identity on its first preflight connection and
checks identity, owner and mode before every dial and again after connect, before
any HTTP request bytes can be sent. Replacement or permission changes close the
connection and refuse the request; replacement during a mutation retains the
durable uncertain intent without retries. A new controller invocation repeats
preflight before using a new socket instance. Keepalive reuse and redirects are
disabled; a TCP daemon is never used. Each phase verifies the approved daemon ID
and Docker API 1.45 compatibility.
Preflight requires Linux ARM64, at least 2 configured CPUs and 2 GiB configured
memory, memory/swap/CPU/PID enforcement capabilities and no daemon warnings.
These metadata checks do not measure idle capacity, disk space or other running
workloads. The approved inventory must establish actual headroom separately.

Every HTTP operation has a 30-second timeout; the Unix connection timeout is
5 seconds. Paired execution is bounded by its 10-minute deadline and approval
expiry. These execution deadlines do not kill an already running worker or bound
its idle lifetime. A runner left waiting or busy stays reserved for explicit
observation and later approved resolution. No cancellation/force cleanup is
inferred.

All success and error response bodies are capped at 2 MiB plus one overflow
detection byte, including decoded compressed responses. This accommodates the
at-most-1-MiB JIT value present in container inspection. Response headers are
capped at 64 KiB; image environment and labels are each capped at 64 KiB with
at most 64 entries. Malformed, oversized or failed mutation responses become
uncertain state without retries or raw output.

Only `ACTIONS_RUNNER_INPUT_JITCONFIG` is added to the verified image environment.
The paired worker runtime never copies its own environment into the container.
App keys, installation tokens and workflow-read authority stay controller-side.
The JIT is transmitted in the local Docker API request body, not command
arguments, shell history or the journal. It remains sensitive in daemon container metadata,
process memory and runner-generated credential files; no secure-erasure claim
is made. Do not publish raw inspect bodies or runner diagnostics.

The journal records fixed phase/outcome names, IDs, approval digest and private
environment/label fingerprints. The environment fingerprint is secret-derived
correlation metadata, so the journal is not a public evidence artifact. Use a
controller-owned `0700` directory and a `0600` single-link regular journal.
The file is exclusively locked; intents/results and the directory entry are
synced before mutation, retrying directory sync on every reopen. The paired
execution wrapper holds an exclusive operation lease and rechecks current
approval and exact journal/directory ownership before preflight. Changed stable
ownership, torn tails, symlinks, hardlinks and permissive modes are rejected.
Local Docker administrators and processes sharing the controller UID remain
trusted; labels and filesystem modes are not an adversarial boundary against them.

The version1 header separates stable ownership from phase/expiry authority.
An explicit renewal must extend expiry and allow only `inspect` and `cleanup`;
it cannot authorize another create/start, reset attempts or clear uncertainty.
Renewal is appended durably before observation; superseded authority is refused.
All other approval fields, including harness, daemon, endpoint, image and nonce,
must remain unchanged. Legacy journals are retained/refused without migration;
no live legacy journals exist. This same restricted renewal contract also applies
to the separate controller journal. It never makes unresolved resources safe to
delete or confers authority merely because an earlier approval expired.

## Plan-only CLI and remaining integration gate

The CLI can be built and inspected without network access only when the local
Go 1.27.4 toolchain and all required modules are already available. Put the
binary outside the checkout. From `experiments/g01-scaleset`, use the verified
Go 1.27.4 executable with strict offline module settings:

```sh
GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off go version
GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off go build -buildvcs=true -trimpath -tags=g01_worker -o "$G01_PRIVATE_BINARY" ./cmd/g01-worker
GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off go version -m "$G01_PRIVATE_BINARY"
"$G01_PRIVATE_BINARY" --plan
```

Confirm the first command reports `go1.27.4`; then verify `vcs.revision` equals
the reviewed 40-character commit and `vcs.modified=false`. With the stated local
toolchain and module cache prerequisites, these commands do not access the
network. They do not validate a live approval or enable worker execution.

The current CLI does not read approval or state files and does not accept JIT for
execution. The signed paired route is code-present, but its public trust roots and
grants, trusted private runtime, provider cleanup behavior and concrete live
authorization remain separate gates. It has not been executed against a live
Scale Set or Docker daemon; this document records no live qualification.

## Verification evidence and remaining gate

Red commit `450c30d` demonstrates mutation before durable ownership intent and
retry after uncertain creation. Synthetic regression tests now exercise the
actual Unix HTTP client, journal-before-effect ordering, lost responses,
oversized/error responses, redirect refusal, profile mutations, changed daemon
identity, missing containers, running-to-delete races and refusal to retry.
Private-file crash/restart/locking tests and tagged CLI secret-input/output tests
are included. A blocked input regression failed its timing assertion before the
bounded reader was implemented. All fixtures are isolated local HTTP servers;
they have no Docker backend and cannot pull images or start containers.

Independent review reproduced a socket replacement after preflight. Red commit
`f03555c` captured one request reaching the replacement for create/start/delete,
including synthetic JIT on create. The corrected client sends zero requests to
the replacement, preserves uncertainty and does not retry. Additional synthetic
checks cover replacement/permission changes between connect and transmission,
`0755` acceptance, `0757`/`0775` refusal and foreign-UID metadata refusal.

Default/tagged tests and independent source review are necessary preparation.
They do not establish actual image startup, resource enforcement, GitHub job
assignment, runner self-removal, cleanup completeness or protocol refresh/loss
semantics. Those live observations require the still-pending, explicitly
authorized public-only G01 canary on `1XP-AI/gh-runnerd-public-canary`; the
development repository is `1XP-AI/gh-runnerd`, and private-repository tests are
excluded under GitHub Free. See `g01-live-canary.md` for current public gates.
Keep G01 open until its separate evidence plan is satisfied.

Primary contracts:

- [Runner v2.338.0 image definition](https://github.com/actions/runner/blob/197ca027b90de199464dee3bb9ff198a1db60967/images/Dockerfile).
- [Runner command-input parsing](https://github.com/actions/runner/blob/197ca027b90de199464dee3bb9ff198a1db60967/src/Runner.Listener/CommandSettings.cs) and [JIT/one-job listener behavior](https://github.com/actions/runner/blob/197ca027b90de199464dee3bb9ff198a1db60967/src/Runner.Listener/Runner.cs).
- [Runner wrapper restart behavior](https://github.com/actions/runner/blob/197ca027b90de199464dee3bb9ff198a1db60967/src/Misc/layoutroot/run.sh).
- [Docker Engine API 1.45](https://docs.docker.com/reference/api/engine/version/v1.45/) and [pinned Moby schema](https://github.com/moby/moby/blob/v26.1.5/api/swagger.yaml).
- [Moby non-force removal](https://github.com/moby/moby/blob/v26.1.5/daemon/delete.go) and [start/removal exclusion](https://github.com/moby/moby/blob/v26.1.5/daemon/start.go).
- [Apple Unix-domain connection access checks](https://developer.apple.com/library/archive/documentation/System/Conceptual/ManPages_iPhoneOS/man2/connect.2.html).

## Admission correction evidence

[Worker admission evidence](g01-worker-admission.md) records the cross-directory
red regression and private synthetic verification. Prepare the fixed account
root only as part of a separately authorized concrete runtime invocation; a
missing root is a refusal, not permission to pick another location or clear a
claim. No automatic reconciliation/reset command is provided.
