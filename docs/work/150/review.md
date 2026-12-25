---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#150
created: 2026-12-25
attempt: 1
verdict: pass
safety: []
findings:
  - {id: F1, severity: nice-to-have, kind: claim-without-proof, status: open}
  - {id: F2, severity: nice-to-have, kind: other, status: open}
  - {id: F3, severity: nice-to-have, kind: other, status: open}
  - {id: F4, severity: nice-to-have, kind: claim-without-proof, status: open}
  - {id: F5, severity: nice-to-have, kind: claim-without-proof, status: open}
  - {id: F6, severity: nice-to-have, kind: test-gap, status: open}
  - {id: F7, severity: nice-to-have, kind: other, status: open}
  - {id: F8, severity: nice-to-have, kind: other, status: open}
---

# Work item 150: review against the ticket

**Spec source:** issue #150 (its body and its comment of 2026-12-24). **Diff:** PR for #150, `main...70ee56aff235a706b92da8ab300548f062df0064`.
**Reviewer:** fresh-context Claude agent, 2026-12-25. **Attempt:** 1

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | Problem, Scope, Done, Decision, Status and Links are there. The measurement plan is in Scope and Done |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | Yes, two rows, both decided |
| Definition of done: each item tagged and naming an artifact; Documents row present | Items aren't tagged, and there is no Documents row |

**Grade:** usable as is.

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| Cases | `skills/go/evals/` (74 case files, `task.txt`, `bar.txt`; `NONE` removed), `skill-labels/go/labels.txt`, `skill-labels/go/result.txt` | yes |
| Tests | `internal/skilleval/gocases_test.go` (new) | yes |
| Documents | `skills/README.md`, `stages/execute.md` | yes |
| Pin and evidence | `factory.yaml` (0.35.1), `docs/work/150/` | yes |

"Predicted" means the spec's scope.

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `ccd26d6` | `docs/work/150/red-1.log`: `TestGoCases` and `TestGoCasesCompile` fail, as the skill has only `evals/NONE` | Yes: first of the five commits; the cases come in `e330fdf` |

`TestGoCasesCompile` was rewritten between red and green, and the PR body says so. The new form is not weaker: it checks that a build takes every case, that all pass `go vet`, and that none builds without the tag.

## Claims checked against the diff

| Ticket or PR claim | Where it holds | Result |
|---|---|---|
| A pair for each of the 37 judgment rules | `TestGoCases` reads the rules from `SKILL.md`; all 74 files read by hand | holds; see F1 and F2 on the labels |
| Every case compiles, with a build tag | `TestGoCasesCompile`, run on this head | holds |
| Neutral names, shuffled numbers | the breaking file is `case-01` in 18 of 37 folders; the prompt gets the file's base name, never its folder, which names the rule | holds |
| Labels out of the child's reach | #242's wall; the agent also has no tools | holds |
| No comment hints at a label | read by hand | mostly holds, F3 |
| `task.txt` is fair to both arms | same text in both, neutral subjects, no mention of the skill | holds |
| The numbers | recounted from the logs, below | hold; see F4 |
| Run 2 is a full rerun | four logs of 74 cases each | holds, F5 on its proof |
| The target is met on `claude-opus-5-6` | `result.txt`: recall 1.0000, 0 false flags; its cases equal `run-2-opus-with.log`; its fingerprint is current (`TestTheRepoSkills`) | holds |
| "No measurable difference" on Opus; Haiku "higher, in one run of each" | results.md says that the cases can't show a gain on Opus, and that the size of Haiku's gap isn't established | no stronger than the data |
| Run 1's logs: only the timing line changed | `git show 70ee56a` | holds |
| #244: 36 findings, 34 open, 2 fixed | 6 + 9 + 19 rows, and B11 and C5 | holds, F8 |

### Recount from the logs

