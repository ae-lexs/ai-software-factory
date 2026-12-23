---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#104
created: 2026-12-23
findings:
  - {id: F1, severity: important, kind: fail-open, status: fixed}
  - {id: F2, severity: important, kind: fail-open, status: fixed}
  - {id: F3, severity: nice-to-have, kind: fail-open, status: fixed}
  - {id: F4, severity: nice-to-have, kind: test-gap, status: fixed}
  - {id: F5, severity: nice-to-have, kind: docs-code-mismatch, status: fixed}
  - {id: F6, severity: nice-to-have, kind: claim-without-proof, status: fixed}
  - {id: F7, severity: nice-to-have, kind: other, status: fixed}
  - {id: N1, severity: nice-to-have, kind: fail-open, status: open}
  - {id: N2, severity: nice-to-have, kind: other, status: open}
  - {id: N3, severity: nice-to-have, kind: fail-open, status: open}
  - {id: N4, severity: nice-to-have, kind: test-gap, status: open}
  - {id: N5, severity: nice-to-have, kind: docs-code-mismatch, status: open}
---

# Work item 104: review against the ticket

**Spec source:** issue #104, as `spec.md` in the review folder. **Diff:** PR #230, `main...c083fa8c361a7d050604d3c4c94db4d5785ca68a`.
**Reviewer:** a fresh-context reviewer, 2026-12-23, given the spec, the diff, the PR body, the head's tree, the check logs and review 1. **Attempt:** 2

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present | Problem, done-when list, scope, decision and measurement plan are there. Done-when 5 stands for the test plan |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | yes |
| Definition of done: each item names an artifact; Documents row present | yes (item 6) |

**Grade:** usable as is.

## Diff stat

| Area | Files | Inside the spec's scope? |
|---|---|---|
| The check | `internal/mergeeligible/`, `scripts/merge-eligible.sh`, its shell test, `cmd/factory/main.go` | yes |
| The checks it relies on | `scripts/merge-checks.sh` and its test | yes: review 1's F1 and F2 needed it |
| The run | `internal/run/exec.go`, `cmd.go`, `eligible104_test.go`, `followup201_test.go` | yes |
| Documents, pin, evidence | `stages/review.md`, `docs/ADOPTING.md`, `factory.yaml`, `docs/work/104/` | yes |

## Red-first proof

| Red commit | Failing output | Precedes the implementation? |
|---|---|---|
| `faadd07` | `docs/work/104/red-1.log`: the run merges with the check absent, refusing, unreadable or stale | yes, by the PR body's commits; the handed set has no git history to check the order |
| `b6aa8a8` | `docs/work/104/red-2.log`: 13 Go cases, 8 wrapper cases and 19 `merge-checks.sh` cases fail on the code review 1 read | yes, same note |

No earlier test or guard was weakened. The tests of `merge-checks.sh` only gain cases. `fixture201` gains a stub, and no expectation changed. The run's earlier merge checks all stay.

## Review 1's findings, tested again

| # | Result | How it was tested |
|---|---|---|
| F1 | fixed, all four places | A rule with no type, empty or null; a parent that is null, empty or has no `sha`; an empty statuses answer; fewer check runs than counted: each is exit 2 |
| F2 | fixed | `test` required and only `test (suite integration)` or `test (suite 5)` ran: exit 1. The long name required and green: exit 0. A small leftover is N2 |
| F3 | fixed | `workflows`, `code_scanning`, `code_quality` and `required_deployments` rules are refused. The help says that the app isn't compared |
| F4 | fixed | Each branch it named was broken alone, and a test now fails. The ` (suite ` cut is gone |
| F5 | fixed | The row in `docs/ADOPTING.md` has its Tests cell; `stages/review.md`, Permissions, says the commit holds only review files |
| F6 | fixed | `docs/work/104/live-1.log` holds the runs the PR body names |
| F7 | fixed | A head repo with no name, a required check with no name and check runs of another shape are exit 2; a commit answer for another SHA says so |

## Claims checked against the diff

Probes used the pinned Go container, and the real wrapper, binary and `merge-checks.sh` with a stub `gh`. No call went to GitHub.

| Ticket claim | Where it holds | Result |
|---|---|---|
| Open, not a draft, into `main`, own repo, SHA is the head | `pullRequest` | holds |
| Every check `main` requires is green on SHA, and every other one | `required`, `requiredChecks`, `merge-checks.sh --require` | holds; rare edges in N1 and N3 |
| SHA has every commit of `main` | `current` | holds |
| SHA writes the item's `review.md` and changes only review files | `review` | holds |
| A missing, empty or unreadable input refuses | all reads | holds for each read; rare edges in N1 |
| `main` with no required check refuses | `required` | holds |
| The run asks right before the merge; any other exit, or no script, is no merge | `Merge` in `internal/run/exec.go` | holds; it is the last step before `gh pr merge`, the only merge call in the code |
| No binary, a stale pin, or a missing argument | the wrapper, `main.go` | exit 127, 3 and 2: never 0 |
| It reads and never writes | `New`, `merge-checks.sh` | holds |

