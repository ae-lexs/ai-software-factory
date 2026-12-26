---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#254
created: 2026-12-26
attempt: 1
verdict: pass
safety: []
findings:
  - {id: F1, severity: nice-to-have, kind: claim-without-proof, status: open}
  - {id: F2, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: F3, severity: nice-to-have, kind: claim-without-proof, status: open}
  - {id: F4, severity: nice-to-have, kind: test-gap, status: open}
  - {id: F5, severity: nice-to-have, kind: claim-without-proof, status: open}
---

# Work item 254: review against the ticket

**Spec source:** issue #254. **Diff:** PR #258, `main...f29af75cfc18cda519a99c3c76d2a18efb45896f`.
**Reviewer:** fresh-context agent, 2026-12-26, given the handed set only (spec, PR body, diff, head tree, checks). **Attempt:** 1

**Verdict: pass.** Every "Done when" holds, and every figure in `results.md` and the PR body matches the run logs. The five findings are all nice-to-have: four on wording in the results, one on a comment that says more than its test does.

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | Problem, Done when, Decision, Scope and class are there. No separate test or measurement plan: items 2 to 4 of Done when state both. |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | Yes, two rows, both decided. |
| Definition of done: each item tagged and naming an artifact; Documents row present | Five checkable items that name their files; not tagged, and no Documents row. |

**Grade:** usable as is. One gap: the spec asks for "three runs each" and doesn't say what to do when a run fails (F3).

## Diff stat

36 files.

| Area | Files | Inside the predicted set? |
|---|---|---|
| `skills/{go,terraform}/evals/task.txt` | 2 | yes |
| `internal/skilleval` tests | 3 (`task_test.go` new) | yes |
| `skill-labels/{go,terraform}/result.txt` | 2 | yes |
| `docs/work/254` | 26 | yes, the record |
| `docs/work/249/results.md`, `docs/work/80/results.md` | 2, one pointer line each | yes ("the earlier numbers are replaced") |
| `factory.yaml` | 1, the pin | yes, required by the `pin-bump` check |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `478d84e` | `docs/work/254/red-1.log`: `TestGoCases` and `TestTerraformCases` fail on the old task files | yes; `00eb45e` (green) follows it |

The red log fails on the missing introducing sentence, not on a subject. I checked the subject case separately: the old list under the new sentence also fails, for both skills (below).

## Claims checked against the diff

