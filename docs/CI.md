# Public CI and local checks

G03 established the reproducible development baseline. Its 2026-09-07 snapshot recorded Go 1.26.8 and the October remediation selected Go 1.26.9; their dated evidence remains in the [G01 runner release checkpoint](evidence/g01-runner-release-checkpoint.md). The selected shared pin is Go 1.27.4; SDK v0.5.0 requires Go 1.27.3 or newer. See the [G01 adoption ledger](evidence/g01-sdk-v05-adoption.md) for the patch refresh and changed-boundary evidence. This does not close G01/G02 or authorize live execution. The Go directive remains an exact checked minimum without a redundant `toolchain` directive.

Make and standalone `scripts/check-toolchain.sh` select `go1.27.4` explicitly;
they do not change the user's global Go configuration. Go may download that
version into its normal per-user toolchain cache. The hosted workflow uses
`actions/setup-go` to install 1.27.4 from `go.mod` and uses the same explicit
`GOTOOLCHAIN` value. The equality check still refuses an unexpected toolchain.
Conventional settings such as `make GOFLAGS=-mod=readonly build` are exported
through Go's environment, rather than placed before its subcommand.

Qualified Go 1.27 builds use `GOEXPERIMENT=` (release defaults). `none` disables
default features and produces a non-default Go build stamp; the G01/broker
exact-version gates reject it. Development toggles do not qualify a live binary,
and this policy does not modify global Go settings.

The repository uses two hosted CI cadences on `ubuntu-24.04`. `pr-fast.yml` runs
for opened, synchronized and reopened pull requests with `contents: read`, no
secrets, no privileged hardware and pinned external actions. It always checks diff
hygiene; source changes additionally run toolchain, build, formatting, vet,
test-package compilation, dependency, license and vulnerability checks. It does
not run the full unit, race, fuzz or offline-experiment suites. A fork can run it
without access to organization credentials or local runners.

`ci.yml` (`Public CI`) runs after source-affecting pushes to `main` or by explicit
`workflow_dispatch`; documentation-only pushes are intentionally filtered out.
Its `root`, `race`, three parallel `offline` matrix legs and `vuln` jobs feed the
`Go checks` aggregator. The root job runs the complete root unit/tooling, fuzz,
dependency and license checks; the race job runs the root race suite; each
offline leg selects exactly one reviewed experiment module. Every test-bearing job
has a 15-minute cap, pinned checkout/setup-go actions and `cache: false`. The
aggregator uses `always()` and fails unless every required result is exactly
`success`; it does not check out source or run a test itself.

The PR quick workflow's job is named `Go checks` so existing branch-protection
contexts remain valid while the implementation stays bounded. It is the
premerge source gate. The full Public CI matrix is
postmerge integration evidence for source-affecting `main` SHAs, not a per-commit
or per-PR-push gate. During local editing, use focused checks and the opt-in `make
fast` selector below. After source, documentation and finding-ledger changes are
batched into one stable candidate, consume the PR quick check once; reviewers and
the coordinator use that exact-source evidence rather than rerunning the full
suite independently. Release, macOS, soak and other trusted profiles run only
before an applicable release/live qualification, with explicit maintainer
authorization.

### Issue #73 audit evidence

This audit was captured from `origin/main` at
`cf67d4aeb511116fee0de31a4ac38409f28fa29f` and the live PR #72 record on
2026-09-10. It records measured observations, not a forecast of savings:

| Surface | Measured observation | Policy consequence |
| --- | --- | --- |
| Main CI | Current `ci.yml` runs automatically for source-affecting `main` pushes (or manual dispatch): root checks, root race checks, three parallel offline-module legs and vulnerability checks feed the `Go checks` aggregator. Each test-bearing job remains capped at 15 minutes, with pinned actions and `cache: false`. | Keep the full postmerge coverage, but parallelize independent work so a merge does not serialize unit/race or all offline modules. |
| PR quick CI | Current `pr-fast.yml` always checks diff hygiene; source changes add static, build, compile-only, dependency, license and vulnerability checks. Docs-only changes do not install Go or run source tests. | Use this bounded check as the premerge gate; do not run the postmerge full matrix on every PR push. |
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

`make check` remains the complete local public gate, but it is not a per-commit
requirement; use it on demand when the environment supports it. The PR quick
workflow is the stable candidate gate. A local commit does not justify a hosted
run: keep intermediate commits local, batch the source/docs/finding changes, and
push once for the stable candidate. After a review fix, batch all actionable fixes
into one new head before the next PR quick/Codex cycle. The full matrix runs after
the merge on the new `main` SHA, or by explicit manual dispatch; repeat it only
when that SHA, the relevant dependency/toolchain, changed risk boundary or prior
result warrants a recheck.

Individual commands are available when iterating:

| Command | Check |
| --- | --- |
| `make toolchain` | Confirm the module directives and selected Go toolchain are exactly 1.27.4. |
| `make build` | Link the application executable; included in `make check` and hosted CI. |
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
