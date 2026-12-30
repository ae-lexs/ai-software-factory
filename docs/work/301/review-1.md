---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#301
created: 2026-12-30
attempt: 1
verdict: fail
safety: []
findings:
  - {id: F1, severity: important, kind: fail-open, status: open}
  - {id: F2, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: F3, severity: nice-to-have, kind: docs-code-mismatch, status: open}
---

# Work item #301: review against the ticket

**Spec source:** issue #301, and the owner's brief for the item. **Diff:** PR #302, `main...0728ddcd0c90788e87473047ab072a6b2f33fb49`; the last code commit is `9c1343a`.
**Reviewer:** Claude, fresh context, 2026-12-30, given the spec, the PR body, the diff, the head's tree, the gate log and the brief. **Attempt:** 1

**In short:** the reported case is fixed, and the live check holds. In a plain read I found no way for a real failure or a never-retried check to read as passed. One case blocks: with `--required-only`, the agent merge's read, a cancelled check whose newer run is still queued no longer holds the gate. `main` refuses that commit; this head lets it through.

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | A short bug issue: problem, done-when and scope only |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | None in the issue. The brief settles both rules |
| Definition of done: each item tagged and naming an artifact; Documents row present | Five checkable items; no Documents row. The PR body lists the documents |

**Grade:** usable with the gaps above.

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| The gate | `scripts/merge-checks.sh` and its suite | yes |
| The assignee | `internal/run/owner.go`, `cmd.go`, `render.go`, `internal/prompt/prompt.go`, `internal/config/config.go`, tests, golden files, `factory.yaml` | yes |
| The lint check | `scripts/assignee-check.sh`, its suite, `Makefile`, `scripts/tests/tmp.test.sh` | yes |
| Documents, evidence | `stages/verify.md`, `stages/execute.md`, `CONTRIBUTING.md`, `docs/ADOPTING.md`, `docs/work/301/` | yes |

No prediction was in the handed set; "yes" means the file belongs to the item.

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `0ed4008` | `docs/work/301/red-1.log`: the RMP#164 pattern exits 1, the prompt assigns the logged-in account, a run starts with no owner | yes (`4129281` is next) |

## Claims checked against the diff

"Run" means I ran the head's script and `main`'s (`6304c7e`) side by side on the same stubbed answers.

| Claim | Where it holds | Result |
|---|---|---|
| Cancelled before it started, then a newer pass: passed | `read_checks` (`$newer`), `capacity`, `superseded` | holds, run; a chain of two cancelled runs and then a pass too |
| Cancelled and never run again, or only an older pass: blocks | `.id > $l.id` in `read_checks` | holds, run; also when the old suite is re-run and cancelled after the pass |
| Cancelled after a runner or a step: blocks | `never_started` | holds, in the suite; also when only an earlier attempt of the suite had steps, run |
| A newer run that failed, or failed and then passed: blocks | the newer suite keeps its own verdict | holds, run |
| Another workflow's or app's check of the same name doesn't count | `workflow_of`, `actions` | holds, run for the workflow, in the suite for the app |
| "A newer run still waiting makes the check pending ... It never passes that way (exit 3)" | `capacity`, `evaluate` | **does not hold** with `--required-only` or `--late` (F1) |
| What can't be read is exit 2 | `never_started`, `workflow_of` | holds, in the suite |
| The execute prompt names the owner | `prompt.go`, `render.go`, `owner.go` | holds |
| The prompt and `stages/execute.md` were the only two places that assign | a search of the head's tree for assign calls and `gh` create and edit calls | holds |
| A missing or malformed owner, or the agent account, is refused before a claim | `Main` in `cmd.go`, `checkOwner` | holds, `TestRunRefusesWithNoOwner` |
| `make lint` refuses "me" in an assign call | `assignee-check.sh`, `Makefile` | holds for the forms its header lists, but for escaped quotes (F2) |

**Suites run:** `merge-checks` (176 passed), `merge-eligible` (56) and `assignee-check` (36); `go vet`, `gofmt` and the tests of `internal/run`, `internal/prompt` and `internal/config` in the pinned Go image. All pass. The #200, #207, #289 and #104 cases are unchanged and pass.

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | Cancelled before it started, a newer run passed: not a failure | the `301 RMP#164` cases | yes |
| 2 | Otherwise it stays a failure; a newer unfinished run "holds the gate as pending, never as passed" | the other `301` cases | **no:** not under `--required-only` or `--late` (F1) |
| 3 | Every assign names the owner; a bad owner is refused first | `owner301_test.go`, golden files | yes |
| 4 | `make lint` fails on "me" in an assign call | `assignee-check.test.sh` | yes for the usual forms (F2) |
| 5 | Live, read-only: RMP#164's head passes | I repeated the read: 25 passed, 0 failed, both cancelled runs named, exit 0 | yes |
| D | Documents: `stages/verify.md`, `stages/execute.md`, `CONTRIBUTING.md`, `docs/ADOPTING.md` | in the diff; they match the code except F1 and F3 | yes, but for F1 |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types in the diff |
| L2 A PR claim without a link | no | `scripts/pr-body-check.sh` is clean: 23 claims, 3 with a reason |
| L3 Reading outside the handed set | yes, listed | Read scope, below |
| L4 Go skill | no | errors carry the file and the reason; no contexts or goroutines added |
| L5 Terraform skill | no | no Terraform |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important | fail-open | **With `--required-only` or `--late`, a cancelled check whose newer run is still queued doesn't hold the gate.** `main` exits 1 there; this head exits 0. | `scripts/merge-checks.sh` (`capacity`, `evaluate`) | open |
| F2 | nice-to-have | docs-code-mismatch | **The lint check misses more forms than it says, and flags reads.** | `scripts/assignee-check.sh` | open |
| F3 | nice-to-have | docs-code-mismatch | **"Every attempt was cancelled" isn't the rule the code applies.** | four places, below | open |

