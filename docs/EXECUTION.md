# Goal-driven issue execution

The [GitHub Project](https://github.com/orgs/1XP-AI/projects/2) is the planning/control surface. Each implementation issue has one concrete goal, dependencies, acceptance criteria, TDD evidence and a primary agent setting. Models are labels/Project fields, not GitHub user assignees. No issue starts automatically merely because it appears on the board.

## Model allocation

| Work | Implementer | Review |
|---|---|---|
| Default implementation, review and coordination | `gpt-luna-max` (`gpt-5.6-luna`, `max`) | `gpt-luna-max`; add a second focused pass for security/recovery boundaries |
| Explicit current user override | `grok-high` (Grok 4.6, `xhigh`) | `gpt-luna-max` unless the user explicitly selects another allowed route |

Only these two routes may be selected for new work. The Project `Agent` field must offer `Luna max` and `Grok high`; its `Astra xhigh` option and old Astra labels remain only so historical cards and records retain their actual authorship. Do not assign Astra to a new issue. The default is `gpt-luna-max`; an explicit current user override may select `grok-high`, and must not be overwritten.

Verify each issue's contract and dependencies before dependent implementation begins. Escalate discovered architecture, secret handling, process isolation or concurrency changes to an additional independent `gpt-luna-max` review; do not stretch a small issue into an unreviewed redesign. Parallelize only independent issues with non-overlapping file ownership; no simultaneous edits to shared protocol/state definitions.

## Incremental validation and review

Validation is incremental during editing and complete at the stable merge
candidate. Do not require or automatically run the whole suite for every local
commit. The writer records a meaningful red case for behavior changes, applies a
minimal green fix, and runs the explicit focused unit/negative checks relevant to
the changed surface; documentation-only changes record why no artificial test is
needed. The opt-in `make fast` entry point requires an explicit module, package,
and test selector, fails closed for missing/invalid selectors, and never stands in
for the complete gate.

| Role/tier | Required work and evidence |
|---|---|
| Writer / edit | Red -> minimal green -> refactor; focused checks and `git diff --check` while iterating. Batch source, docs and finding-ledger changes before one review candidate push. |
| Independent reviewer(s) | Review the immutable candidate source and same-SHA local gate record (`make check` for source changes, documentation checks for prose-only changes); run only delta/risk probes. Add the independent Luna max security/recovery pass when the changed boundary warrants it. Do not duplicate the full suite by default. |
| Coordinator | Audit the contract, changed surface, finding ledger and exact-source local/review records; coordinate resolution. The coordinator is not a third full-suite tester. |
| Candidate / premerge | Run `make check` locally once on the stable source-affecting candidate SHA. Documentation-only candidates use diff, link and secret-pattern checks. The hosted PR quick workflow is available by explicit manual dispatch when hosted evidence is useful; it never starts automatically. |
| Main / integration | `Public CI` is manual-dispatch only and runs the complete root, race, offline-module and vulnerability matrix on the selected ref/SHA. Dispatch it only when hosted integration evidence is needed; merges do not start it automatically. |
| Release/live qualification | Run release, macOS, soak and other trusted/live profiles only before the applicable release or live qualification, on a reviewed immutable commit with explicit maintainer authorization. Do not defer a mandatory security gate. |

Use one finding ledger per candidate: carry each previously resolved finding with
its immutable source SHA, original finding URL and resolution evidence, then record
the final delta sign-off against the exact candidate SHA. Triage every new finding,
including stale/outdated findings, before deciding whether it blocks. P0/P1 and
maintainer-designated release, security, data-loss or live-safety findings are
blocking. A genuinely valuable P2/P3 hardening item may be grouped into a linked
follow-up issue; routine P2/P3/nit findings receive a one-time disposition and are
closed without a fix or issue. Neither class stops the candidate by severity alone.
A new internal full review is needed only when the changed diff crosses a new risk
or interface boundary; focused delta review remains required for ordinary fixes.
GitHub Codex review and local validation are separate gates. Immediately before
merge, Codex must have reviewed the exact final HEAD, every finding must be
triaged, no blocking finding may remain unresolved, and the source-affecting
candidate's `make check` must have passed locally on that same SHA. For a
documentation-only candidate, require diff, link and secret-pattern checks.
Hosted Actions are manual opt-in; dispatch the PR quick workflow from `main`, and
require it to match the exact open PR, base and head it was asked to check.
A security second pass remains required where applicable. Do not request
repetitive Codex reviews mid-edit; after a blocking fix, rerun relevant local
checks and request a fresh exact-head review.

### Loop and CI economy

Treat the issue branch as a change stream and the pushed PR head as a candidate,
not every commit as a release candidate. Use this bounded cadence:

| Phase | Run once per change boundary | Do not repeat |
|---|---|---|
| Local edit | `git diff --check`, secret/path scan, and the smallest meaningful red/green or focused boundary test | `make check` or Codex review for every local commit |
| Candidate preparation | Batch source, docs and finding-ledger changes; run `make check` once on a stable source-affecting SHA, or documentation checks for prose-only changes | Push each fix commit separately or rerun the full gate without a changed input |
| Candidate push | Push one stable head; Actions remain idle unless a hosted run is explicitly requested | Dispatch hosted workflows by default or push each fix commit separately |
| Review correction | Batch actionable findings, rerun relevant local checks (and `make check` for a changed source-affecting candidate), then request one fresh exact-head Codex review | Dispatch a hosted workflow automatically for each correction |
| Merge | Freeze the reviewed SHA, verify its local `make check` result and exact-head review, then merge that SHA | Add source changes after final review or require a postmerge Actions run |

Documentation-only changes use link, diff and secret-pattern checks; they do not
create artificial Go red tests or trigger a full application suite locally. The
manual PR quick workflow may be dispatched from `main` only when hosted evidence
is needed; pass the PR number and exact base/head SHAs, and record why it was run.
The full matrix is also manual-only and is not required after every merge. Record
the selected SHA and reason whenever it is dispatched.

For Orca coordination, consume one delivery once, acknowledge it after processing,
and use `check --wait` for the next event. Do not poll the same empty mailbox or
re-read the same terminal output in a tight loop. After three consecutive empty
waits, enumerate worker state once; do not stop, retry or redispatch without
positive settlement evidence. One issue, one active goal, one authoritative worker
attempt and one evidence ledger are the reusable unit.

## Per-issue goal workflow

1. Select a Ready issue from the live GitHub Project whose dependencies are Done; read the plan, relevant ADR and current repository instructions. Do not treat `backlog.json` `status` as live Ready.
2. In the implementation task, create **one active goal** from the issue's Goal statement. Do not invent a token budget. Record issue URL and goal status in that task.
3. Create a dedicated branch/worktree. Keep one issue's behavior in one PR; split only if the issue's acceptance contract requires it.
4. Follow red -> green -> refactor, with meaningful failure evidence before the fix and relevant automated checks afterward.
5. Ask the assigned independent reviewer to check invariants and failure cases. Independent review uses `gpt-luna-max` unless the user explicitly selects another allowed route; an implementer override does not silently change the reviewer. Record reviewer/model and outcomes in the PR. This internal review is separate from the GitHub Codex review.
6. Move Project status to In review. Wait for GitHub Codex to finish reviewing the exact current PR head. Use the configured `codex-review` skill to read both inline reviews and issue-comment findings, including stale/outdated findings. Triage every finding; fix or specifically rebut blocking findings, group only genuinely valuable P2/P3 hardening into linked follow-up issues, and close routine P2/P3/nit findings after recording their disposition. After a blocking fix, rerun relevant local checks, request `@codex review`, and wait for the new result. Merge only when `make check` passed locally on the exact source-affecting candidate SHA (or the documentation checks passed for a prose-only candidate), both review paths are complete, no blocking finding remains unresolved, and the issue's existing authorization permits it. Check the current head immediately before merge and constrain the merge to that SHA; record any optional manually dispatched Public CI separately.
7. Close the issue and mark its goal complete only when all acceptance criteria and evidence are satisfied. If the goal includes merge, a merely opened PR is not completion.

Keep dependent issues blocked until evidence gates pass. Production implementation of #68 is dependent work under that rule and waits for full G01 #1 and G02 #2; completing #67 does not complete G02. Native #68 blockers remain #60/#66/#67 and authorize only reviewed contract and offline evidence work until those gates pass. A blocked issue needs a concrete blocker and an independently useful next step if one exists. Follow the host's actual goal-tool blocked threshold; do not mark a goal blocked after a single inconvenience. GitHub Project Goal text is a durable work specification, not an active Codex goal or an automatic scheduler.

If review arrives after a PR was merged, audit the finding against current `main`
and use a fresh issue-linked fix PR. Keep the original review thread open until
the correction or rebuttal has concrete evidence; link the reviewed fix and its
validation before resolving it. A moved anchor, stale original commit or an
untimestamped thumbs-up does not establish that a finding was addressed. Record
review/merge timing when auditing a missed review instead of implying the review
was complete at merge time.

## Reusable dispatch text

> Work on ISSUE_URL using `gpt-luna-max` by default or the issue's explicit `grok-high` override, and one active goal equal to its Goal statement. Independent review uses `gpt-luna-max` unless the user explicitly selects another allowed route. Read AGENTS.md and linked design decisions. Verify dependencies first. Use a separate worktree, write the meaningful failing test before implementation, and preserve the no-secrets/no-busy-kill/owned-cleanup invariants. Batch local changes, run focused checks while editing, and run `make check` once on a stable source-affecting candidate SHA; use diff/link/secret checks for prose-only changes. GitHub Actions are manual-dispatch only; the PR quick workflow verifies exact PR/base/head identities, and Public CI runs on a selected ref only when hosted evidence is needed. Do not change existing live runners or enroll new Apps unless the issue explicitly authorizes it. Open a reviewed PR with exact commands/results, red evidence, limitations and rollback notes. Update the Project accurately; do not mark the goal complete while required work remains. A missing allowed Project Agent option is a routing failure; do not substitute Astra or silently fall back.

## Board fields

Status, Stage, Priority, Agent, Risk, Goal, Dependencies, Test profile and Release. Stage/milestones preserve the original M0–M5 taxonomy. Release is additive sequencing (R1 Internal MVP, R2 Everyday operations, R3 General distribution, Future research) and does not change acceptance text or native dependency gates. Initial gates/bootstrap work is Ready; dependent full-scope work is Backlog. R1 children use their own documented dependencies: #67 is Ready with no production dependency; #68 is natively Blocked by #60/#66/#67, and after those complete authorized work is the independently reviewed minimal contract and offline evidence only until full G01 #1 and G02 #2 pass, with production implementation starting only then; #69 is Blocked by full G01 #1 and #68. Ready on a child is not a bypass of the parent's remaining blockers. Completing #67 does not complete G02 and does not satisfy AGENTS.md G01/G02 gates for #68 production or for G04+ full-scope work. R1 is not independently deliverable until the R3-placed full G02 #2 gate passes; do not move full G02 onto R1. VM/fleet research is explicitly Future. Machine-readable `test_profile` values are in `backlog.json`. JSON `status` and `agent` on original records are the initial/historical planning snapshot, not live dispatch authority; see `field_semantics` in that file. The live GitHub Project is authoritative after work begins. Do not redispatch from historical Ready values. trusted-runtime and trusted-live-github profiles require maintainer-controlled execution and never run on public PR code.

G08 enrollment and G15 service lifecycle remain gated by their contracts and independent review. Default implementation and review use `gpt-luna-max`; an explicit `grok-high` implementation override still requires independent `gpt-luna-max` review. G12 computes pure proposals, while G05/G13 own atomic reservation and live admission under the parent full-scope gates.

Use one issue per bounded outcome and linked dependencies instead of assigning all future work active goals at once.