**Other callers of `merge-checks.sh`.** The old and new scripts gave the same exit and summary, without `--require`, on: a green commit (one read and `--wait`), a `--late` name that isn't there, no check runs yet (both ways), 250 runs in three pages, mixed statuses, and a failure followed by a pass. Only a malformed or partial answer changed, to exit 2, as documented. The live log also shows a commit whose cancelled job was run again reading as whole. No healthy commit was found that it now refuses in normal use.

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | Exit 0 only when all conditions hold | the probes above | yes |
| 2 | Missing, empty or unreadable input refuses; the output names each condition | the probes above | yes |
| 3 | `factory run --agent-merge` needs it | `Merge`, `TestMergeNeedsMergeEligible` | yes |
| 4 | Conditions stay in `stages/review.md`; no second policy, allowlist or size limit | the diff | yes |
| 5 | Tests, red first | the red logs and the tests; small gaps in N4 | yes |
| D | Documents: `stages/review.md`, `docs/ADOPTING.md`, help of `factory run` | all three updated and matching the code | yes |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types |
| L2 A PR claim without a link | no | the live and red claims link their logs |
| L3 Reading outside the handed set | no | |
| L4 Go that breaks a rule of the Go skill | no | |

Known failure classes: K1 has small leftovers (N1, N3). K2 to K5: no hit.

## Findings

No critical or important findings are open. None of N1 to N5 is a safety finding, and none makes anything worse than `main` is today.

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| N1 | nice-to-have | fail-open | **`merge-checks.sh` can still take some partial lists as whole.** (a) It counts entries, not distinct ids, so a page that repeats a run hides a missing one. This needs more than 100 runs and a list that moves while it is read. (b) A check run with no `id` sorts as an older attempt, so a running one is hidden by a green one of the same name and suite. The statuses answer has no count, so a cut list there can't be told. | (a) two pages, `total_count` 2, the same run twice: exit 0. (b) a green run beside an `in_progress` one with no `id`: exit 0. A required check that is absent is still caught. `main` reads both the same way | open |
| N2 | nice-to-have | other | **Three kinds of check name can't be required.** `merge-checks.sh` compares names after escaping them for its table, so a required name that holds a backslash or a tab never matches, and the check always refuses. A name that starts with `-` is exit 2; the help of `merge-checks.sh` says so, the help of `merge-eligible` doesn't. | `test (C:\x)` required and green: exit 1, `ci-pending:test (C:\x)`. `-x` required and green: exit 2. The reverse is a yes: a run named with a real tab satisfies a required name spelled with `\t`; nobody names checks so. Other odd names (accents, an emoji, quotes, a leading space) work | open |
| N3 | nice-to-have | fail-open | **Two answers about `main` pass with nothing said.** A ruleset rule of a type the code doesn't know is skipped, so a new kind of required check on GitHub would go unnoticed. And only `contexts` is read from branch protection, not the `checks` list beside it. | A rule of type `future_checks`: exit 0. `contexts` with one name and `checks` with a second one that never ran: exit 0. GitHub isn't known to send the second, and it enforces both itself | open |
| N4 | nice-to-have | test-gap | **Five changes to the code leave its Go tests green.** The code is right in each: `contexts` null; the `code_quality` type; the `required_deployments` type; `behind_by` on its own; an exit 2 of `merge-checks.sh` being unreadable, not a refusal. | Each was changed alone, and the `internal/mergeeligible` tests passed. The wrapper's shell test was not run against these changes | open |
| N5 | nice-to-have | docs-code-mismatch | **Exit 2 where the help reads as exit 1.** The help makes "is ITEM's and has a findings list" part of the review condition, and exit 1 is "a condition doesn't hold". A `review.md` that is readable but for another item, or has no findings list, is exit 2, `UNREADABLE`. | Both probes: exit 2. The reason shown is right, and it refuses either way | open |

## Read scope

Only the handed set.

## Raise the bar (not blocking)

- The `merge-checks.sh` row in `docs/ADOPTING.md` §9 could name `--require` and the rule that a list must be whole, as it names `--late`.

## Gate

- [ ] `review.md` committed on the PR head
- [x] No open critical or important findings
- [x] Every document in the definition of done updated and matching the code
- [ ] Head still green after this commit. In the handed results `test-macos` was still queued; the other five checks had passed, and so had the native macOS run and the gate

## Changelog

| Date | Change |
|---|---|
| 2026-12-23 | Review attempt 2 of PR #230 against #104. |

**Verdict: PASS.** No critical or important finding is open.
