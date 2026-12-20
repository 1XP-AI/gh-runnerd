# Public CI and local checks

G03 established the reproducible development baseline. Its 2026-09-07 snapshot recorded Go 1.26.8 and the October remediation selected Go 1.26.9; their dated evidence remains in the [G01 runner release checkpoint](evidence/g01-runner-release-checkpoint.md). The selected shared pin is Go 1.27.4; SDK v0.5.0 requires Go 1.27.3 or newer. See the [G01 adoption ledger](evidence/g01-sdk-v05-adoption.md) for the patch refresh and changed-boundary evidence. This does not close G01/G02 or authorize live execution. The Go directive remains an exact checked minimum without a redundant `toolchain` directive.

Make and standalone `scripts/check-toolchain.sh` select `go1.27.4` explicitly;
they do not change the user's global Go configuration. Go downloads that version
into the configured toolchain cache. Hosted workflows use `actions/setup-go` to
install 1.27.4 from `go.mod` and use the same explicit `GOTOOLCHAIN` value. The
equality check still refuses an unexpected toolchain.
Conventional settings such as `make GOFLAGS=-mod=readonly build` are exported
through Go's environment, rather than placed before its subcommand.

Qualified Go 1.27 builds use `GOEXPERIMENT=` (release defaults). `none` disables
default features and produces a non-default Go build stamp; the G01/broker
exact-version gates reject it. Development toggles do not qualify a live binary,
and this policy does not modify global Go settings.

Both hosted workflows run on `ubuntu-24.04` and are manual-dispatch only.
`pr-fast.yml` requires a PR number plus exact base/head SHAs, checks out the PR
head ref, and fails closed unless that ref resolves to the supplied head SHA.
Dispatch it from the trusted `main` workflow revision; it rejects other dispatch
refs before checkout. Its token has only read access to contents and pull request
metadata, checkout credentials are not persisted, and it uses no secrets or
privileged hardware. Pinned actions check diff hygiene; source changes additionally run toolchain,
build, formatting, vet, test-package compilation, dependency, license and
vulnerability checks. It does not run the full unit, race, fuzz or
offline-experiment suites.

`ci.yml` (`Public CI`) runs only when explicitly dispatched on a selected ref.
Its root matrix has four normal/race core/fixture entries; the offline matrix
has four rows for G01 core, G01 JIT, G02 all, and R1 all. The `vuln` job and
these matrix jobs feed the `Go checks` aggregator. Root matrix and vulnerability
jobs have 15-minute caps; offline jobs have a 20-minute cap, and the aggregator
has a 15-minute cap. Source-check jobs use pinned checkout/setup-go actions and
`cache: false`. The aggregator uses `always()` and fails unless every required
result is exactly `success`; it does not check out source or run a test itself.

Run focused checks while editing and `make check` once on a stable
source-affecting candidate SHA before merge. Documentation-only changes use diff,
link and secret-pattern checks. Actions do not start on PR updates or `main`
pushes. Dispatch the PR quick workflow only when hosted evidence is useful; it
verifies the open PR's actual base/head against the inputs and checks the exact
head. Dispatch Public CI only when hosted integration evidence is needed.
Reviewers use the same-SHA local result plus delta/risk probes rather than
repeating the complete suite. Release, macOS, soak and other trusted profiles run
only before applicable release/live qualification, with explicit maintainer
authorization.

Optional manual hosted runs use `gh`; dispatch the PR quick workflow from `main`
with the exact PR identities:

```sh
PR=123
read -r BASE_SHA HEAD_SHA < <(gh pr view "$PR" --repo 1XP-AI/gh-runnerd --json baseRefOid,headRefOid --jq '[.baseRefOid,.headRefOid] | @tsv')
gh workflow run pr-fast.yml --repo 1XP-AI/gh-runnerd --ref main \
  --field pr_number="$PR" --field base_sha="$BASE_SHA" --field head_sha="$HEAD_SHA"
gh workflow run ci.yml --repo 1XP-AI/gh-runnerd --ref main
```

### Historical issue #73 audit evidence

The following observation and policy snapshot was captured from `origin/main` at
`cf67d4aeb511116fee0de31a4ac38409f28fa29f` and the live PR #72 record on
2026-09-10. It records the workflow behavior and decisions at that date, not a
forecast of savings. The current workflow trigger policy is the manual-only policy
above and is tracked by follow-up issue #192:

