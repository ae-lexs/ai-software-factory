---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#104
created: 2026-12-23
findings:
  - {id: F1, severity: important, kind: fail-open, status: open}
  - {id: F2, severity: important, kind: fail-open, status: open}
  - {id: F3, severity: nice-to-have, kind: fail-open, status: open}
  - {id: F4, severity: nice-to-have, kind: test-gap, status: open}
  - {id: F5, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: F6, severity: nice-to-have, kind: claim-without-proof, status: open}
  - {id: F7, severity: nice-to-have, kind: other, status: open}
---

# Work item 104: review against the ticket

**Spec source:** issue #104, as `spec.md` in the review folder. **Diff:** PR #230, `main...048aa6bad1467880bef1ccbf69c27068225202d5`.
**Reviewer:** a fresh-context reviewer, 2026-12-23, given the spec, the diff, the PR body, the head's tree and the check logs. **Attempt:** 1

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present | The problem, the done-when list, scope, decision and measurement plan are there. There is no separate test plan; done-when 5 stands for it |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | yes |
| Definition of done: each item names an artifact; Documents row present | yes (item 6) |

**Grade:** usable as is.

## Diff stat

| Area | Files | Inside the spec's scope? |
|---|---|---|
| The check | `internal/mergeeligible/` (code, tests), `scripts/merge-eligible.sh`, `scripts/tests/merge-eligible.test.sh`, `cmd/factory/main.go` | yes |
| The run | `internal/run/exec.go`, `cmd.go`, `eligible104_test.go`, `followup201_test.go` | yes |
| Documents and pin | `stages/review.md`, `docs/ADOPTING.md`, `factory.yaml`, `docs/work/104/red-1.log` | yes |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `faadd07` | `docs/work/104/red-1.log`: four `TestMergeNeedsMergeEligible` cases merge when they must not; the new package's tests don't build | yes by the PR body and the log. The folder has no git history, so the order itself was not re-checked |

No earlier test or guard was weakened. `fixture201` gained a stub of the new script, and no expectation changed. The run's earlier merge checks all stay.

## Claims checked against the diff

Probes used the pinned Go container and the real wrapper, binary and `merge-checks.sh` with a stub `gh`. No call went to GitHub.

| Ticket claim | Where it holds | Result |
|---|---|---|
| Open, not a draft, into `main`, own repo, SHA is the head | `mergeeligible.go` (`pullRequest`) | holds; a deleted fork (`repo: null`) is refused too |
| Every check `main` requires is green on SHA, and every other one | `required`, `requiredChecks` | does not hold in two cases: F1, F2 |
| SHA has every commit of `main` | `current` | holds |
| SHA writes the item's `review.md` and changes only review files | `review` | holds; code or a manifest beside it, a merge commit, a deleted review and another item's review are refused |
| A missing, empty or unreadable input refuses | all reads | does not hold in four places: F1 |
| `main` with no required check refuses | `required` | holds |
| The run asks right before the merge; any other exit, or no script, is no merge | `exec.go` (`Merge`) | holds; it is the last step before `gh pr merge`, the only merge call in the tree |
| It reads and never writes | `New`, `merge-checks.sh` | holds |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | Exit 0 only when all conditions hold | F2 | no |
| 2 | Missing, empty or unreadable input refuses; the output names each condition | F1 | no |
| 3 | `factory run --agent-merge` needs it | `Merge`, `TestMergeNeedsMergeEligible` | yes |
| 4 | Conditions stay in `stages/review.md`; no second policy, allowlist or size limit | the diff | yes |
| 5 | Tests, red first: each refusal, each input missing, empty and malformed | red log; F1, F4 | partly |
| D | Documents: `stages/review.md`, `docs/ADOPTING.md`, help of `factory run` | all three updated; F5 | yes, with small gaps |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types |
| L2 A PR claim without a link | no | the live-run claim uses the `(no link: reason)` form; see F6 |
| L3 Reading outside the handed set | no | |
| L4 Go that breaks a rule of the Go skill | no | errors are wrapped as the repo's own code does |

