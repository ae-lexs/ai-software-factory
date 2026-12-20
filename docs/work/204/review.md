---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#204
created: 2026-12-20
findings:
  - {id: F1, severity: important, kind: other, status: fixed}
  - {id: F2, severity: nice-to-have, kind: docs-code-mismatch, status: fixed}
  - {id: F3, severity: nice-to-have, kind: fail-open, status: open}
---

# Work item 204: review against the ticket

**Spec source:** issue #204 (Problem, Done when 1-5, Not in scope; the Comments section is empty). **Diff:** PR #205, `main...bb9cff6309bcf874657750fc3397f47f4fc3c5d7` (main `b40def0`), the whole diff.
**Reviewer:** fresh-context Claude reviewer child, 2026-12-20, the handed set only. **Attempt:** 2

**Verdict: PASS.** Review 1's F1 and F2 are fixed on this head. F3 (nice-to-have) stays open and can't close execute. No new finding. Nothing critical or important is open, and there is no safety finding in the threat class (`mistakes`).

## The three questions

1. **Can an item in a repo with no gate targets get from execute to review under `factory run`, through the real `manifest.sh`? Yes.** The steps, in `internal/run/run.go` 302-325:
   - `Exec.Gate` runs nothing where `needs-gate-log` exits 1.
   - gate-pass holds with no log, and ci-green still has to pass.
   - `Exec.Advance` cites `https://github.com/OWNER/REPO/commit/<head>/checks`.

   `TestAdvanceToReviewWithNoGateTargets` runs `Gate` then `Advance` on the repo's own `manifest.sh`, schemas and `factory.yaml`, for the fixture and RMP. It fails on the red commit and passes on the head. My probe of the head's `manifest.sh` gives the same: both repos exit 1 from `needs-gate-log`, then advance to `stage: review` with that link recorded. With the old evidence (`gate-<sha>.log`, no file) the probe is refused, as in review 1. The review step needs no gate log either: `internal/reviewscope/reviewscope.go` 336-348 takes the log only when it exists. Not shown: a complete live `factory run`. No single test joins the loop, the iteration and the real script; #201 (c) is the live one.
2. **Can execute close without a gate log where one is needed, or on CI that isn't the head's? No path found in this PR.**
   - `manifest.sh advance` applies the rule again itself (lines 457-489). Whatever evidence a caller passes, a repo with gate targets gets only a PASS log for the branch head. Probe: the factory with a checks link exits 2 and stays at execute. The shell suite (`ci_evidence factory`) and `TestAdvanceToReviewStillNeedsTheGateLog` pin this.
   - An unlisted repo, or a repo name in another case in the manifest, exits 2 and stays at execute (probe).
   - The link's SHA is the same `head` variable that `WaitChecks` and `Iterate` just read. The manifest's repo and the run's repo are the same one: `internal/queue/queue.go` 177 refuses any other.
   - If the branch moves on origin afterwards, the review commit and the agent merge are refused (`commitReview`, `reviewCommitOnly`).
   - No check runs at all is pending in `merge-checks.sh`, never a pass.
   - `manifest.sh` itself still accepts free text as evidence in a repo with no gate targets, so a hand-typed link to another commit would pass. That is `main`'s behaviour, unchanged here.
3. **Is #207's late-checks behaviour intact? Yes.** `late` is set only at execute (`internal/iteration/iteration.go` 636-640). `WaitChecks` passes `c.Late`; `Merge` passes none, then reads `merge-checks.sh` again with no `--late` (`internal/run/exec.go` 602-608, 848-853). `late_checks: [test-macos]` is unchanged in `factory.yaml`. The diff touches neither `merge-checks.sh` nor either `late207_test.go`. A late check may still be pending when the link is cited, which is #207's rule; the link names the head, so it shows the final result later.

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | Partly: Problem with a reproduction, Done when, Not in scope. No separate decision, test-plan or measurement section; adequate for a bug of this size |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | No decision section; nothing open. The target repo's own `gate:` list is recorded as Not in scope |
| Definition of done: each item tagged and naming an artifact; Documents row present | Each item names an artifact; item 5 is the Documents row. Items aren't tagged pre- or post-merge; all read as pre-merge |

**Grade:** usable with the gaps above. Done when 3 never says the run must then reach review; the Problem does, and that is what F1 was judged against.

## Diff stat

`diff.patch`: 14 files.

| Area | Files | Inside the predicted set? |
|---|---|---|
| Shell rule and its tests | `scripts/manifest.sh`, `scripts/tests/gate-check-advance.test.sh` | yes |
| Iteration | `internal/iteration/iteration.go`, `exec_test.go`, `iteration_test.go` | yes |
| Run | `internal/run/exec.go`, `cmd.go`, `gate204_test.go`, `advance204_test.go`, `review1_test.go` | yes; the `review1_test.go` stub is a recorded exception and only adds |
| Config | `factory.yaml` (fixture entry, pin 0.19.0) | yes |
| Docs | `stages/execute.md`, `docs/ADOPTING.md` | yes |
| Review record | `docs/work/204/review.md` (review 1, identical to `earlier/review-1.md`) | yes |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `15398e0`, rebased `a4a7c04` | `checks/red-execute-1.log`: 4 Go tests and 6 shell cases fail | yes: before `3b42d96` in `checks/commits.txt` |
| `764b10a` (attempt 2) | `checks/red-execute-2.log`: `TestAdvanceToReviewWithNoGateTargets` fails for both repos on the missing `gate-<head>.log`, which is F1 itself; `TestAdvanceToReviewRefusesAnUnreadableRule` fails; `TestAdvanceToReviewStillNeedsTheGateLog` passes, as the PR body says | yes: before `bb9cff6` in `checks/commits.txt` |

## Claims checked against the diff

