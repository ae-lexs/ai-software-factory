---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#249
created: 2026-12-25
attempt: 2
verdict: pass
safety: []
findings:
  - {id: F1, severity: important, kind: test-gap, status: fixed}
  - {id: F2, severity: important, kind: claim-without-proof, status: fixed}
  - {id: F3, severity: important, kind: claim-without-proof, status: fixed}
  - {id: F4, severity: nice-to-have, kind: other, status: fixed}
  - {id: F5, severity: nice-to-have, kind: fail-open, status: fixed}
  - {id: F6, severity: nice-to-have, kind: test-gap, status: fixed}
  - {id: F7, severity: nice-to-have, kind: docs-code-mismatch, status: fixed}
  - {id: F8, severity: nice-to-have, kind: other, status: open}
  - {id: N1, severity: nice-to-have, kind: claim-without-proof, status: open}
  - {id: N2, severity: nice-to-have, kind: docs-code-mismatch, status: open}
---

# Work item 249: review against the ticket

**Spec source:** issue #249. **Diff:** PR #251, `main...430585b0061c67c920b409eea8c125d2ba3febf1`.
**Reviewer:** Claude (Opus 5.6), 2026-12-25, a fresh context given the handed set; what else it read is under Read scope. **Attempt:** 2

**In short:** it passes. Review 1's three blocking findings are fixed, and so are four of its five small ones. Every number recomputes. Nothing I tried is weaker than on `main`, and `check` is stricter. Three small findings are open (F8, N1, N2). None needs a new run of the model.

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
| Documents | `docs/ADOPTING.md`, `skills/README.md`, `docs/work/249/` | yes |
| Pin | `factory.yaml` 0.35.3 to 0.35.4 | yes |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `44cbb69` | `docs/work/249/red-1.log`: the four new tests and `TestGoCases` fail | yes: then `71d3319` (cases), then `e0fd36d` (the tool and run 1) |
| `5b08000` (attempt 2) | `docs/work/249/red-2.log`: four edits of `result.txt` that `check` took | yes: then `430585b` |

## Claims checked against the diff