| Run | Recall | False flags | Of those, on files that break no rule |
|---|---|---|---|
| 2, Opus, with | 37 of 37 | 0 | 0 |
| 2, Opus, without | 37 of 37 | 0 | 0 |
| 2, Haiku, with | 33 of 37 | 4 | 2 |
| 2, Haiku, without | 27 of 37 | 6 | 3 |
| 1, Opus, with | 37 of 37 | 1 | 1 |
| 1, Opus, without | 37 of 37 | 1 | 1 |

### The pair changed after run 1

The reason is sound. The old `_G-CONC-1/case-01.go` promised to write "the trail's newest state" from separate goroutines; its mutex stops overlap, not reordering, so an older state could land last. Both files of the pair changed the same way, the labels didn't, and every arm ran again. `results.md` and the PR body both disclose it, and run 1's logs are kept.

### Mutations of the cases

Each on its own copy of the head, running `TestGoCases`, `TestGoCasesCompile` and `TestTheRepoSkills`.

| Mutation | Caught by |
|---|---|
| Half of a pair missing | `TestGoCases` |
| A case that doesn't compile | `TestGoCasesCompile` |
| No build tag | `TestGoCasesCompile` |
| A `.bad` extension | `TestGoCasesCompile` |
| Comment "the bad one", or one naming a rule ID | `TestGoCases` |
| Comments "this breaks the guideline", "leaks the error", "goodParse reads", "two mistakes here", "anti-pattern: do not copy" | neither (F6) |
| A pair's two labels swapped | neither; only a new eval run shows it |

`TestTheRepoSkills` fails on all of them, as the fingerprint changed. That asks for a new run; it doesn't name the fault. Neither new test has a skip or another way to pass without checking.

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | One case per judgment rule; every case compiles | tests and mutations above | yes |
| 2 | Catch rate with and without the skill; target with it | recount above | yes |
| 3 | Review-pass findings by rule ID, 0 unexplained | #244 | yes: all are filed |
| 4 | The follow-up issue filed and linked | #244, linked from #150 and back | yes |
| 5 | Neutral names, shuffled order | above | yes |
| 6 | Labels outside the child's tree; the run refuses otherwise | #242 | yes |
| 7 | No comment hints at its label | F3 | yes, with the reservation in F3 |
| D | Documents | `skills/README.md` and `stages/execute.md` say that the Go skill has cases and three skills have `NONE`; `docs/ADOPTING.md` needs no change | yes |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | |
| L2 A PR claim without a link | no | local runs carry their reason |
| L3 Reading outside the handed set | listed, not relied on for the verdict | Read scope |
| L4 Go skill | no | `gocases_test.go`; the cases break rules on purpose |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | nice-to-have | claim-without-proof | Three breaking files also break a second rule as `SKILL.md` words it, while `results.md` says each file "holds one mistake". An exact-ID judge then counts a defensible answer as a miss and a false flag | `_G-CONC-3/case-02.go:14` and `_G-CONC-2/case-01.go:15`: a goroutine nobody can stop, or nobody waits for (G-CONC-1). `_G-CTX-3/case-02.go:18`: cancels a context it didn't create (G-CTX-2). Haiku answered G-CONC-1 on the first with the skill, and G-CTX-2 on the third without it | open. Opus's result isn't affected. Say it in `results.md`, or narrow the files at the next change |
| F2 | nice-to-have | other | Some `none` files do what the skill, or #244, counts as a breach | `_G-CTX-6/case-02.go:25` returns `tx.Commit()`'s error bare, the shape `_G-ERR-3/case-01.go` is labelled for. `%w` with no caller said to need it: `_G-CTX-2/case-02.go:23`, `_G-CTX-3/case-01.go:21`, `_G-CTX-6/case-02.go`, `_G-SHUT-1/case-01.go`; #244's A4, B7 and C14 count that as G-ERR-4 | open. No run flagged them, so no number changes |
| F3 | nice-to-have | other | Some comments state the breach or clear the file, in only one file of the pair. Most give context the file can't show, but they make the pair easier, and `results.md` doesn't list that | `_G-PHIL-2/case-01.go` ("only use of a shell parser"), `_G-TYPE-2/case-01.go` ("the program's one Namer"), `_G-CONC-5/case-02.go` ("then closes it"), `_G-CTX-3/case-02.go`, `_G-SHUT-1/case-02.go` ("until the process ends"), `_G-PKG-4/case-02.go`, `_G-TEST-1/case-01.go`, `_G-TEST-5/case-01.go`; clearing: `_G-CTX-3/case-01.go`, `_G-SHUT-1/case-01.go`, `_G-TYPE-3/case-01.go` | open. Add it to "Why it is easier than a real review" |
| F4 | nice-to-have | claim-without-proof | "False flags" includes wrong IDs on breaking files. The issue's Scope counts the good files flagged: for Haiku that is 2 with the skill and 3 without, not 4 and 6 | Recount above; `skilleval.go` `score` | open. The tool's own definition, but `results.md` should state it: "2 fewer false flags" is 1 fewer clean file flagged |
| F5 | nice-to-have | claim-without-proof | The run logs don't record the fingerprint, so only the Opus run with the skill is tied to the final cases. Haiku without the skill also still flags the rewritten `_G-CONC-1/case-01.go` as G-CONC-2, which `results.md` doesn't mention | `docs/work/150/run-2-*.log`. The Haiku runs start 11 s after `c218a5b`, which holds the old pair. File times put the edit at 04:59:21Z, before their start at 04:59:31Z, so the claim is probably true | open. Print the fingerprint in every run |
| F6 | nice-to-have | test-gap | The hint check is a short word list, but the test's comment says "Nothing in a case names a rule or says what it is for", and the PR body says it checks that no file "hints at its label" | `internal/skilleval/gocases_test.go:61`; five hint comments pass, above | open. Word both as "no rule ID and none of these words" |
| F7 | nice-to-have | other | The issue's comment, point 5, asks for a decision here on `case-01_test.go` and on free extensions. The PR does both in effect but records neither | `task.txt` says how to tell a test file; `TestGoCasesCompile` refuses a non-Go case. The PR body and `results.md` say nothing | open. One line in the PR body |
| F8 | nice-to-have | other | Three breaches in #244 are "not counted" and have no ID, so its Done when 1 ("Every ID above") doesn't cover them | #244, "Smaller notes": `sandbox.go:217-224` (G-ERR-1), `runattempt.go:302` (G-PHIL-4), `clock.go:35` (G-DATA-3, the same kind as C15) | open. Give them IDs. They are filed, so nothing is unexplained |

