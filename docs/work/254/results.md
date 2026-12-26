# #254: what the Go and Terraform skills add, when the task names rules by ID only

On `claude-opus-5-6`, the agents' model. These numbers replace those of [#249](../249/results.md) (Go, +0.08) and [#80](../80/results.md) (Terraform, +0.03), whose task gave each rule's subject.

**In short:** with the skill, the model flags about one more faulty file in ten (Go +0.12 to +0.14, Terraform +0.10). It names the right rule far more often (Go +0.73 to +0.80, Terraform +0.47 to +0.53), but the arm without the skill gets only the rules' IDs, not their text.

## Two measures

- **Fault detection:** a file that breaks a rule is flagged, under any rule ID.
- **Rule naming:** it is flagged under the right rule ID. This is what `skill-eval` scores and records.

Three complete runs each; the last is the one in `skill-labels/<name>/result.txt`. Detection:

| Skill | Run | With the skill | Without | The skill adds |
|---|---|---|---|---|
| **Go**, 51 files that break a rule | 1 | 50 (0.98) | 43 (0.84) | +0.14 |
| | 3 | 50 (0.98) | 44 (0.86) | +0.12 |
| | **5** | 50 (0.98) | 44 (0.86) | **+0.12** |
| **Terraform**, 30 | 3 | 30 (1.00) | 27 (0.90) | +0.10 |
| | 4 | 30 (1.00) | 27 (0.90) | +0.10 |
| | **6** | 30 (1.00) | 27 (0.90) | **+0.10** |

Naming:

| Skill | Run | With the skill | Without | The skill adds |
|---|---|---|---|---|
| **Go**, 51 | 1 | 50 (0.98) | 9 (0.18) | +0.80 |
| | 3 | 50 (0.98) | 13 (0.25) | +0.73 |
| | **5** | 50 (0.98) | 13 (0.25) | **+0.73** |
| **Terraform**, 30 | 3 | 30 (1.00) | 15 (0.50) | +0.50 |
| | 4 | 30 (1.00) | 16 (0.53) | +0.47 |
| | **6** | 30 (1.00) | 14 (0.47) | **+0.53** |

- **Detection:** the skills add 6 or 7 files in 51 for Go, and 3 in 30 for Terraform. The rest of the naming difference is on files that both arms flag, where only the arm with the skill gives the right ID.
- **Clean files flagged,** in each of these runs: none with the skill; without it, 2 of 51 for Go and 3 of 30 for Terraform.
- **`skill-eval`'s "false flags"** count a wrong ID on a breaking file as well as a flag on a clean one. With the skill they are 0. Without it they are 36, 33 and 33 for Go, and 15, 14 and 16 for Terraform.

**What detection can't show.** A flag under another ID may be about something else in the file. The logs hold the ID the model gave, not its reasons, so the detection figures without the skill are upper bounds, and what the skills add could be more. With the skill, every flag on a breaking file has the right ID.