| Claim | How checked | Result |
|---|---|---|
| With, without, difference and false flags, all 11 runs | Recomputed from each log's case lines | holds |
| By class, in the recorded runs (37/14, 17/13) | Recomputed; Terraform classes from `docs/work/80/cases.md` | holds |
| By kind of wrong answer, six complete runs | Recomputed | holds |
| Something reported on 43 or 44 of 51 and 27 of 30; 2 of 51 and 3 of 30 clean files flagged | Recomputed, the same in each complete run | holds |
| Files with "none" in every run: six Go, two Terraform, TF-FILE-1 but for one incomplete run | Recomputed over all 11 runs. TF-FILE-1's exception is run 5, `TF-FILE-2` | holds |
| Six files with no verdict, all without the skill: Go 2, Go 4, Terraform 1, 2, and 5 (two) | Read from the logs | holds; their description doesn't (F2) |
| With the skill: one miss (G-PHIL-3's handbook case), no false flag, in every run | Recomputed | holds |
| `skill-labels/go/result.txt` is run 5; `skill-labels/terraform/result.txt` is run 6 | Byte-equal to those `.result.txt` files, and to no other. Each is its skill's last run by its `time` line | holds |
| Every log agrees with its `.result.txt` | Case by case, 11 of 11 | holds |
| Tasks committed before run 1 | `00eb45e` at 07:18:43Z; the first result was written at 07:20:52Z. One fingerprint per skill across all its runs | holds |
| #249: +0.08, the same G-PHIL-3 miss, G-CTX-2 missed there; #80: +0.03; four of the six Go files and TF-OUT-2 were the gains there | `docs/work/249/results.md`, `docs/work/80/results.md` | holds |
| Single-rule families: TF-IAM-1, TF-VER-1, TF-LOCAL-1, TF-ROOT-1, TF-EXPR-1 | Counted in `task.txt` | holds |
| `skill-eval check` passes | Run in the container: "every skill passes", exit 0 | holds |
| No contract or guide describes what the task lists | Searched the head's Markdown, Go, YAML and shell files; only `docs/work` records do | holds |

**The test, mutated** (`go test ./internal/skilleval` on copies of the head; unchanged, it passes):

| Change | Result |
|---|---|
| Old list with subjects, under the new sentence (both skills) | fails, both |
| One subject put back (TF-OUT-2) | fails |
| A rule removed; a rule listed twice | fails, each |
| A rule named by ID before the list | fails |
| Subjects in prose before the list, with no ID | **passes** (F4) |
| `idsOnly` with its check before the list off, its line check loosened to a prefix, or its duplicate check off | `TestIDsOnly` fails, each |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | IDs only, one a line; the introducing sentence says so | both `task.txt` files: "The rules, by their IDs only:", then 37 and 30 IDs | yes |
| 2 | The case tests refuse any other rule line, and require every ID, for both skills | `gocases_test.go`, `terraformcases_test.go` call `idsOnly`; mutations above | yes |
| 3 | Red, then green | `red-1.log`, `green-1.log`, the two commits | yes |
| 4 | Three runs each on `claude-opus-5-6`, both arms, last one recorded, each reported, earlier numbers replaced | 5 and 6 runs, three complete each; all reported | yes |
| 5 | Skills, cases and labels unchanged | The diff's only files under `skills/` are the two `task.txt`; no `labels.txt`, `SKILL.md` or case is in it | yes |
| D | Documents: none named | #249's and #80's results point here | yes |

**The extra runs are sound.** Going on until three runs are complete follows from `skill-eval` failing a run with a missing verdict. All 11 runs are reported, and the document admits that the rule came after the first failure. The failed runs give +0.73 and +0.69 for Go and +0.53, +0.47 and +0.60 for Terraform, against +0.73 to +0.80 and +0.47 to +0.53 for the complete ones, so the choice didn't flatter the skills. F3 covers what the description leaves out.

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types |
| L2 A PR claim without a link to its source | no | claims link files, commits or PRs; the local runs say they have no link |
| L3 Reading outside the handed set | listed, not relied on | Read scope |
| L4 Go that breaks a rule of the Go skill | no | `task_test.go`: independent table test, no time, no concurrency, errors with context |
| L5 Terraform that breaks a rule of the Terraform skill | no | no Terraform in the diff |

## Findings

No critical or important findings. Threat class `mistakes`; none is a safety finding: none can lose data, leak a secret, change anything destructively or get around a guard.

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | nice-to-have | claim-without-proof | The main reading is an inference stated as a fact | below | open; new in this PR |
| F2 | nice-to-have | docs-code-mismatch | The cause given for the four Terraform failures fits two of them, and the quote stops before the line's trigger | below | open; new in this PR |
| F3 | nice-to-have | claim-without-proof | The account of the extra runs leaves out what "the cap of eight" is, and that failing is tied to what is measured | below | open; new in this PR |
| F4 | nice-to-have | test-gap | `idsOnly` lets a subject in prose through, though its comment says it refuses one | below | open; `main` has the gap too |
| F5 | nice-to-have | claim-without-proof | "Nearly all" false flags are on breaking files: true for Go, not for Terraform | below | open; new in this PR |

**F1.** Instances:
- `docs/work/254/results.md`, the heading "Most of this is knowing the IDs, not finding more faults".
- The same section's "With IDs only, the arm without the skill can't name what it finds". It named 9 to 13 of 51 and 14 to 16 of 30.
- The same section's "The true figure is probably between the two", with no reason given.
- The PR body, *How to read it*: "most of the difference is knowing the IDs, not finding more faults", without the caveat.

The section itself says "Whether it saw the right fault isn't measured". The logs make the reading likely: the arm without the skill flags 43 or 44 breaking files but only 2 of their 51 clean twins. They don't prove it. What they do show is a smaller figure: in the complete runs, only 6 or 7 of the 37 to 41 extra Go catches, and 3 of the 14 to 16 extra Terraform ones, are on files where the other arm reported nothing. *Failure scenario:* someone quotes the PR body as a measured result that the skills hardly help find faults. *Fix:* say "probably", and give those counts.

**F2.** `docs/work/254/results.md`, *Every run made*: "The four Terraform answers fail because the model says, in a line with the word "finding", that it is guessing the rule from its ID".
- Two lines do say so: run 2 `t20/case-02.tf` and run 5 `t29/case-02.tf` ("I'm inferring from the name").
- Two don't: run 1 `t02/case-02.tf` ("If your rule about `count` ... has a different ID, this finding belongs under that one") and run 5 `t03/case-01.tf` (the same form, on secrets in state). They only say the finding may belong under another ID.
- The quote, from run 2, ends before "If that rule is actually TF-DEP-2 in your list, the finding belongs there instead." That sentence holds the word that fails the line, so the quote as printed doesn't show the cause.

*Failure scenario:* someone who changes the answer format to stop these failures works from the wrong trigger. *Fix:* "is unsure which ID fits", and the quote's last sentence.

**F3.** `docs/work/254/results.md`, *Every run made*:
- "the cap of eight" appears once and is never explained: eight runs of each skill, or in all?
- "It looks only at whether every file has a verdict, not at the score" is true of the rule, but the two aren't independent. All four Terraform failures come from doubt about the ID, which is what the arm without the skill is scored on. So complete runs lean towards those where it was surer. The effect here is small: a mean of 15 catches without the skill in the complete runs, 14 in the failed ones, where a file with no verdict counts as a miss.
- When the rule was set, and that the cap came later, rest on the author's word; no log or commit shows it. The PR body gives the failed runs but not that the rule came after a failure.

*Failure scenario:* a later eval copies the rule as neutral, in a case where failures are common enough to move the number. *Fix:* define the cap, and add one sentence on the link.

**F4.** `internal/skilleval/task_test.go`, the comment on `idsOnly`: it "refuses a task that says anything of a rule but its ID". Before the list, it refuses only an ID. I added "Among them: wrapping with %w, closing twice, handing out internal slices, the size of an interface." to Go's task and a like sentence to Terraform's, and `TestGoCases` and `TestTerraformCases` passed. Done when 2 asks only about rule lines, and the PR body describes the check correctly, so no promise is broken. `main` accepts the same sentence, and subjects in the list too, so this PR makes `main` stricter. *Failure scenario:* an agent adds a helpful sentence to the introduction, the tests pass, and the arm without the skill gets hints again. The fingerprint does force a new run, but nothing says why its number moved. *Fix:* narrow the comment, or compare the text before the list with a fixed one.

**F5.** `docs/work/254/results.md`: "nearly all its "false flags" are a wrong ID on a file that does break a rule". For Go it is 34 of 36, 31 of 33 and 31 of 33. For Terraform it is 12 of 15, 11 of 14 and 13 of 16, about four in five. The sentence covers both. *Failure scenario:* a reader takes Terraform's −16 as almost all naming, when 3 are flags on clean files, two of them the contested files of #80 (`t08`, `t24`). *Fix:* give the two shares.

## Read scope

| Source | Why read | Relied on (finding or verdict) |
|---|---|---|
| GitHub API, read-only: issue #254, PR #258 and its commits, the comparison of `main` with the head | To confirm that the handed spec, PR body and file list are the live ones, and for commit times | No finding rests on it. The commit times support the "committed before run 1" row. |

## Raise the bar (not blocking)

- Report detection beside the exact ID: a flag on a breaking file whose clean twin isn't flagged. The logs already hold it, and it is nearer to what a skill adds to finding faults.
- `skill-eval` fails an answer that has a valid `FINDING:` line when another line holds the word "finding". It cost 5 of 11 runs here and 3 in #80. That is on `main` and outside this item.
- `docs/work/150/results.md` also reports numbers from a task with subjects, and links `skill-labels/go/result.txt` as its run 2. It has no pointer to the later results; the link was already out of date before this PR.

## Gate

- [ ] `review.md` committed on the PR head
- [x] No open critical or important findings
- [x] Every document in the definition of done updated and matching the code
- [ ] Head still green after this commit: to check once it is committed. On `f29af75` the six CI checks, the gate and the native macOS run pass (`checks/`).

## Changelog

| Date | Change |
|---|---|
| 2026-12-26 | Review attempt 1 of PR #258 against #254. |
