---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#249
created: 2026-12-25
attempt: 1
verdict: fail
safety: []
findings:
  - {id: F1, severity: important, kind: test-gap, status: open}
  - {id: F2, severity: important, kind: claim-without-proof, status: open}
  - {id: F3, severity: important, kind: claim-without-proof, status: open}
  - {id: F4, severity: nice-to-have, kind: other, status: open}
  - {id: F5, severity: nice-to-have, kind: fail-open, status: open}
  - {id: F6, severity: nice-to-have, kind: test-gap, status: open}
  - {id: F7, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: F8, severity: nice-to-have, kind: other, status: open}
---

# Work item 249: review against the ticket

**Spec source:** issue #249. **Diff:** PR #251, `main...9893f847e2da6f8895aadec13bab85806d71f26c`.
**Reviewer:** Claude (Opus 5.6), 2026-12-25, a fresh context given the handed set; what else it read is under Read scope. **Attempt:** 1

**In short:** the tool works, every number recomputes, and the cases were committed before the first run. Three things block, all small. One test is weaker than on `main` (F1). The documents don't say that the edit after run 1 cost the skill a catch (F2). One claim that the measurement rests on has no link (F3). None needs a new run of the model.

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | Partly. Problem, Done when, Decision, Scope and class are there. No separate test plan; items 2 and 4 say what is tested and measured. |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | Yes, two rows, both decided. |
| Definition of done: each item tagged and naming an artifact; Documents row present | Five items, each checkable. No tags and no Documents row; the Scope says "and their documents". |

**Grade:** usable as is.

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| Code | `internal/skilleval/skilleval.go`, `cmd/factory/main.go` | yes |
| Tests | `internal/skilleval/{adds,gocases,wall}_test.go`, `scripts/tests/skill-eval-wall.test.sh` | yes |
| Cases, labels, result | 28 files in `skills/go/evals/_H-*/`, `skill-labels/go/{labels,result}.txt` | yes |
| Documents | `docs/ADOPTING.md`, `docs/work/249/` | yes |
| Pin | `factory.yaml` 0.35.3 to 0.35.4 | yes |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `44cbb69` | `docs/work/249/red-1.log`: the new tests fail on the old code and cases | yes: `44cbb69`, then `71d3319` (cases), then `e0fd36d` (the tool and run 1) |

## Claims checked against the diff