| Surface | Historical measured observation | Policy consequence at the time |
| --- | --- | --- |
| Main CI | At the audit snapshot, `ci.yml` ran automatically for source-affecting `main` pushes (or manual dispatch): root checks, root race checks, three parallel offline-module legs and vulnerability checks feed the `Go checks` aggregator. Each test-bearing job remains capped at 15 minutes, with pinned actions and `cache: false`. | Keep the full postmerge coverage, but parallelize independent work so a merge does not serialize unit/race or all offline modules. |
| PR quick CI | At the audit snapshot, `pr-fast.yml` always checked diff hygiene; source changes add static, build, compile-only, dependency, license and vulnerability checks. Docs-only changes do not install Go or run source tests. | Use this bounded check as the premerge gate; do not run the postmerge full matrix on every PR push. |
| Makefile | Existing `check` prerequisites remain `toolchain`, formatting, build, vet, unit/race, fuzz, dependency, license, offline-experiment and vulnerability checks. New `fast` is an opt-in target and is not a `check` prerequisite. | Keep `make check` complete and unchanged as the local public gate; focused iteration cannot silently weaken it. |
| [PR #72 review history](https://github.com/1XP-AI/gh-runnerd/pull/72) | Audit snapshot through immutable PR #72 head `116beda04dc2bf69280cdefc4de4ef2fef397ef3`, captured 2026-09-10. Review records and public checkpoints do not measure actor-side full-suite run counts; the checkpoint comments identify focused/offline or focused race regressions. | Batch findings, source and docs before one candidate push; reviewers perform delta/risk probes against shared CI evidence, and the coordinator audits rather than acting as a third tester. |
| [PR #72 hosted critical path](https://github.com/1XP-AI/gh-runnerd/actions/runs/34419651240) | Historical full-matrix run: workflow start `00:04:06Z`, aggregator completion `00:15:18Z`, for an 11m12s critical path. Root ran 11m06s, offline 8m49s, vulnerability 33s, aggregator 2s. | Retain the coverage after merge, but no longer spend this full-matrix cost on each PR push. |
| [PR #80 baseline](https://github.com/1XP-AI/gh-runnerd/actions/runs/34951234756) | Historical PR full matrix: root ran 11m27s, offline 8m11s; root's 339.131s unit/tooling and 322.354s race steps were serialized in one job. | This measured serialization and trigger waste justify the PR quick/main-only cadence and parallel main jobs. |
| Focused local command | Warmed direct baseline: `env GOTOOLCHAIN=go1.26.8 GOWORK=off go test -count=1 -run '^TestFixedTarget$' ./internal/scheduler/capacity` → `real 0.32s`. New entry point: `env FAST_MODULE=. FAST_PACKAGE=./internal/scheduler/capacity FAST_TEST='^TestFixedTarget$' make fast` → `real 0.34s`; both passed. | This one local pair demonstrates bounded behavior only; it does not claim a speedup or predict CI duration. |

```console
$ gh run view 34419651240 --repo 1XP-AI/gh-runnerd --json headSha,startedAt,updatedAt,jobs
# head 116beda04dc2bf69280cdefc4de4ef2fef397ef3; start 00:04:06Z; aggregator 00:15:18Z; metadata update 00:15:19Z;
# jobs: root 00:04:08Z-00:15:14Z, offline 00:04:09Z-00:12:58Z,
# vuln 00:04:10Z-00:04:43Z, checks 00:15:16Z-00:15:18Z
```

The audit commands and exact observed values are kept in this single summary
instead of accumulating per-step logs. Finding ledgers must retain original URLs,
source SHAs and resolution evidence without copying credentials or private job
logs.

Run the same checks locally with:

```console
make check
```

`make check` is the complete local gate for source-affecting candidates and
must pass on the stable SHA before merge; do not run it for every intermediate
commit. Documentation-only changes use diff, link and secret-pattern checks.
Hosted workflows
are manual-dispatch only. A local commit does not justify a hosted run: keep
intermediate commits local and batch source/docs/finding changes before one
candidate push. After a review fix, rerun relevant local checks and run `make
check` on the updated candidate. Dispatch the PR quick workflow with exact
PR/base/head SHAs, or Public CI on an explicitly selected ref, only when hosted
evidence is needed; record the reason and SHA.

Individual commands are available when iterating:

| Command | Check |
| --- | --- |
| `make toolchain` | Confirm the module directives and selected Go toolchain are exactly 1.27.4. |
| `make build` | Link the application executable; included in `make check` and optional hosted workflows. |
| `make fmt` / `make fmt-check` | Format or verify all Go sources with the selected toolchain. |
| `make vet` | Run `go vet ./...`. |
| `make test` | Run uncached `go test ./...`, including synthetic tooling regressions. Application behavior contracts remain future G04 work. |
| `make test-race` | Run uncached `go test -race ./...`, including tooling tests. |
| `make fuzz-smoke` | Run each discovered fuzz target for a fixed one-second smoke window, or print an explicit `SKIPPED` result when no target exists. |
| `make deps` | Require a clean `go mod tidy -diff`, verified module sums and a read-only dependency load. |
| `make licenses` | Compare the exact runtime module/version/replacement graph with its inventory and require a top-level license file. |
| `make experiments` | Require both established G01/G02 modules, run their static-partitioned default race/vet suites, then exercise the two explicitly reviewed G01 CLI packages with `g01_live,g01_worker,g01_pair_fixture` tags and the reviewed `g01_pair_fixture` livecanary collection/listener and terminal partitions with tagged vet. Set `OFFLINE_EXPERIMENT_MODULE` to run one allowlisted module for the parallel Public CI matrix; omit it to run all modules. |
| `make vuln` | Run the exact `golang.org/x/vuln/cmd/govulncheck@v1.7.0` tool. |
| `make fast FAST_MODULE=... FAST_PACKAGE=... FAST_TEST=...` | Run one explicit test selector in one selected module/package. All three selectors are required and invalid/no-match selectors fail closed; this is focused evidence only, never the complete gate. |

For example:

```console
FAST_MODULE=. FAST_PACKAGE=./internal/scheduler/capacity FAST_TEST='^TestFixedTarget$' make fast
```

The script resolves the selected module and every package matched by the Go
pattern, preserving wildcard forms such as `./.../capacity`, and rejects
selectors whose physical paths leave the current repository or selected module,
as well as absolute or lexical `..` paths, missing `go.mod`, missing selectors,
package patterns that match no package, and selectors that match no compiled
test. The focused invocation explicitly bounds Go's test execution flags:
inherited `-bench` and `-fuzz` selectors are cleared so they cannot expand work
beyond `FAST_TEST`; `-list`, `-skip`, and build-only `-c` are cleared so they
cannot suppress it; explicit `-run`/`-count` values retain the requested
selector and `-cpu=1` bounds each selected test to one execution. Inherited
`-exec` is cleared so a wrapper cannot bypass the test binary. The command forces
Go's `-test.v=test2json` framed output while disabling the outer `-json` mode, and
requires paired framed per-test `=== RUN` and terminal `--- PASS` lines whose test
name is a complete match under Go's slash-separated component and top-level
alternation semantics; possible-parent events do not count. Framed `skip` or
`fail` outcomes, including a later contradictory terminal after the first
terminal in one `RUN` lifecycle, package summaries, and ordinary unframed
`TestMain` output do not count. Each new framed `RUN` starts a new lifecycle for
that name, so a same-named test in a later package may qualify after an earlier
package skipped it. Dry-run or unsupported build modes fail closed when no
passing framed test result is observed. The frame is a Go test protocol boundary
against ordinary output, not authentication against a deliberately spoofing test
process; this remains a trusted local helper, not a hostile-code sandbox. Useful build
flags such as `-race` and `-mod=readonly` remain inherited; this is not a blanket
`GOFLAGS` removal. If selectors are passed as Make command-line variables instead
of environment assignments, escape literal `$` as `$$` so Make preserves the
regexp anchor.

`FAST_TEST` is passed as one argument and may contain whitespace in a Go
subtest name; `FAST_MODULE` and `FAST_PACKAGE` remain whitespace-free path
selectors.

No hardware, live GitHub, Docker or daemon suite is part of this public check. Those profiles remain explicit future or maintainer-controlled runs; they are not silently converted into passing tests here. G04 introduces the first application behavior contracts and should add meaningful unit and fuzz targets before claiming those forms of coverage.

The default untagged G01 and G02 race suites keep their existing 45-second
per-process deadline. G01 uses three sequential static partitions, all with
`-race -count=1 -timeout=45s` and `./...` package discovery: the exact
`TestBaselineStatisticsPresenceAndEligibility` name; the `^TestControllerHandoff`
family; then an unfiltered `./...` skipping exactly the union of those two
selectors. These partitions are disjoint and exhaustive, including same-named
tests across packages; the unfiltered complement still executes Example Output
and fuzz seeds. G02 uses four sequential static partitions: the exact
`TestPairedBrokerPrepareReviewedG01LiveBinary` fixture
clone/build of the distinct `g01_live,g01_pair_fixture` and
`g01_live,g01_pair_fixture,g01_pair_real_cadence` tagged variants; the exact
`TestPairedBrokerRealCadenceChildExceedsThirtySeconds` name; the remaining
`^TestPaired` family with those exact prep and cadence names skipped; and an
unfiltered complement that skips `^TestPaired`. The default gate exports an
owned `G01_PAIR_BRIDGE_PREP_DIR` and refuses missing or invalid prepared
receipts instead of rebuilding inside the cadence process. Standalone
clone/build remains only when that variable is unset. Cleanup of that owned
mktemp path is registered immediately after `mktemp` and before `chmod`. An
EXIT trap removes only that path and does not exit from the handler, so
success and command-failure status are preserved. Explicit INT, TERM, and
HUP traps remove the same owned path, disarm EXIT, and exit 130, 143, or
129. Keeping package discovery in every command means
a same-named test in another package is run in the matching named partition
rather than silently dropped by a global skip, while the unfiltered G02
complement still executes every ordinary non-paired test, Example Output and
fuzz seed. No widened named-test timeout is part of the public contract. The
production seven-times-five-second wait stays inside the cadence partition;
clone/build is a separate bounded process.

The tooling regression matrix generates positive and independent failing
witnesses for the G01 and G02 partition boundaries. G01 covers the baseline
test, controller-handoff family, remainder, unrelated package, same-name
baseline and handoff tests in another package, Example Output and a fuzz seed.
G02 covers the named fixture-prep test, named cadence test, remaining
`TestPaired` family, remainder, unrelated package, same-name prep and cadence
tests, a same-name remaining `TestPaired` test in another package, Example
Output and a fuzz seed. Each witness must execute exactly once, and each
failing witness must propagate a nonzero offline-gate result. Owned G02
prep cleanup is covered by success, `exit 91`, ordinary prep failure, and
generated-fixture SIGTERM/SIGINT/SIGHUP cases that assert status 0, 91, 143,
130, or 129 and remove only that mktemp directory.

The tagged CLI tests use synthetic input/subprocess fixtures and static plan or
refusal paths. The `g01_pair_fixture` livecanary checks use private synthetic
fixtures: one paired-collection run selects `^TestPaired` while excluding
`^TestPairedTerminal`; the non-paired collection/listener remainder is split
across eight fixed, disjoint positive `-run` ranges: `Test` names whose next
character is A, B, C, D-F, G-J, K-P, or Q-Z, plus names whose next character
is outside ASCII A-Z (including the exact name `Test`). These runs skip the
paired, replacement, JIT-boundary, acquire-loss, drain, and ACK command suites,
which have their own partitions. A separate `^(Example|Fuzz)` run preserves
tagged examples and fuzz seeds. One heavy
terminal run selects the exact five names
`^TestPairedTerminal(FinalResultCapacity|PendingChildCapacity|EligibilityUsesFreshExactFacts|CapturedAcknowledgementCancellation|MissingAcknowledgementsAndPostchecks)$`;
one complementary remainder selects `^TestPairedTerminal` while skipping those
five names and the persistence set; two further runs split the persistence set
into journal identity and the other storage names. The `storage_regex` value
for that set is
`^TestPairedTerminal(Actual(Controller|Worker)SyncFailures|PostIntent(JournalIdentity|AuthorityBoundaries)|ClosedReplayActualFile|WorkerReceiptSurvivesControllerWriteFailure|FixtureStorageFailure)$`.
`FixtureStorageFailure` is the unique generated sentinel from
`scripts/tooling_test.go`; it is intentionally distinct from the real
`TestPairedTerminalClosedReplayActualFile` test. This exact expression is the
script's `storage_regex` value and is also the `STORAGE` alias in issue #54.
The paired and non-paired collection/listener partitions are explicit and
disjoint. `TestToolingG01ProfileRouting` checks that current and synthetic test,
example, and fuzz names route exactly once, and that each tagged test command
has a bounded positive selector. The four terminal partitions are likewise
exhaustive and disjoint for current `TestPairedTerminal` names, and a future
top-level terminal name lands in the remainder. One tagged vet follows the
race-tested partitions. None of these tagged checks
executes approved live controller/worker operations or exposes a public terminal
phase/API. The implementation and evidence boundaries are recorded in the
[G01 paired terminal guide](evidence/g01-paired-terminal.md). The script permits
only `cmd/g01-live`, `cmd/g01-worker` and the reviewed `livecanary` package; it
does not discover other opt-in commands or enable the `g02runtime` Keychain probe.

There is no runtime migration or runner cleanup to roll back in G03. If the workflow or toolchain baseline causes a hosted failure, revert the G03 commit or make the focused workflow/module correction under a reviewed follow-up; no runner enrollment, daemon installation or host cleanup is required.

## Local public-gate requalification — 2026-12-04

At candidate `963ac2347f83b1e9000a0db1dc60fd9bfcb8d88e`, the local `make check`
sequence ran with Go 1.27.4 and external build/module caches and temporary
storage. Toolchain, formatting, build, vet, root normal/race tests, tooling
fixture tests, fuzz smoke, dependency verification, license inventory, and all
three offline experiment modules passed. No GitHub Actions workflow or live
GitHub, Scale Set, runner, credential or host-service operation was used.

The invocation set `GOPROXY=off` and failed only at `make vuln`: Go
could not load deprecation metadata for the cached `golang.org/x/vuln` module
without module lookup. `make vuln` was rerun with the pinned Go proxy enabled;
it exited 0 and reported `No vulnerabilities found.` This records the exact
network boundary: source tests and other gate targets ran with module downloads
disabled, while the pinned vulnerability tool used its required metadata
access. The locally owned temporary test directories were removed; shared Go
caches remain on the external work volume.

## Local-first workflow contract evidence — 2026-12-04

At source commit `0f276641b5f2190c4599f847a6e0120f40ba624a`, the focused
workflow contract passed with Go 1.27.4. The Go build/module caches and temporary
files were placed on external storage. The command was:

```sh
GOTOOLCHAIN=go1.27.4 GOEXPERIMENT= go test \
  -run '^(TestPublicWorkflowCapacityContract|TestPullRequestQuickWorkflowContract|TestToolingPublicWorkflowTriggersRequireManualDispatchOnly|TestG01WorkflowModuleSelectionPredicate|TestToolingPRWorkflowToolchainIsScopedToQuickJob)$' \
  -count=1 ./scripts
```

Result: `ok github.com/1XP-AI/gh-runnerd/scripts 0.306s` (exit 0).
`actionlint .github/workflows/ci.yml .github/workflows/pr-fast.yml` passed;
`gofmt -d scripts/tooling_test.go` produced no diff; `git diff --check` and
`git diff --check HEAD^ HEAD` both exited 0. The new trusted-ref contract first
failed on the prior workflow because the `main` dispatch guard was absent, then
passed after the guard was added. Both workflow event maps contain only
`workflow_dispatch`. No GitHub Actions run was dispatched.

## Rebased local-first workflow candidate — 2026-12-20

The local candidate was rebased onto current `main` commit
`40a0a8f18013e92ef9bb5f24d17b6014fb28fc8a`. The workflow contract command
was rerun on candidate `fa22ff7492537945f01fc68a062b0be3944a0f9e` after
combining the local manual-trigger contract with the newer G01 workflow-file
contract:

```sh
GOTOOLCHAIN=go1.27.4 GOWORK=off GOPROXY=off GOAUTH=off GOEXPERIMENT= go test ./scripts \
  -run '^(TestPublicWorkflowCapacityContract|TestPullRequestQuickWorkflowContract|TestToolingPublicWorkflowTriggersRequireManualDispatchOnly|TestG01WorkflowModuleSelectionPredicate|TestToolingPRWorkflowToolchainIsScopedToQuickJob|TestG01PublicDispatchWorkflowFilesAreExactAndInertUntilProtected)$' \
  -count=1
# PASS (0.661s)

actionlint .github/workflows/ci.yml .github/workflows/pr-fast.yml
# PASS

gofmt -d scripts/tooling_test.go
# PASS (no diff)

git diff --check origin/main...HEAD
# PASS
```

No hosted workflow was dispatched. This is local candidate evidence; Public CI
and PR quick-check automatic triggers remain unchanged on `main` until an
authorized merge. Issue #192 remains OPEN / In progress.

## Local-first workflow gate update — 2026-12-20

At candidate `585506c065b2bcdbf8318486259f5de2addce783`, rebased on current
`main` `d4211298a35717d099989577e6eb25ed4ed4d3b1`, the focused workflow
contract test passed (`ok github.com/1XP-AI/gh-runnerd/scripts 0.510s`),
`actionlint .github/workflows/ci.yml .github/workflows/pr-fast.yml` passed,
`gofmt -d scripts/tooling_test.go` produced no diff, and
`git diff --check origin/main...HEAD` passed. Go caches and temporary files
were redirected to external work storage.

The full local `make check` was intentionally interrupted after more than 27
minutes to continue bounded issue work. Root normal/race and fixture checks,
fuzz smoke, dependency verification, and license inventory had passed. The
offline experiment matrix had started and several partitions passed, but the
run was interrupted during a G01 paired-fixture race partition (exit 130);
`make vuln` was not reached. This is an incomplete full gate, not a pass or a
code failure. No GitHub Actions workflow was dispatched, and this candidate
remains local with no PR.


## Additional local vulnerability check — 2026-12-20

After the full `make check` was interrupted, the pinned vulnerability target was
run separately on local candidate `448883dc1bc5295eeb380defbff420a6fada4e13b`:

```sh
make vuln
```

`GOCACHE`, `GOMODCACHE`, and `GOTMPDIR` were redirected to an external work
volume. The command exited 0 with `govulncheck v1.7.0`: it found no
vulnerabilities that the code appears to call, and reported six vulnerabilities
in required modules that the code does not appear to call. This standalone
result does not complete the interrupted `make check`. No GitHub Actions
workflow was dispatched.

## Final local-first source candidate evidence — 2026-12-20

The source-affecting candidate is `d88fcc3eb59543b52dfd96f4aeddc27d6e1eaae2`.
The focused workflow contract command passed on that source:

```sh
GOTOOLCHAIN=go1.27.4 GOWORK=off GOPROXY=off GOAUTH=off GOEXPERIMENT= \
GOCACHE=/Volumes/worktree/.cache/go-build \
GOMODCACHE=/Volumes/worktree/.cache/go-mod \
GOTMPDIR=/Volumes/worktree/.tmp/go-build \
go test ./scripts \
  -run '^(TestPublicWorkflowCapacityContract|TestPullRequestQuickWorkflowContract|TestToolingPublicWorkflowTriggersRequireManualDispatchOnly|TestG01WorkflowModuleSelectionPredicate|TestToolingPRWorkflowToolchainIsScopedToQuickJob|TestG01PublicDispatchWorkflowFilesAreExactAndInertUntilProtected)$' \
  -count=1
# ok  github.com/1XP-AI/gh-runnerd/scripts  0.269s
```

The source candidate diff check also passed for that exact commit:

```sh
git diff --check origin/main...d88fcc3eb59543b52dfd96f4aeddc27d6e1eaae2
# PASS
```

`actionlint .github/workflows/ci.yml .github/workflows/pr-fast.yml` passed, and
`gofmt -d scripts/tooling_test.go` produced no diff. The full local `make check`
was interrupted during `TestToolingTaggedPairFixturePartitionsRun` after
225.326s; the command exited 130. Toolchain, format, build, vet, normal root
tests, and the G02 fixture check had passed before the interrupt. The full gate
is incomplete: root race tests, tagged paired-fixture partitions, fuzz smoke,
dependency and license checks, the offline experiment matrix, and `make vuln`
were not completed. No hosted Actions run was dispatched.

For optional-check context, read-only `gh` queries on 2026-12-20 found no
required status checks on `main` (`branches/main/protection/required_status_checks`
returned “Branch not protected”) and no repository branch rules for `main`
(`rules/branches/main` returned `[]`). No branch-protection setting was changed.