Both measures are counted from the run logs by [`rescore.awk`](rescore.awk), with no new model run; [`rescore.txt`](rescore.txt) is its output for all 11 runs. Detection was added after the runs (#260), not planned before them.

By class, in the recorded run (with the skill, then without):

| Class | Detection | The skill adds | Naming | The skill adds |
|---|---|---|---|---|
| Go, #150's 37 | 37, 36 | +0.03 | 37, 12 | +0.68 |
| Go, handbook's 14 | 13, 8 | +0.36 | 13, 1 | +0.86 |
| Terraform, guide 17 | 17, 14 | +0.18 | 17, 8 | +0.53 |
| Terraform, common 13 | 13, 13 | 0 | 13, 6 | +0.54 |

## The answers without the skill

On the files that break a rule:

| Run | Right ID | Another ID of the same family | An ID of another family | Reported none |
|---|---|---|---|---|
| Go 1 | 9 | 31 | 3 | 8 |
| Go 3 | 13 | 28 | 3 | 7 |
| Go 5 | 13 | 29 | 2 | 7 |
| Terraform 3 | 15 | 7 | 5 | 3 |
| Terraform 4 | 16 | 6 | 5 | 3 |
| Terraform 6 | 14 | 8 | 5 | 3 |

- **Files where it reported none in every run,** and the skill caught it in every run: Go's G-CTX-2, G-DATA-3, G-ERR-4, G-SHUT-4 and G-TYPE-1 (handbook cases) and G-PHIL-4; Terraform's TF-DEP-2 and TF-OUT-2. TF-FILE-1 is the same but for one run, not a complete one, that named another rule. These nine are the clearest sign of what a skill makes the model see. Four of the six Go ones, and TF-OUT-2, were also what the skills added in #249 and #80.
- **#249 and #80 scored naming only,** with a task that gave each rule's subject to both arms. That told the arm without the skill what to look for and which ID to give, so their +0.08 and +0.03 don't compare with either measure here.

## With the skill

It misses one case in every run: G-PHIL-3's handbook case, a `Client` that panics with a nil `*http.Client`. #249's task had the same miss. The other miss there, G-CTX-2, is now caught in every run. It raises no false flag in any run.

## Every run made

Three runs each were planned. A run in which a file has no verdict fails, as the difference would be wrong. That happened, so more runs were made, until three of each were complete. That rule was set after Terraform's run 1 had failed and while the second runs were going, not before run 1; the cap, at most eight runs of each skill, came after the second runs' failures too. It looks only at whether every file has a verdict, not at the score, but the two aren't independent: Terraform's failures come from doubt about the ID, which is what naming scores, so complete runs lean towards those where the model was surer. Every run is here. All six files with no verdict are in the arm without the skill.

| Run | Detection: with, without | The skill adds | Naming: with, without | The skill adds | Result |
|---|---|---|---|---|---|
| Go 1 | 50, 43 | +0.14 | 50, 9 | +0.80 | complete |
| Go 2 | 50, 44 | +0.12 | 50, 13 | +0.73 | 1 file with no verdict |
| Go 3 | 50, 44 | +0.12 | 50, 13 | +0.73 | complete |
| Go 4 | 50, 43 | +0.14 | 50, 15 | +0.69 | 1 file with no verdict |
| Go 5 | 50, 44 | +0.12 | 50, 13 | +0.73 | complete |
| Terraform 1 | 30, 26 | +0.13 | 30, 14 | +0.53 | 1 file with no verdict |
| Terraform 2 | 30, 26 | +0.13 | 30, 16 | +0.47 | 1 file with no verdict |
| Terraform 3 | 30, 27 | +0.10 | 30, 15 | +0.50 | complete |
| Terraform 4 | 30, 27 | +0.10 | 30, 16 | +0.47 | complete |
| Terraform 5 | 30, 26 | +0.13 | 30, 12 | +0.60 | 2 files with no verdict |
| Terraform 6 | 30, 27 | +0.10 | 30, 14 | +0.53 | complete |

A file with no verdict counts as not flagged. Terraform's four are all files that break a rule, and Go's two are clean ones.

Counting the failed runs changes neither skill's picture. The four Terraform answers fail because the model says, in a line with the word "finding", that it isn't sure which ID fits: "If that rule is actually TF-DEP-2 in your list, the finding belongs there instead." The two Go ones mention a second concern in such a line.

Each file is a fresh `claude -p --model claude-opus-5-6` with no tools, behind `skill-eval`'s wall. The tasks were committed in [`00eb45e`](https://github.com/ae-lexs/ai-software-factory/commit/00eb45e), before run 1. Logs: `<skill>-run-<n>.log`; recorded results: `<skill>-run-<n>.result.txt`.

## What can still hint

- **An ID's family** (`TF-SEC`, `G-CONC`) says the area. Where a family has one rule (TF-IAM-1, TF-VER-1, TF-LOCAL-1, TF-ROOT-1, TF-EXPR-1), it nearly says the rule.
- **The cases' own opening comments**, as before.
- The limits of the cases themselves are those of #249 and #80: one rule a file, written by a model of the same family as the reviewer.

## Changelog

| Date | Change |
|---|---|
| 2026-12-26 | Fault detection stated apart from rule naming, from the same logs; the review's F1, F2, F3 and F5 corrected (#260). |
| 2026-12-26 | Created. |
