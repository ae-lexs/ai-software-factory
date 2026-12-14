---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#200
created: 2026-12-13
findings:
  - {id: F1, severity: important, kind: fail-open, status: fixed}
  - {id: F2, severity: important, kind: fail-open, status: fixed}
  - {id: F3, severity: nice-to-have, kind: claim-without-proof, status: fixed}
  - {id: F4, severity: nice-to-have, kind: docs-code-mismatch, status: fixed}
  - {id: F5, severity: nice-to-have, kind: claim-without-proof, status: open}
  - {id: F6, severity: nice-to-have, kind: fail-open, status: open}
---

# Work item 200: review against the ticket

**Spec source:** issue #200 (`spec.md`). **Diff:** PR #202, `origin/main...e75dd4a`.
**Reviewer:** fresh-context Claude reviewer, 2026-12-13, handed set only (`review-200-2/`). **Attempt:** 2

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present | Problem, recorded cases, definition of done, threat class (mistakes), appetite. The DoD carries the test plan. |
| Decision section | None needed; the rule is the 2026-12-11 capacity rule. Nothing left for human approval. |
| Definition of done | Six items, each naming an artifact. |

**Grade:** usable as is.

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| Script | `scripts/merge-checks.sh` | yes |
| Tests | `scripts/tests/merge-checks.test.sh` | yes |
| Docs | `stages/verify.md`, `skills/factory-run/SKILL.md` | yes (SKILL.md: the verify row describes exit 0) |
| Review record | `docs/work/200/review.md` (review 1) | yes (committed per `stages/review.md`) |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `06b4fae` | PR body: 16 of 68 fail on main `2641750` | yes per the PR body; no git history in the handed set |
| `7eaa763` (attempt 2) | PR body: 4 of 72 fail on attempt 1's script (review 1 probes A, B, C, H) | yes per the PR body (green `e75dd4a`); I confirmed the four tests encode review 1's probes and pass on head |

Local run from a copy (`out/run/`): `merge-checks: 72 passed, 0 failed`. 31 new `check "200...` lines, matching "72 cases, 31 new".

## Review 1 findings on this head