| Ticket claim | Where it holds | Result |
|---|---|---|
| 1. `run` runs both arms, and the headline is with minus without | `skilleval.go` (`askAll`, `addsLine`); driven with stub agents | holds |
| 1. `result.txt` records both arms and the difference | `Run`; `skill-labels/go/result.txt` | holds |
| 1. `check` refuses a difference that doesn't follow from the cases | `checkOne` | holds for a changed, missing or stale line, and for a missing arm; not for a second, false line beside the true one (F5) |
| 2. New cases, each citing chapter and heading, and a test that the words are there | `cases.md`, `TestHandbookCasesCiteTheHandbook` | holds. I read each quote in its section, and none is out of context |
| 3. The case list is committed before the first run | The fingerprint of the tree at `71d3319` is run 1's (`89eed987...`) | holds |
| 3. Every run case is reported; a changed one is named, with the reason | `cases.md`, Changed after run 1 | holds. The effect of one change isn't said (F2) |
| 4. Run on `claude-opus-5-6`, over all cases and the new ones, with enough runs to show how much it moves | `results.md`, runs 2 to 4 at one fingerprint (`2af3d53b...`, the head's) | holds |
| 5. `skills/go/SKILL.md` doesn't change | Same bytes as `main`; so are `task.txt` and `bar.txt` | holds |

**The numbers.** I recomputed them from the case lines of the four logs and the four result files, not from their totals. Each log and its result file hold the same 204 verdicts, and none lacks a verdict.

| Run | All 51: with, without | Handbook 14 | #150's 37 | Difference, all |
|---|---|---|---|---|
| 1 | 50 and 1 false flag, 44 and 11 | 13 and 1, 7 and 10 | 37 and 0, 37 and 1 | +0.1176, -10 |
| 2 | 49 and 0, 45 and 0 | 12 and 0, 8 and 0 | 37 and 0, 37 and 0 | +0.0784, 0 |
| 3 | 49 and 0, 45 and 0 | 12 and 0, 8 and 0 | 37 and 0, 37 and 0 | +0.0784, 0 |
| 4 | 49 and 0, 45 and 1 | 12 and 0, 8 and 0 | 37 and 0, 37 and 1 | +0.0784, -1 |

Every number in `results.md` and in the PR body matches. "10 of those 12 files" and "ten of its 11 false flags" match too, and so does the list of files missed in each of runs 2 to 4.

**The change after run 1** is justified. The old files used `%v` as the handbook advises, and one objection to that filled the arm without the skill. The change lowers the headline, from +0.12 to +0.08, so it doesn't flatter the skill. Comparing the trees shows that only the six named pairs changed, and no label.

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | Both arms, the difference, `check` | above | yes, with F5 as a gap |
| 2 | New cases, cited and tested | above | yes; F4 on one label |
| 3 | Committed first, all reported | above | yes; F2 on what is said |
| 4 | Run on the agents' model, with the spread | above | yes |
| 5 | The skill unchanged | above | yes |
| D | Documents: `docs/ADOPTING.md` §9, `factory skill-eval --help`, `docs/work/249/` | The first two match the code. `results.md` leaves out F2; `skills/README.md` isn't updated (F7) | partly |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no keys in the diff |
| L2 A PR claim without a link to its source | yes | PR body, "What the numbers don't say", first bullet (F3) |
| L3 Reading outside the handed set | listed below | Commit order and the older trees, from GitHub. F2 and F3 stand on the handed set alone |
| L4 Go that breaks a rule of the Go skill | no | `askAll` waits for every goroutine it starts (G-CONC-1, G-CONC-3), `ask` defers its `cancel` (G-CTX-2), and a zero `Jobs` runs one at a time (G-PHIL-3). The case files break rules on purpose |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important | test-gap | **`TestGoCases` is weaker than on `main` for #150's 37 cases.** The check that the numbers are shuffled now counts all 51 pairs together, with bounds of 17 to 34. On `main` the 37 had bounds of 12 to 25. The new 14 add 7, so the 37 can now go from 10 to 27. The PR body says that the test "asks no less of #150's". By "Never worse than `main`" this is fixed before landing. | Reproduced. I swapped labels in copies so that the first file breaks the rule in 10, and then in 11, of the 37: `main` refuses both and the head passes both. Today's cases are fine: 18 of 37, and 7 of 14. `internal/skilleval/gocases_test.go`, `first < pairs/3` | open: count the two sets apart |
| F2 | important | claim-without-proof | **The edit after run 1 cost the skill a catch, and no document says so.** In run 1 the run with the skill caught `_H-G-PHIL-3/case-01.go`. After the edit it misses it in all three runs, which is why 13 of 14 became 12. Three places read otherwise. (a) The PR body: the skill "misses 2 of the 14 every time", G-PHIL-3 among them. (b) `results.md`: "its text states both rules, and the model doesn't apply them here". (c) `cases.md`, Changed after run 1: it gives the edit's effect on the arm without the skill only. | `run-1.log`: `case _H-G-PHIL-3/case-01.go` got `G-PHIL-3`, pass. `run-2.log` to `run-4.log`: got `none`, fail | open: say it in the three places |
| F3 | important | claim-without-proof | **Lens L2.** "The plan for the three runs after that was committed before they started" has no link to the commit. The measurement rests on that order, and the squash will hide it. The claim is true: the plan is in `9c63e5c` (18:37:28 UTC), and run 2 was recorded at 18:40:23. | PR body; the commit list of PR #251 | open: link the commit; no new commit is needed |
| F4 | nice-to-have | other | **Two files labelled `none` do what the set calls a mistake elsewhere.** (a) `_H-G-PKG-1/case-02.go`: `Desk{}` panics on its nil `Loans`, with no constructor and no word that the field is required. That is the mistake planted in `_H-G-PHIL-3/case-01.go`. Its pair, `case-01.go`, does the same with a nil `DB`, so it holds two mistakes. (b) `_H-G-SHUT-3/case-02.go` returns `Shutdown`'s error bare, and `cases.md` says that a bare `io.ReadAll` error "breaks G-ERR-3". This one is weaker, as the handbook's own example does the same. `cases.md` says that "one label can be argued with". The numbers don't move: both arms answered `none` for both files in runs 2 to 4. | (a) reproduced: both zero values panic with a nil dereference. (b) read | open: name them in `cases.md` |
| F5 | nice-to-have | fail-open | **`check` passes a result that also states a false difference.** It looks for the right headline anywhere in the file, so a second one above it (`catch rate +9.0000`) passes. The totals of each arm aren't checked either: `without recall 0.7000` passes when the cases give 0. It takes a hand edit, as `run` writes each line once. `main` doesn't check its totals either, so this isn't worse. | Reproduced with a stub agent and an edited `result.txt`, for each line | open |
| F6 | nice-to-have | test-gap | **No test runs more than one agent at a time.** No test sets `Jobs` or `--jobs`. With the limit fixed at 1, or without the lock on printing, every test still passes under `-race`. The code itself is right: runs with 1, 4 and 50 jobs gave the same result. | Two mutations survive; five others are caught | open |
| F7 | nice-to-have | docs-code-mismatch | `skills/README.md`, Evals, still describes `run` as one run and `check` as "changed ... or misses its bar". It says nothing of the two arms or the difference. | `skills/README.md` line 14 | open |
| F8 | nice-to-have | other | When a file has no verdict, `check` says "its eval fails: recall 1.0000 false-flags 0 against the bar recall 0.9000, false-flags 1", which reads as a pass. `main` does it too, and the second arm gives it one more way to happen. | Reproduced, with a verdict missing in either arm | open |

## Read scope

| Source | Why read | Relied on (finding or verdict) |
|---|---|---|
| GitHub: the commit list of PR #251, and its trees at `71d3319` and `9c63e5c` | The order of cases, runs and plan; the fingerprints; what changed after run 1 | Yes: the result for item 3, and the note in F3 that the claim is true |
| GitHub: PR #251's body and checks | The body is the handed one; the state of CI | No |

`main`'s code was rebuilt from the handed set, by reversing `diff.patch`.

## Raise the bar (not blocking)

- `cases.md` could quote the rest of G-TYPE-1's sentence: more methods are acceptable "when tightly cohesive". The case still holds, as it has two jobs.
- An interrupted run still writes `result.txt`, over a good one. `main` does the same.

**What was run:** both versions built with Go 1.26.11. `go test -race` on `internal/skilleval`, `internal/skillcheck` and `cmd/factory`; `go vet` on the 28 files; the live wall suite on macOS (10 of 10); `factory skill-eval check`. With stub agents: 1, 4 and 50 jobs, bad `--jobs` values, and a missing verdict, a failure, silence and a timeout. 16 edits of `result.txt`, on the head and, where they apply, on `main`: the head passes nothing that `main` refuses. Seven mutations. No model was called.

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings
- [ ] Every document in the definition of done updated and matching the code
- [ ] Head still green after this commit

The handed gate log and the native macOS log both end in PASS for this head. The public-artifact check is clean on the PR body, `cases.md` and `results.md`. The diff touches no ADR. When I looked, `lint` and `gitleaks` had passed on the PR, and `go`, `test-linux`, `test-macos` and `pin-bump` were still running.

## Changelog

| Date | Change |
|---|---|
| 2026-12-25 | Review attempt 1 of PR #251 against #249. |
