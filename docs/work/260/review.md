---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#260
created: 2026-12-26
attempt: 1
verdict: pass
safety: []
findings:
  - {id: F1, severity: nice-to-have, kind: claim-without-proof, status: open}
  - {id: F2, severity: nice-to-have, kind: claim-without-proof, status: open}
---

# Work item 260: review against the ticket

**Spec source:** issue #260. **Diff:** PR #262, `main...981ae4281fddc39087707945cb2ea61bbf09971f`.
**Reviewer:** fresh-context agent, 2026-12-26, given the handed set only (spec, PR body, diff, head tree, checks). **Attempt:** 1

**Verdict: pass.** Every "Done when" holds. Every figure in `results.md` and the PR body matches the run logs, recomputed with separate code. The two findings are nice-to-have, both on how far the detection figures can be read.

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | Problem, Done when, Decision, Scope and class are there. No separate test plan; Done when 3 says how the numbers can be checked. |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | Yes, one row, decided. |
| Definition of done: each item tagged and naming an artifact; Documents row present | Five checkable items, not tagged. The document is named under Scope. |

**Grade:** usable as is.

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| `docs/work/254/results.md` | 1, changed | yes |
| `docs/work/254/rescore.awk`, `rescore.txt` | 2, new | yes, Done when 3 |
| `docs/work/260/spec.md` | 1, new | yes, the item's own record; same text as the handed spec |

## Red-first proof

None, and the PR body records the exception: a document and a counting script, no change in behaviour. Accepted.

## Claims checked against the diff

| Claim | How checked | Result |
|---|---|---|
| Detection and naming, with, without and the difference, all 11 runs | Recomputed from each log's case lines with my own script | holds |
| Clean files flagged in the complete runs: 0 with; 2 of 51 and 3 of 30 without | Recomputed | holds |
| "False flags" without the skill: 36, 33, 33 and 15, 14, 16 | Recomputed, and the logs' own lines | holds |
| By class, recorded runs | Recomputed; Terraform classes from `docs/work/80/cases.md`, whose rule and breaking file agree with the logs | holds |
| By kind of wrong answer, six complete runs | Recomputed | holds |
| "The rest of the naming difference is on files that both arms flag" | Counted: 34, 31, 31 for Go and 12, 11, 13 for Terraform, which with the detection difference make up the whole. No file is flagged only without the skill. | holds |
| With the skill, every flag on a breaking file has the right ID; one miss, G-PHIL-3's handbook case, in every run | Recomputed over all 11 runs | holds |
| Files with "none" in every run: six Go, two Terraform, and TF-FILE-1 but for one incomplete run | Recomputed; that run is 5 | holds |
| Six files with no verdict, all without the skill: Terraform's four break a rule, Go's two are clean | Read from the logs | holds |
| `rescore.awk` is right, and `rescore.txt` is its output | Read it; ran it as its usage line says: byte-equal. Its figures agree with my script's | holds |
| The naming column agrees with `skill-eval`'s `recall` lines in all 11 logs | Compared | holds |
| Runs 5 and 6 are the ones in `skill-labels/<name>/result.txt` | Byte-equal | holds |
| #249 and #80 scored naming only, with subjects given to both arms: +0.08, +0.03 | Their `results.md` | holds |
| #249 also missed G-PHIL-3 and G-CTX-2; four of the six Go files and TF-OUT-2 were the gains there | Their `results.md` | holds |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | Two measures, each with, without and the difference, three complete runs each | *Two measures* | yes |
| 2 | What detection can't show | "A flag under another ID may be about something else in the file" | yes |
| 3 | From the committed logs, no new run; script and output committed | `rescore.awk`, `rescore.txt`; no log is added | yes |
| 4 | #254's F1, F2, F3 and F5 corrected | Table below | yes |
| 5 | Nothing else changes | The diff holds the four files above: no log, recorded result, skill, case, label or check | yes |
| D | Documents: `docs/work/254/results.md` | Matches the logs | yes |