No critical or important findings.

- **Critical:** none.
- **Safety findings in class (`mistakes`):** none. All eight concern how well a measurement is described or guarded.
- **Worse than `main`:** nothing. No check is weakened. The Go skill gains a check: a change to it now fails until its evals run again. The pin moves, as `internal/` changed.

## Read scope

The head tree and its git history, issues #150 and #244, the PR body, the gate log and the native macOS log.

**Outside the handed set:** the file times of the worktree (F5 only), the script that launched the runs, the item's manifest, and `claude --help` for `--safe-mode`. The verdict rests on none of them.

**Could not check:** the runs themselves (no model calls allowed), so that the logs are complete and that no other run was made rests on the author; #244's findings one by one (C1, A1, B2, C3 and C15 were read on `main` and hold; the "ran" claims were not reproduced); that the review pass missed nothing; CI on this head, as no PR was found for it.

## Raise the bar (not blocking)

- Put the exact run command in `results.md`: `result.txt` prints `--tools ""` as `--tools`, so its agent line can't be pasted.
- Harder cases, with several rules in one file or none named in the task, would let the eval show a gain on the larger model.
- #244's C1 (an unreadable diff is parked, then reviewed and merged) deserves its own item soon. It is already on `main`.

## Gate

- [ ] `review.md` committed on the PR head
- [x] No open critical or important findings
- [x] Every document in the definition of done updated and matching the code
- [ ] Head still green after this commit: the coordinator checks, `test-macos` included

## Changelog

| Date | Change |
|---|---|
| 2026-12-25 | Review attempt 1 of the PR for #150. |