Known failure classes: K1 is hit (F1). K2 to K5: no hit found.

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important | fail-open | **Some malformed or partial answers read as yes (exit 0).** Done-when 2 and the PR body say they refuse. Four places: (a) an entry of `main`'s rules with no `type`, or `null`, is skipped, even when it lists required checks; (b) a parent of the head that is `null` or has no `sha` counts as a parent; (c) an empty answer for the commit statuses counts as no statuses; (d) a check-runs list shorter than its own `total_count` counts as whole. (c) and (d) come from `merge-checks.sh`, which this check relies on. | (a) `[{"parameters":{"required_status_checks":[{"context":"go"}]}}]`, with `go` never run: exit 0. `[{}]` and `[null]`: exit 0. (b) `"parents":[null]` and `[{}]`: exit 0. (c) an empty statuses body: exit 0. (d) `total_count` 2 with one run listed: exit 0. (a), (c) and (d) were run end to end, (b) in the package | open. **Not a safety finding:** GitHub's own branch protection still holds the merge, and GitHub isn't known to send these shapes. It is important because the ticket promises the refusal |
| F2 | important | fail-open | **A required check that never ran can read as green, through its name.** `requiredChecks` cuts a check's name at the first ` (suite `, to undo the suffix `merge-checks.sh` adds. A check whose own name holds that text, such as a matrix job `test (suite integration)`, is then taken for `test`. The reverse is wrong too: when `main` requires `test (suite integration)` and it is green, the check always refuses, so a healthy pull request can't merge. | `main` requires `test`, only `test (suite integration)` ran: exit 0, `merge-eligible: yes`. `main` requires `test (suite integration)`, and it is green: exit 1, "required, but not green on the head". Both end to end with the real `merge-checks.sh`. That script's suffix is always a number, `-` or `status`, so matching only those, and the whole name as well, would fix both | open. **Not a safety finding:** GitHub's branch protection still holds the merge. It is important because this is the gap the ticket set out to close, and the names are valid on GitHub |
| F3 | nice-to-have | fail-open | **Some things a ruleset or branch protection can require are not looked at**, though the help says "every check that main requires (branch protection, and any ruleset)": ruleset rules of type `workflows` and `code_scanning`, and the app a required check is tied to (`app_id`, `integration_id`); only names are compared. | A `workflows` rule and a `code_scanning` rule each give exit 0 with nothing said. GitHub enforces them itself. Refuse them, or say so in the help | open |
| F4 | nice-to-have | test-gap | **Seven branches have no test that fails when they are broken.** The code is right in each; a later change could lose it unseen. They are: the 100-rule page limit; a ruleset that requires checks but lists none; a deleted fork (`repo: null`); a commit answer for another SHA; the ` (suite ` cut; exit 2 staying 2 when a later condition refuses; a protected `main` whose answer has no `required_status_checks`. | Each branch was changed alone, and the `internal/mergeeligible` tests still passed. The wrapper's shell test was not run against these changes; it has no case for them | open |
| F5 | nice-to-have | docs-code-mismatch | **Two documents.** (a) `docs/ADOPTING.md` §9: the new row has two cells in a three-column table; the Tests cell is missing. (b) `stages/review.md`, Permissions, still says a reviewer writes "only `review.md` and the manifest on the PR branch". A session that commits both together is now refused. | (a) the row for `scripts/merge-eligible.sh`. (b) a head commit with `review.md` and `manifest.md`: exit 1 | open |
| F6 | nice-to-have | claim-without-proof | The PR body says the check refused #227 after its job was cancelled in the queue, and said yes once it passed. The live log given to this review holds only two runs: #227 with `test-macos` pending, and the merged #225, both no. | `checks/live104.txt`. Each condition does read ok on a real answer in one of the two runs, so the claim is likely, but not shown | open |
| F7 | nice-to-have | other | **Four refusals give a wrong or empty reason, or exit 1 where the help says 2.** A pull request answer with no `full_name` says "comes from another repo", exit 1. A commit answer for another SHA says "it has 1 parents". A required check with no name gives an empty name, exit 1. A check-runs answer of another shape reads as "no check runs", exit 1. | Probes of each; all refuse | open |

## Read scope

Only the handed set.

## Raise the bar (not blocking)

- A check that failed and then passed on a re-run always refuses here, as it does in the run. That fits the policy. The reason only says `ci:<name>`; saying that it passed on a re-run would help a person who merges by hand.

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings: F1 and F2 are open
- [x] Every document in the definition of done updated and matching the code (small gaps in F5)
- [ ] Head still green after this commit. At review time `test-macos` was still running on the head; every other check had passed

## Changelog

| Date | Change |
|---|---|
| 2026-12-23 | Review attempt 1 of PR #230 against #104. |

**Verdict: FAIL.** Two important findings are open, F1 and F2. Neither is a safety finding.