| # | Status | Evidence |
|---|---|---|
| F1 (empty TSV field turns a FTP into capacity) | fixed | `read_checks` maps every null or `""` field to `-` before `@tsv`; `capacity()` also requires `-n "${ids}"`. Tests "200 F1: ..." (run and status) pass. Probe T10 (empty status context and `updated_at`) and T8 (empty check name) stay FAILED-THEN-PASSED, exit 1. |
| F2 (non-object `app` drops a cancelled run) | fixed | `queue_cancel: (.conclusion == "cancelled" and (.app | type) == "object" and .app.slug == "github-actions")` always yields a boolean. Tests "200 F2: ..." (string and list `app`) read FAILED, exit 1. |
| F3 (main's live run not recorded) | fixed | `checks/live-recorded-cases-main.log`: main's script on the four commits reads `test-macos FAILED-THEN-PASSED` and `1 failed` on each. Residual: see F5. |
| F4 (verify.md omitted the shape half of exit 2) | fixed | `stages/verify.md` capacity bullet now says "A job that can't be read, or isn't a cancelled job with a `runner_name` (string or null) and a `steps` list, is exit 2", matching `capacity()` and the header. |

## Claims checked against the diff

| Claim | Where it holds | Result |
|---|---|---|
| Capacity: every earlier failed attempt an Actions cancel, each job no runner and 0 steps, reads passed with line and summary notes | `read_checks` ids column, `capacity()`, `evaluate` `caps` | holds; four recorded-case tests; live log exits 0 on all four with the note |
| Real failure, cancel with runner, cancel after a step, queue cancel next to real failure, other app or none stay FTP | tests `c200-fail`, `-runner`, `-steps`, `-steps-norunner`, `-mixed`, `-notactions`, `-noapp` | holds |
| Cancelled latest attempt FAILED; queued re-run pending | `$l.fail` / `$l.pass` decided before the ids column; tests `c200-latest`, `-latest2`, `-redo-pend`, F2 list case | holds |
| Every empty field written as `-`; empty id list never capacity; `app` counts only as an object | `read_checks` final `map`, `capacity()` guard | holds (probes T8, T10) |
| Fails closed (K1) on a failed or odd job read | `gh api ... || return 2`, `jq -e` shape test; 8 tests | holds; whitespace `runner_name` " " is treated as a runner (probe T9, FTP), the safe side |
| `--accept-flaky` on a capacity check exits 2 | verdict check runs on `capacity`'s output | holds; test passes |
| Only cancelled Actions attempts of would-be FTP checks are read; green commit no extra calls | ids `-` unless `$v == FTP` and `all($f[]; .queue_cancel)` | holds; tests "only the cancelled job is read", "no job is read" |
| Live: branch exits 0 on the four commits; main reads FTP and `1 failed` "(exit 1)" | `checks/live-recorded-cases.log`, `checks/live-recorded-cases-main.log` | holds; main's exit code itself is blank in the log (F5) |
| Gate PASS on `e75dd4a` | `checks/gate-e75dd4a...log` last line | holds |
| CI on head | `checks/merge-checks-e75dd4a.log`: 6 passed, 0 failed | holds |
| Public-artifact check on PR body | `checks/link-check.txt`: clean | holds |

## Probes (out/p2/, head script; out/main/ = head with the script hunk reversed)

| Probe | Head | Main | Note |
|---|---|---|---|
| T1 tab in name, queue cancel then pass | passed (capacity), 0 | FTP, 1 | `@tsv` escapes the tab; no column shift; intended change |
| T2 newline in name, real failure then pass | FTP, 1 | FTP, 1 | unchanged |
| T3 null conclusion (completed) then pass | FTP, 1 | FTP, 1 | null is a failure, never `queue_cancel` |
| T4 same name in two suites: one capacity, one real failure | suite 1 passed, suite 2 FTP, 1 | both FTP, 1 | capacity is per check, not per name |
| T5 cancel and pass on separate pages | passed (capacity), 0 | FTP, 1 | pagination read as one set |
| T6 status and check run with the same name, both failed then passed | run capacity, status FTP, 1 | both FTP, 1 | a status never capacity |
| T7 check run `id` a string `"10,12"` | passed (capacity), 0, reads jobs 10 and 12 | FTP | F6 |
| T8 empty check name, failure then pass | `-  FAILED-THEN-PASSED`, 1 | garbled line (`completed/success  b`), 1 | exit unchanged; see below |
| T9 job `runner_name` " " | FTP, 1 | FTP | safe side |
| T10 status with empty context and `updated_at`, error then success | `-  FAILED-THEN-PASSED  -`, 1 | `status/success` in the name column, 1 | exit unchanged |

**Does the `-` substitution change a verdict or output a caller depends on?** No exit code changes on any probe or test. The printed `completed_at` column reads `-` where it was empty (cosmetic). `internal/iteration/iteration.go` `CIFailing` splits each line on tab, needs 4 fields and reads `f[1]` as the verdict: on main an empty name shifted the verdict out of `f[1]`, so such a failure was missing from `CIFailing`'s names; on head it appears as `ci:-`. That is a fix, not a regression. The capacity note is appended to the 4th (`latest`) field with no tab, so the 4-field shape holds.

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | Reads `actions/jobs/<id>` of each earlier cancelled Actions attempt; no runner + 0 steps is capacity | `capacity()` | yes |
| 2 | Latest passed + every earlier failure capacity reads passed, line and summary note, exit 0 | four recorded-case tests; live log | yes |
| 3 | Every other case keeps today's verdict; a non-Actions check never capacity | tests above; probes T2-T6, T8-T10 | yes (F6 is a non-GitHub-shaped id only) |
| 4 | A failed job read exits 2 | tests "a job read fails", "a job not found" and six shape tests | yes |
| 5 | Tests, one per case, the four recorded cases among them | 31 new checks, real job ids | yes |
| D | Documents: `stages/verify.md`, the script header | both match the code (F4 fixed); `SKILL.md` verify row matches | yes |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | shell only |
| L2 PR claim without a link | no; live and gate claims carry `(no link: reason)`; F5 is a sub-claim inferred, not recorded | `pr-body.md` Verification |
| L3 Reading outside the handed set | no | handed set only |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1-F4 | (review 1) | | Fixed on this head; see "Review 1 findings on this head". | tests "200 F1/F2", `stages/verify.md`, `checks/live-recorded-cases-main.log` | fixed |
| F5 | nice-to-have | claim-without-proof | PR body: main's script on the four commits reads `1 failed` "(exit 1)". The log records `exit=` blank on all four ("PIPESTATUS was lost in the loop"); exit 1 is inferred from the summary line by the script's contract. Plausible and consistent with the code, but not recorded. Not safety; in class (a verify record). | `checks/live-recorded-cases-main.log` last line | open |
| F6 | nice-to-have | fail-open | The ids column is the check run `id` passed through `tostring` and split on commas and spaces (`for id in ${ids//,/ }`, unquoted, also glob-expanded). A non-integer id such as `"10,12"` becomes two job reads, and passes as capacity if both jobs are queue cancels (probe T7). Each read job must still be a cancelled no-runner 0-step job with that id, so no real test result is hidden. GitHub documents check run `id` as an integer, so this needs input GitHub does not send. Fix if wanted: emit ids only when `(.id | type) == "number"`, else `-`. Not safety; outside the class in practice. | `out/p2/T7`, `scripts/merge-checks.sh` lines 109, 128 | open |

No critical or important findings open. No safety finding.

## Read scope

Only the handed set. Suite copy in `out/run/`, probes in `out/p2/`, main's script (head with the diff's script hunk reversed) in `out/main/`. Read `head/internal/iteration/iteration.go` (in the handed set) for the verdict-column caller.

## Raise the bar (not blocking)

- The note says "cancelled in the runner queue", but a queued job cancelled by hand or by a workflow `concurrency` group also has no runner and 0 steps and reads the same. The spec defines capacity by shape, so the verdict is right (no test ran); the note's wording asserts a cause the script can't tell.
- Under `--wait`, each poll re-reads a capacity check's jobs; a transient 502 there ends the wait with exit 2 (fail closed, documented).
- A test for a check name with an embedded tab, so `@tsv` escaping stays relied on deliberately.

## Gate

- [ ] `review.md` committed on the PR head
- [x] No open critical or important findings
- [x] Every document in the definition of done updated and matching the code
- [ ] Head still green after this commit: pending

## Changelog

| Date | Change |
|---|---|
| 2026-12-13 | Review attempt 2 of PR #202 against #200: review 1's F1-F4 fixed; F5, F6 nice-to-have; PASS. |
