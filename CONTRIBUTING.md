# Contributing

Start with an issue in the implementation Project. Read [the plan](docs/PLAN.md), [agent execution](docs/EXECUTION.md) and [TDD strategy](docs/TEST-STRATEGY.md).

Keep changes scoped to an observable issue goal. The writer follows red -> minimal
green -> refactor, then runs focused unit/negative checks while iterating;
documentation-only changes record why no artificial test is needed. Use
`make fast` only with explicit `FAST_MODULE`, `FAST_PACKAGE` and `FAST_TEST`
selectors; it fails closed for missing or no-match selectors and is not the full
gate. Keep intermediate commits local. Batch source, documentation and
finding-ledger fixes before pushing one stable review candidate. Run `make check`
once on a source-affecting candidate before merge; use diff, link and secret-pattern
checks for prose-only changes. Hosted Actions remain idle unless a manual run is
explicitly requested for hosted evidence.

Independent reviewers use the immutable candidate source and its same-SHA
local `make check` evidence, adding delta/risk probes instead of repeating the
complete suite. A second independent security/recovery pass remains required
when the changed
boundary warrants it. The coordinator audits the contract, ledger and evidence;
the coordinator is not a third full-suite tester. Carry resolved findings forward
with their original URL, source SHA and resolution evidence, and sign off the
final delta against the exact candidate SHA. Group only valuable non-blocking
hardening into follow-up issues; give routine P2/P3/nit findings a one-time
disposition instead of opening speculative work.

The public baseline is documented in [CI.md](docs/CI.md). `make check` is the
complete local validation gate and must pass on the stable source-affecting
candidate SHA before merge. Documentation-only changes use diff, link and
secret-pattern checks without artificial Go tests. Both hosted workflows are
manual-dispatch only: dispatch the PR quick workflow from `main`; it verifies an
open PR and its actual base/head against the supplied SHAs. Public CI runs the
selected ref when hosted integration evidence is needed. The final merge gate requires
exact-head GitHub Codex review, stale/outdated finding inspection and triage,
resolution or rebuttal of every blocking finding, linked follow-up issues for
valuable non-blocking hardening, one-time dispositions for routine findings, and
any applicable security second pass.

Release, macOS, soak and other trusted/live checks run before the applicable
release or live qualification only, with an immutable reviewed commit and
explicit maintainer authorization. No mandatory security gate is deferred.

Do not run unreviewed contributions on privileged self-hosted runners. Do not submit credentials or private workflow logs. Dependencies and assets must have documented licenses compatible with distribution.