| #254 finding | Now |
|---|---|
| F1, an inference stated as a fact | The heading, "can't name what it finds" and "probably between the two" are gone; counts replace them. |
| F2, the cause of the Terraform failures | "Isn't sure which ID fits" is true of all four lines, and the quote now holds the sentence that fails the line. |
| F3, the cap, and the link to what is measured | "At most eight runs of each skill", and the text says the rule and the score aren't independent, and why. |
| F5, "nearly all" | Gone. The false flags and the clean files flagged are given for each skill. |

**Nothing true that matters was lost.** The old by-class false flags are no longer in the text; the logs still hold them.

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types |
| L2 A PR claim without a link to its source | no | claims name the file or command; the local gate run says it has no link |
| L3 Reading outside the handed set | listed, not relied on | Read scope |
| L4 Go that breaks a rule of the Go skill | no | no Go in the diff |
| L5 Terraform that breaks a rule of the Terraform skill | no | no Terraform in the diff |

## Findings

No critical or important findings. Threat class `mistakes`; neither is a safety finding: neither can lose data, leak a secret, change anything destructively or get around a guard.

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | nice-to-have | claim-without-proof | "None" is read as "didn't see the fault"; the logs don't show that | below | open; one instance new, one already on `main` |
| F2 | nice-to-have | claim-without-proof | In the failed Terraform runs, a no-verdict answer that does report a finding counts as not flagged, so their +0.13 is too high | below | open; new in this PR |

**F1.** The limits are stated in one direction only. Both tasks say "Report a rule only when the file clearly breaks it", and the arm without the skill has only IDs. So it can see something, find no ID that clearly fits, and answer none. Instances in `docs/work/254/results.md`:
- *What detection can't show*: "the detection figures without the skill are upper bounds, and what the skills add could be more". That is right for flags on the right fault. It isn't shown for faults seen, and there what the skills add could also be less. New in this PR; the PR body has the "upper bounds" half too.
- *The answers without the skill*: "These nine are the clearest sign of what a skill makes the model see". They show what it makes the model report. `main` has this sentence.

*Failure scenario:* someone quotes +0.12 and +0.10 as the least a skill adds to seeing faults. *Fix:* add that "none" may also mean it knew no rule for what it saw, and write "report" for "see".

**F2.** `docs/work/254/results.md`, *Every run made*. The rule "A file with no verdict counts as not flagged" is stated, but not what it does to detection. All four Terraform lines speak of a finding the model is making: "this finding belongs under that one" (run 1 `t02/case-02.tf`, run 5 `t03/case-01.tf`) and "the finding belongs there instead" (run 2 `t20/case-02.tf`, run 5 `t29/case-02.tf`). Counted as flags, detection without the skill is 27, 27 and 28 in runs 1, 2 and 5, not 26, and the skill adds +0.10, +0.10 and +0.07, not +0.13. So these three figures without the skill aren't upper bounds either. The headline uses complete runs only and doesn't move.

*Failure scenario:* a reader takes the failed runs as showing a larger gain. *Fix:* one sentence saying so beside the rule.

## Read scope

| Source | Why read | Relied on (finding or verdict) |
|---|---|---|
| GitHub API, read-only: PR #262 (head, body, file list), issue #260 and the comments on both | To confirm that the handed set is the live one | No |

## Raise the bar (not blocking)

- A stricter detection count is in the logs: a breaking file flagged whose clean twin isn't. Without the skill it gives 41, 42 and 42 of 51 for Go and 24 of 30 in each complete Terraform run, so the skills would add +0.18, +0.16, +0.16 and +0.20. It would put a size on "could be more".
- `rescore.awk` also reads #249's and #80's logs. With subjects in the task, detection and naming are the same there in the recorded runs (+0.08, +0.03), which would support the sentence that those numbers don't compare.

## Gate

- [ ] `review.md` committed on the PR head
- [x] No open critical or important findings
- [x] Every document in the definition of done updated and matching the code
- [ ] Head still green after this commit: to check once it is committed. On `981ae42` the gate passes and five CI checks pass; `test-macos` was still queued, and the merge waits for it (`checks/`).

## Changelog

| Date | Change |
|---|---|
| 2026-12-26 | Review attempt 1 of PR #262 against #260. |