**F1.** `capacity` changes the cancelled run from `FAILED` to a plain `pending`. `evaluate` then treats it like any unfinished check: `pending (not required)` under `--required-only`, `pending (late)` under `--late`. Neither holds the exit code.
- Reproduction: check `t` passed; check `x`, not required, is cancelled in suite 21 (no runner, 0 steps) and queued in suite 22, same workflow.

  | Options | `main` | This head |
  |---|---|---|
  | `--require t --required-only` | 1 | **0** |
  | `--late x` | 1 | **0** |
  | none | 1 | 3 |

- Effect: `merge-eligible.sh` takes exit 0 as green (`requiredChecks` in `internal/mergeeligible/mergeeligible.go`), so an agent merge can land while `x` has never passed. If the queued run is cancelled too, that is the cancelled-and-never-retried check the brief says must block.
- Why it blocks: done-when 2 says "never as passed", the brief says a check with no newer pass "stays a failure", and `stages/review.md` (**Never worse than `main`**) refuses a case that `main` refuses and the pull request lets through.
- In its favour: `main` already lets the same thing through inside one suite (#289: cancelled in the queue, its re-run queued, not required). So this may be the wanted rule, but nothing says so, and extending it to separate suites is the owner's decision.
- Not a safety finding: a check `main` requires still holds (exit 3, tested), and branch protection holds it too.
- Every place that says otherwise: the PR body (Summary, third bullet), `stages/verify.md` (the new rule), the script's header (`passed (superseded)`). The tests cover only a required check.
- Fix: keep such a check plain `pending` under `--required-only`, as `cap=failed` does for an earlier real failure, with its own note, and test it. Decide `--late` the same way, or state there that execute's wait goes on and the merge holds.

**F2.** The header and the PR body give one limit, a word held in a variable. Not flagged either:
- escaped quotes, in Go or JSON: `"gh pr create --assignee \"@me\""`. The header says Go and JSON arguments are read;
- joined short flags: `gh pr create -fa @me`, `-da @me`;
- separately quoted or spaced lists: `"ae-lexs","@me"` and `"ae-lexs, @me"`;
- Go arguments split over two lines, and `$'@me'`;
- a file whose last line ends in a backslash: that line is never tested.

Flagged, though they assign nothing: `gh pr list --assignee @me`, `gh issue list -a @me`, `gh search prs --assignee=@me`, `grep -a @me`, and a document that says never to write it.
- Reproduction: one tracked file for each form in a new repo, then `scripts/assignee-check.sh --root <repo>`.
- Severity: the head's tree holds none of these forms, and `TestPromptAssignsTheOwner` guards the one real call.
- Fix: allow a backslash before a quote and letters before the `a` of a short flag, test the last line at the end of a file, and list the rest under "Not seen".

**F3.** An attempt that passed before the cancelled one in the same suite is ignored: passed, then cancelled in the queue, then a newer suite passed reads `passed (superseded)` (run). The result is right by the brief. The wording isn't: the script's header, the comment on `capacity`, `stages/verify.md` and the PR body say every attempt was cancelled.
- Fix: "the latest attempt, and every earlier one that failed, was cancelled before it started".

## Read scope

| Source | Why read | Relied on (finding or verdict) |
|---|---|---|
| The four check runs of RMP#164, and the head's gate on that commit, through read-only `gh` calls | done-when 5 | done-when 5 only; `live-164.log` shows the same |
| `scripts/merge-checks.sh` at `6304c7e` and `4129281` | to compare with `main`; to check that the live log's commit has the head's script (it does) | F1, for `main`'s exit codes |
| PR #302's assignee, commits and checks | the claims on the owner and the commits | no |

**Not checked:** the public-artifact check, since it needs the operator's private deny file. A search of the PR body and the item's `live-164.log` and `red-1.log` for home folders and notes paths found nothing. ShellCheck wasn't run again; CI's `lint` is green on this head.

## Raise the bar (not blocking)

- `stages/verify.md` has the verify report record each capacity check and its job ids. Say the same for a superseded one.
- The test "the newer run is queued: pending, 3" has the pattern `...|0 failed`, so it doesn't check that suite 21's own line says pending.

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings: F1 is open
- [ ] Every document in the definition of done updated and matching the code: `stages/verify.md`, F1
- [ ] Head still green after this commit. At `0728ddc`: `go`, `lint`, `pin-bump`, `gitleaks` and `macos-native` passed; `test-linux` and `test-macos` were still running

## Changelog

| Date | Change |
|---|---|
| 2026-12-30 | Review attempt 1 of PR #302 against #301. |
