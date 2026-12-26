# #254: what the Go and Terraform skills add, when the task names rules by ID only

On `claude-opus-5-6`, the agents' model. These numbers replace those of [#249](../249/results.md) (Go, +0.08) and [#80](../80/results.md) (Terraform, +0.03), whose task gave each rule's subject.

| Skill | Run | With the skill | Without | The skill adds |
|---|---|---|---|---|
| **Go**, 51 cases | 1 | 50 (0.98), 0 false flags | 9 (0.18), 36 | +0.80, -36 |
| | 3 | 50 (0.98), 0 | 13 (0.25), 33 | +0.73, -33 |
| | **5**, in `skill-labels/go/result.txt` | 50 (0.98), 0 | 13 (0.25), 33 | **+0.73, -33** |
| **Terraform**, 30 cases | 3 | 30 (1.00), 0 | 15 (0.50), 15 | +0.50, -15 |
| | 4 | 30 (1.00), 0 | 16 (0.53), 14 | +0.47, -14 |
| | **6**, in `skill-labels/terraform/result.txt` | 30 (1.00), 0 | 14 (0.47), 16 | **+0.53, -16** |

By class, in the recorded run:

| Class | With the skill | Without | The skill adds |
|---|---|---|---|
| Go, #150's 37 | 37, 0 | 12, 26 | +0.68, -26 |
| Go, handbook's 14 | 13, 0 | 1, 7 | +0.86, -7 |
| Terraform, guide 17 | 17, 0 | 8, 6 | +0.53, -6 |
| Terraform, common 13 | 13, 0 | 6, 10 | +0.54, -10 |

## Most of this is knowing the IDs, not finding more faults

A catch is the exact ID. The arm without the skill has never seen the rules, so it can see a fault and still have to guess which ID it is. Its answers on the files that break a rule:

| Run | Right ID | Another ID of the same family | An ID of another family | Reported none |
|---|---|---|---|---|
| Go 1 | 9 | 31 | 3 | 8 |
| Go 3 | 13 | 28 | 3 | 7 |
| Go 5 | 13 | 29 | 2 | 7 |
| Terraform 3 | 15 | 7 | 5 | 3 |
| Terraform 4 | 16 | 6 | 5 | 3 |
| Terraform 6 | 14 | 8 | 5 | 3 |

- **It reported something** on 43 or 44 of Go's 51 breaking files and on 27 of Terraform's 30, and on only 2 of 51 and 3 of 30 clean files. So nearly all its "false flags" are a wrong ID on a file that does break a rule. Whether it saw the right fault isn't measured: only the ID is judged.
- **Files where it reported none in every run,** and the skill caught it in every run: Go's G-CTX-2, G-DATA-3, G-ERR-4, G-SHUT-4 and G-TYPE-1 (handbook cases) and G-PHIL-4; Terraform's TF-DEP-2 and TF-OUT-2. TF-FILE-1 is the same but for one run, not a complete one, that named another rule. These nine are the clearest sign of what a skill makes the model see. Four of the six Go ones, and TF-OUT-2, were also what the skills added in #249 and #80.
- So neither task measures what a skill adds to finding faults. With subjects, the task gives away what to look for, which makes the difference small. With IDs only, the arm without the skill can't name what it finds, which makes it large. The true figure is probably between the two.

## With the skill

It misses one case in every run: G-PHIL-3's handbook case, a `Client` that panics with a nil `*http.Client`. #249's task had the same miss. The other miss there, G-CTX-2, is now caught in every run. It raises no false flag in any run.

## Every run made

Three runs each were planned. A run in which a file has no verdict fails, as the difference would be wrong. That happened, so more runs were made, until three of each were complete. That rule was set after Terraform's run 1 had failed and while the second runs were going, not before run 1; the cap of eight came after the second runs' failures too. It looks only at whether every file has a verdict, not at the score, and every run is here. All six files with no verdict are in the arm without the skill.

| Run | With | Without | Difference | Result |
|---|---|---|---|---|
| Go 1 | 50 | 9 | +0.80 | complete |
| Go 2 | 50 | 13 | +0.73 | 1 file with no verdict |
| Go 3 | 50 | 13 | +0.73 | complete |
| Go 4 | 50 | 15 | +0.69 | 1 file with no verdict |
| Go 5 | 50 | 13 | +0.73 | complete |
| Terraform 1 | 30 | 14 | +0.53 | 1 file with no verdict |
| Terraform 2 | 30 | 16 | +0.47 | 1 file with no verdict |
| Terraform 3 | 30 | 15 | +0.50 | complete |
| Terraform 4 | 30 | 16 | +0.47 | complete |
| Terraform 5 | 30 | 12 | +0.60 | 2 files with no verdict |
| Terraform 6 | 30 | 14 | +0.53 | complete |

Counting the failed runs changes neither skill's picture. The four Terraform answers fail because the model says, in a line with the word "finding", that it is guessing the rule from its ID: "You gave only the rule IDs, not their text. I'm inferring from the name that TF-DEP-1 is the rule preferring references over explicit `depends_on`." The two Go ones mention a second concern in such a line.

Each file is a fresh `claude -p --model claude-opus-5-6` with no tools, behind `skill-eval`'s wall. The tasks were committed in [`00eb45e`](https://github.com/ae-lexs/ai-software-factory/commit/00eb45e), before run 1. Logs: `<skill>-run-<n>.log`; recorded results: `<skill>-run-<n>.result.txt`.

## What can still hint

- **An ID's family** (`TF-SEC`, `G-CONC`) says the area. Where a family has one rule (TF-IAM-1, TF-VER-1, TF-LOCAL-1, TF-ROOT-1, TF-EXPR-1), it nearly says the rule.
- **The cases' own opening comments**, as before.
- The limits of the cases themselves are those of #249 and #80: one rule a file, written by a model of the same family as the reviewer.

## Changelog

| Date | Change |
|---|---|
| 2026-12-26 | Created. |