| Ticket claim | Where it holds | Result |
|---|---|---|
| DW1: `needs-gate-log` exits 0, 1 or 2 by manifest.sh's own rule; `advance` uses the same function | `scripts/manifest.sh` 230-244 (`needs_gate_log`), 460 (advance), 555-558 (the op); shell cases for each exit | holds; the argument is `MANIFEST`, a recorded exception (F2) |
| DW2: gate-pass holds with no log on exit 1, errors on exit 2, unchanged on exit 0 | `internal/iteration/iteration.go` 680-694, 794-808; `TestExecNeedsGateLog`, `TestGatePassNeedsGateLog`, `TestPredicates` | holds |
| DW3: `factory run` runs no gate-check where no log is needed | `internal/run/exec.go` 355-376; `TestGateOnlyWhereAGateLogIsNeeded` | holds |
| DW4: the fixture's entry, pull-request, `standards:`, no `gate` | `factory.yaml` 57-65; the probe reads it as exit 1 | holds |
| DW5: red first; docs agree; pin bumped | the two red logs; the Documents row below; pin 0.19.0, `pin-bump` green | holds |
| Problem: execute can pass under `factory run` in RMP and the fixture | question 1 above | holds (it did not at review 1) |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | `needs-gate-log`, shared with advance | `scripts/manifest.sh`; `gate-check-advance: 42 passed, 0 failed` in the gate log | yes |
| 2 | gate-pass follows it | `internal/iteration` `ok` in the native log | yes |
| 3 | run follows it | `internal/run` `ok` in the native log | yes |
| 4 | fixture entry | `factory.yaml` 57-65 | yes |
| 5 | red first, docs, pin | as above | yes |
| D | Documents: `stages/execute.md`, iteration's help, ADOPTING §9 (also run's help and `manifest.sh` usage) | all in the diff; each matches the code, including the checks link added in attempt 2 | yes |

On the head: the gate log ends `gate-check: PASS bb9cff6309bcf874657750fc3397f47f4fc3c5d7`; CI is 6 of 6 passed, `test-macos` included (`checks/merge-checks-bb9cff6.log`); native macOS `go test -race -count=1 ./...` has every tested package `ok`. I ran no Go tests myself (no Go toolchain here); these logs are the evidence.

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types in the diff |
| L2 A PR claim without a link to its source | no | CI, jobs, tests and commits are linked; the 9 linked test lines point at what the body names; the gate and native lines say "a local artifact" |
| L3 Reading outside the handed set | no | only the handed set |

## Public artifacts

`public-artifact-check.sh` with `deny.txt` on `pr-body.md`: `clean (1 input(s), 17 patterns)`. A manual read agrees: no local path, vault name or wiki-link opener. The item's tracker comments were not handed over, so they are not checked. No ADR is changed in the diff.

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important | other | Review 1: `Exec.Advance` always cited `gate-<head>.log`, so an item in a repo with no gate targets parked after passing execute. Now it asks `needsGateLog` and cites the head's checks where no log is needed; a rule it can't read is an error before the branch or the manifest moves. Not a safety finding: it failed closed | `internal/run/exec.go` 726-752; `internal/run/advance204_test.go`; `checks/red-execute-2.log`; probe | fixed in `bb9cff6` |
| F2 | nice-to-have | docs-code-mismatch | Review 1: the ticket says `needs-gate-log OWNER/REPO`, the code takes `MANIFEST`. The PR body now lists it under Recorded exceptions, with the reason | `pr-body.md`, Recorded exceptions | fixed (PR body) |
| F3 | nice-to-have | fail-open | Exit 1 means "needs no log", and is also what `set -e` gives on an unexpected failure. Reproduced: an unlisted repo with stderr closed exits 1, not 2. The Go callers always capture stderr, so they can't reach this case. Attempt 2 adds a third reader, `Exec.Advance`, but a wrong "no" there is still refused by `advance`, which applies the rule itself (same probe: exit 1, stage still execute). Not a safety finding | `scripts/manifest.sh` 84, 230-244, 555-558; `internal/iteration/iteration.go` 794-808; `internal/run/exec.go` 355-364; probe | open, not blocking |

Every instance of each kind:
- **other:** one, F1. The verify evidence is the review's URL and was never affected.
- **docs-code-mismatch:** one, F2. The five texts in the Documents row agree with the code.
- **fail-open:** one, the exit-1 overlap, read in two places (`Exec.NeedsGateLog` in iteration, `Exec.needsGateLog` in run).

No critical or important findings are open.

## Read scope

Only the handed set. One probe, in `out/scratch/`: the head's `manifest.sh`, schemas and `factory.yaml`, with `artifact-check.sh`, `factory-config.sh` and the tracker stubbed; output in `out/scratch/probe.log`. The stubbed artifact check is covered by the shell suite, which runs the real one.

## Raise the bar (not blocking)

- F3: give "not needed" an exit code errexit can't produce, or print the answer on stdout with exit 0.
- `Exec.NeedsGateLog` (iteration) and `Exec.needsGateLog` (run) are two copies of one exit-code reading; sharing one would keep them equal.
- `run.go` 310 still drops `Gate`'s error; logging it would make a park easier to read.
- In a repo with no gate targets, `manifest.sh advance` could check that a `/commit/<sha>/checks` link names the manifest's repo and branch head, as it does for a gate log.
- One test through `Run` with the real `manifest.sh` and iteration would have caught F1 at attempt 1.

## Gate

- [ ] `review.md` committed on the PR head
- [x] No open critical or important findings
- [x] Every document in the definition of done updated and matching the code
- [ ] Head still green after this commit: to be read after the review commit

## Changelog

| Date | Change |
|---|---|
| 2026-12-20 | Review attempt 2 of PR #205 against #204. |