| Ticket claim | Where it holds | Result |
|---|---|---|
| 1. `run` runs both arms, and the headline is with minus without | `skilleval.go` (`Run`, `askAll`, `addsLine`) | holds |
| 1. `result.txt` records both arms and the difference | `summary`; `skill-labels/go/result.txt` | holds |
| 1. `check` refuses a difference that doesn't follow from the cases | `checkOne`, `recordedSummary` | holds. A changed, missing, second or indented headline, false totals of either arm, and a missing or doubled case are all refused |
| 2. New cases, each citing chapter and heading, and a test that the words are there | `cases.md`, `TestHandbookCasesCiteTheHandbook` | holds |
| 3. The case list is committed before the first run | The tree at `71d3319` has run 1's fingerprint (`89eed987...`), and its author date is before run 1 | holds, but the linked commits show later commit dates (N1) |
| 3. Every run case is reported; a changed one is named, with the reason | `cases.md`, Changed after run 1. Comparing the trees at `71d3319` and `9c63e5c`: the six named pairs changed, no other case and no label. No case has changed since `9c63e5c` | holds |
| 4. Run on `claude-opus-5-6`, over all cases and the new ones, with enough runs to show how much it moves | `results.md`; the `agent` line of each result; runs 2 to 4 at one fingerprint (`2af3d53b...`, the head's) | holds |
| 5. `skills/go/SKILL.md` doesn't change | Same bytes as `main`, and so are `task.txt`, `bar.txt` and #150's 74 files | holds |

**The numbers.** I recomputed them from the case lines of the four logs and the four result files, not from their totals. Each log and its result file hold the same 204 verdicts, and none lacks a verdict. `run-4.result.txt` is `skill-labels/go/result.txt`.

| Run | All 51: with, without | Handbook 14 | #150's 37 | Difference, all |
|---|---|---|---|---|
| 1 | 50 and 1 false flag, 44 and 11 | 13 and 1, 7 and 10 | 37 and 0, 37 and 1 | +0.1176, -10 |
| 2 | 49 and 0, 45 and 0 | 12 and 0, 8 and 0 | 37 and 0, 37 and 0 | +0.0784, 0 |
| 3 | 49 and 0, 45 and 0 | 12 and 0, 8 and 0 | 37 and 0, 37 and 0 | +0.0784, 0 |
| 4 | 49 and 0, 45 and 1 | 12 and 0, 8 and 0 | 37 and 0, 37 and 1 | +0.0784, -1 |

Every number in `results.md`, `cases.md` and the PR body matches, with the table of files missed in each run, "10 of those 12 files", "ten of its 11 false flags", "13 of 14 to 12" and "7 to 8".

**What a reader needs to judge them** is there: how small the set is, that the cases were picked to find a difference, that the task helps both arms, what changed after run 1 and what that did to each arm, and the two labels that can be argued with. I found no overclaim about the skill.

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | Both arms, the difference, `check` | above | yes |
| 2 | New cases, cited and tested | above | yes |
| 3 | Committed first, all reported | above | yes; N1 and N2 on how it is said |
| 4 | Run on the agents' model, with the spread | above | yes |
| 5 | The skill unchanged | above | yes |
| D | Documents: `docs/ADOPTING.md` §9, `skills/README.md`, `factory skill-eval --help`, `docs/work/249/` | All in the diff. They match the code | yes |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no keys in the diff |
| L2 A PR claim without a link to its source | no | Every link in the PR body opens. The two order claims have links, but what they show needs a word (N1) |
| L3 Reading outside the handed set | listed below | N1 rests on the commit dates, which only GitHub has |
| L4 Go that breaks a rule of the Go skill | no | `askAll` waits for every goroutine it starts (G-CONC-1, G-CONC-3), `ask` defers its `cancel` (G-CTX-2), a zero `Jobs` runs one at a time (G-PHIL-3), and the new `--jobs` test waits for an event, with a limit only to bound it (G-TEST-2). The case files break rules on purpose |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important | test-gap | `TestGoCases` was weaker than on `main` for #150's 37 cases. | I swapped labels in copies, so that the first file breaks the rule in 10, 11, 12, 18, 25, 26 and 27 of the 37. `main` and the head agree on all seven: 12 to 25 pass. The 14 have their own bounds: 3 and 11 are refused, 4 and 10 pass. | fixed |
| F2 | important | claim-without-proof | The edit after run 1 cost the skill a catch, and no document said so. | Said in the PR body, in `results.md` (twice) and in `cases.md`, with the right numbers for both arms. | fixed |
| F3 | important | claim-without-proof | The plan for the three runs had no link to its commit. | The PR body links `9c63e5c`, and that commit's `cases.md` holds the plan. See N1. | fixed |
| F4 | nice-to-have | other | Two files labelled `none` do what the set calls a mistake elsewhere. | `cases.md` names both, `results.md` and the PR body point to it. "Neither arm reported the fault in any run" is true, run 1 included. | fixed |
| F5 | nice-to-have | fail-open | `check` passed a result that also stated a false difference or false totals. | A second headline, before or after, false totals of either arm, and any other extra line are refused. With the comparison taken out, a test fails. | fixed |
| F6 | nice-to-have | test-gap | No test ran more than one agent at a time. | `TestJobsRunAtTheSameTime`. It fails with the limit fixed at 1 or 3, or with no limit, and under `-race` without the lock on printing. It passed 15 times in a row under `-race`. | fixed |
| F7 | nice-to-have | docs-code-mismatch | `skills/README.md` said nothing of the two arms or the difference. | Evals now says both. | fixed |
| F8 | nice-to-have | other | When a file has no verdict, `check` says "its eval fails: recall 0.9608 false-flags 0 against the bar recall 0.9000, false-flags 1", which reads as a pass. It does refuse. `main` words it the same way. | Reproduced on the real `result.txt`, with a verdict taken out of either arm. | open |
| N1 | nice-to-have | claim-without-proof | **The linked commits seem to say the opposite of the two order claims.** The PR body says that `71d3319` came before the first run, and `9c63e5c` before the three runs. Their commit dates are 20:05:27 and 20:05:34 UTC, after all four runs (18:36 to 18:46). The branch was rebased, and nobody says so. The claims hold: the author dates are 18:31:52 and 18:37:28, run 2 was recorded at 18:40:23, and `71d3319` has run 1's fingerprint. | The commit list of PR #251; the `time` line of each `run-<n>.result.txt` | open: one sentence in the PR body, which needs no commit |
| N2 | nice-to-have | docs-code-mismatch | **`cases.md` opens with "Written, and committed, before any of these files went to a model".** That is so of the first version. Twelve of the 28 files, as they stand, were written after run 1, because of its answers. The same document says so further down, so a reader who goes on isn't misled. | `cases.md`, first line, and Changed after run 1 | open |

No critical or important finding is open.

**Against `main`:** I put the same 20 edits to `result.txt` on both versions. The head refuses everything that `main` refuses, and seven that `main` lets through. Both still pass a false line that starts with `#`, `agent` or `time`, and a second, false fingerprint line before the true one. That takes a hand edit, and isn't new.

## Read scope

| Source | Why read | Relied on (finding or verdict) |
|---|---|---|
| GitHub: the commit list of PR #251, with its dates | The order of cases, plan and runs | Yes: N1, and the result for item 3 |
| GitHub: the trees at `71d3319`, `e0fd36d` and `9c63e5c` | The first one's fingerprint; what changed after run 1 | Yes: the result for item 3 |
| GitHub: PR #251's body and state, its links, and how it stands to `main` | The body is the handed one; the links open; the branch isn't behind | L2 only |

`main`'s code was rebuilt from the handed set, by reversing `diff.patch`.

## Raise the bar (not blocking)

- `--help`, `docs/ADOPTING.md` and `skills/README.md` could say that `check` also refuses totals, a verdict or any other line that doesn't follow from the cases. The first two name only the difference, and the README neither.
- The comment on `TestJobsRunAtTheSameTime` says that with fewer at a time none gets past the limit. The fourth agent does, as the first three have left their files. The test still fails, as it should.
- From review 1, still open: `cases.md` could quote the rest of G-TYPE-1's sentence, and an interrupted run still writes over a good `result.txt`, as on `main`.

**What was run:** both versions built with Go 1.26.11. `go vet` and `go test -race` on `internal/skilleval` and `cmd/factory`, and `go test -race` on `internal/skillcheck`; the live wall suite on macOS (10 of 10); `factory skill-eval check`; bad `--jobs` values (refused). The label swaps, the edits of `result.txt` (24 on the head) and nine mutations of `skilleval.go`, all caught. No model was called.

## Gate

- [ ] `review.md` committed on the PR head
- [x] No open critical or important findings
- [x] Every document in the definition of done updated and matching the code
- [ ] Head still green after this commit

The handed gate log and native macOS log both end in PASS for this head, and the handed CI checks are 6 of 6 green, `test-macos` included. The public-artifact check is clean on the PR body, `results.md`, `cases.md` and `review-1.md`. The diff touches no ADR.

## Changelog

| Date | Change |
|---|---|
| 2026-12-25 | Review attempt 2 of PR #251 against #249. |
