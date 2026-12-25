# #150: how many planted mistakes a reviewer catches, with and without the Go skill

37 judgment rules, one pair of files each: one file breaks the rule, one breaks none. Each file is a fresh `claude -p` with no tools, behind `skill-eval`'s wall. A catch is the exact rule ID.

| Run | Model | Skill | Recall | False flags | Log |
|---|---|---|---|---|---|
| **2** | `claude-opus-5-6` | **with** | **1.00** (37 of 37) | **0** | [log](run-2-opus-with.log), and `skill-labels/go/result.txt` |
| 2 | `claude-opus-5-6` | without | 1.00 (37 of 37) | 0 | [log](run-2-opus-without.log) |
| 2 | `claude-haiku-5-5` | with | 0.89 (33 of 37) | 4 | [log](run-2-haiku-with.log) |
| 2 | `claude-haiku-5-5` | without | 0.73 (27 of 37) | 6 | [log](run-2-haiku-without.log) |
| 1 | `claude-opus-5-6` | with | 1.00 | 1 | [log](run-1-with.log) |
| 1 | `claude-opus-5-6` | without | 1.00 | 1 | [log](run-1-without.log) |

## What this shows

- **The target is met** with the skill on `claude-opus-5-6`: at least 0.9, at most 1 false flag.
- **The skill makes no difference for that model here.** It scores the maximum without the skill too, so these cases can't show a gain for it.
- **On the smaller model the skill scores higher**, 6 more catches and 2 fewer false flags. With the skill it still misses the bar. It is one run of each, so the size of the gap isn't established. This model was added after run 1 showed the ceiling.

## Why it is easier than a real review

- The task lists every rule's ID and subject, with and without the skill, so that the answers can be judged by ID.
- It says that a file breaks one rule or none.
- Each file is short and holds one mistake. #244's pass read whole packages.
- The author of the cases is a model of the same family as the reviewers.

## Cases changed after a run

One pair, `_G-CONC-1`, between run 1 and run 2. Both arms of run 1 flagged its `none` file as `G-CONC-2`, and they had a point: `Record` wrote the newest state from unordered goroutines, so an older state could land last. Both files now write one file an entry. The labels didn't change, and no other case did.
