---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#200
created: 2026-12-13
findings:
  - {id: F1, severity: important, kind: fail-open, status: open}
  - {id: F2, severity: important, kind: fail-open, status: open}
  - {id: F3, severity: nice-to-have, kind: claim-without-proof, status: open}
  - {id: F4, severity: nice-to-have, kind: docs-code-mismatch, status: open}
---

# Work item 200: review against the ticket

**Spec source:** issue #200 (`spec.md`). **Diff:** PR #202, `origin/main...c46c300`.
**Reviewer:** fresh-context Claude reviewer, 2026-12-13, handed set only (`review-200-1/`). **Attempt:** 1

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present | Problem ("What happens"), recorded cases, definition of done, threat class and appetite. No separate decision, test plan or measurement section; the DoD covers the test plan (one test per case, the four recorded cases). |
| Decision section | None needed: the rule comes from the 2026-12-11 capacity rule the spec cites. No needs-human-approval left. |
| Definition of done | Six items, each naming an artifact (the script, `merge-checks.test.sh`, `stages/verify.md`, the script header). |

**Grade:** usable as is.

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| Script | `scripts/merge-checks.sh` | yes |
| Tests | `scripts/tests/merge-checks.test.sh` | yes |
| Docs | `stages/verify.md`, `skills/factory-run/SKILL.md` | yes (SKILL.md is extra to the DoD but in scope: the verify row describes the script's exit 0) |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `06b4fae` | PR body: 16 of 68 fail on main `2641750`'s script (52 passed, 16 failed) | yes per the PR body (green `4ca58e0`, then `c46c300`); no git history in the handed set to confirm the order |

Local run of the head's suite from a copy (`out/run/`): `merge-checks: 68 passed, 0 failed`. 27 new `check` lines in the diff, matching "27 new".

## Claims checked against the diff

| Claim | Where it holds | Result |
|---|---|---|
| Capacity: every earlier failed attempt an Actions (`app.slug` `github-actions`) cancel, each job no runner and 0 steps, reads passed with a line note and summary note | `read_checks` (`queue_cancel`, ids column), `capacity()`, `evaluate` (`caps`) | holds for well-formed input; see F1, F2 for malformed input |
| Real failure then pass, cancel with runner, cancel after a step, queue cancel next to real failure, other app / no app stay FAILED-THEN-PASSED | tests `c200-fail`, `-runner`, `-steps`, `-steps-norunner`, `-mixed`, `-notactions`, `-noapp`; probe F (`timed_out`) | holds |
| Cancelled latest attempt is FAILED, queued re-run is pending | `$l.fail` checked before the ids column; tests `c200-latest`, `-latest2`, `-redo-pend` | holds (except F2) |
| Fails closed (K1): read error or odd job shape exits 2 | `capacity()` `gh api ... || return 2`, `jq -e` shape test; 8 tests; probe G under `--wait` with `JOB_FAIL=1` exits 2 | holds for the job read; the check-run read is not closed against odd shapes (F1, F2) |
| `--accept-flaky` on a capacity check exits 2 "nothing to accept" | verdicts taken from `lines` after `capacity`; test "accepting a capacity check" | holds; probe G: a same-named FTP check in another suite is still ACCEPTED while the capacity one reads passed |
| Only cancelled Actions attempts read, only for would-be FTP checks; green commit makes no extra calls | ids column is `-` unless `$v == "FAILED-THEN-PASSED"` and `all($f[]; .queue_cancel)`; tests "only the cancelled job is read", "no job is read" | holds |
| Live: the branch's script exits 0 on the four commits with the note | `checks/live-recorded-cases.log` | holds |
| Live: "On `main`, each reads FAILED-THEN-PASSED and exits 1" | not in the handed set | no evidence (F3) |
| Gate PASS on `c46c300` | `checks/gate-c46c3000...log` last line | holds |
| CI green on head | `checks/merge-checks-c46c300.log`: 6 passed, 0 failed | holds |
| Public-artifact check on PR body | `checks/link-check.txt`: clean | holds |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | Reads `actions/jobs/<id>` of each earlier cancelled Actions attempt; no runner + 0 steps is capacity | `capacity()` | yes |
| 2 | Latest passed + every earlier failure capacity reads passed, line note, summary note, exit 0 | tests for the four cases; live log | yes |
| 3 | Every other case keeps today's verdict; non-Actions check never capacity | tests listed above | no for malformed input: F1 (a real failure, or a commit status, reads passed with capacity and zero jobs read), F2 (a cancelled latest attempt vanishes) |
| 4 | A failed job read exits 2 | tests "a job read fails", "a job not found"; probe G under `--wait` | yes |
| 5 | Tests, one per case, the four recorded cases among them | 27 new checks, real job ids | yes |
| D | Documents: `stages/verify.md`, the script header | both updated, match the code except F4; `SKILL.md` verify row also updated and matches | yes (F4 nice-to-have) |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | shell only |
| L2 PR claim without a link | no (the live and gate claims carry `(no link: reason)`); see F3 for an unbacked sub-claim | `pr-body.md` Verification |
| L3 Reading outside the handed set | no | Only the handed set |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important | fail-open | **An empty TSV field turns any FAILED-THEN-PASSED into capacity with no job read.** `capacity()` reads six tab-separated fields with `IFS=$'\t' read`; tab is IFS whitespace, so an empty field collapses and the fields shift left. When the `done` field is empty (`completed_at: ""` on a check run, `updated_at: ""` on a status: `// "-"` only replaces null), `ids` reads empty, `"${ids}" != "-"` is true, the `for` loop runs zero times, `cap` stays `capacity`, and the verdict becomes `passed`. Instances: (a) a real `failure` then a pass (probe C): main exits 1, branch exits 0 with "capacity: job  cancelled"; (b) a commit status `failure` then `success` (probe H): main exits 1, branch exits 0, so a non-Actions check reads as capacity, against DoD 3. Main's `evaluate` has the same collapse but it only shifted display fields; the new code turns it into a verdict. Fix: refuse an empty `ids` (`[[ -n "${ids}" && "${ids}" != "-" ]]`, or require at least one job read before `cap=capacity`), and default empty strings in jq (`(.completed_at // "" | if . == "" then "-" else . end)`) or use a non-whitespace delimiter. Not safety (a verify verdict; nothing lost, leaked, destroyed or guard bypassed). In class only as odd factory-read input: GitHub does not return empty timestamps, no reproduction on real input. | `out/probe/C`, `out/probe/H`, `out/probe/run.sh` (main = head with the script diff reversed, `out/main/`) | open |
| F2 | important | fail-open | **A check run whose `app` is not an object or null disappears from the read.** `queue_cancel: (.conclusion == "cancelled" and .app.slug? == "github-actions")`: when `app` is a string or array, `.app.slug?` yields empty, `true and empty` yields empty, and the object constructor emits no object, so the whole run is dropped (only for cancelled runs; `false and empty` short-circuits). Instances: (a) the only attempt cancelled (probe A): main reads FAILED, exit 1; branch drops the check and exits 0; (b) a pass then a cancelled latest attempt (probe B): main FAILED, branch passed, against DoD 3 "a latest attempt that is cancelled is FAILED". The PR body's "Fails closed (K1)" covers the job read, not this. Fix: `((.app | type) == "object" and .app.slug == "github-actions")` or `(.app.slug? // null)`. Not safety; in class only as odd input, GitHub documents `app` as an object or null. | `out/probe/A`, `out/probe/B`; `jq -c` probe in this review | open |
| F3 | nice-to-have | claim-without-proof | PR body, Verification, Live: "On `main`, each reads FAILED-THEN-PASSED and exits 1." `checks/live-recorded-cases.log` holds only the branch runs (four `exit=0` blocks). The claim is plausible (spec's recorded cases, red commit) but its record is not in the handed set. | `checks/live-recorded-cases.log` | open |
| F4 | nice-to-have | docs-code-mismatch | `stages/verify.md` says "A job that can't be read is exit 2"; the code and the script header also exit 2 on a job not in the expected shape (id, conclusion, `runner_name`, `steps`). The gate doc omits that half. | `stages/verify.md` capacity bullet; `scripts/merge-checks.sh` header and `capacity()` | open |

No critical findings. Two important findings (F1, F2), both fail-open on malformed check-run or status JSON, neither safety; both are new ways to read a failure as passed that `main` does not have (probes run both scripts on the same fixture).

## Read scope

Only the handed set. Probes and a `main` copy of the script (head with the diff's script hunk reversed) were written under `out/`.

## Raise the bar (not blocking)

- A test that the mixed case (queue cancel plus real failure) reads no job, like "not a GitHub Actions run: no job is read".
- A fixture for an empty-string timestamp and a non-object `app`, so F1 and F2 stay fixed.
- Under `--wait`, each poll re-reads the jobs of a capacity check; harmless since capacity ends the wait, but a transient 502 there ends the wait with exit 2 rather than polling again (documented, fail-closed).

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings (F1, F2 open)
- [x] Every document in the definition of done updated and matching the code (F4 nice-to-have)
- [ ] Head still green after this commit: pending

## Changelog

| Date | Change |
|---|---|
| 2026-12-13 | Review attempt 1 of PR #202 against #200. |
