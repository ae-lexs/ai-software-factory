# #249: what the Go skill adds

> Replaced by [#254](../254/results.md) (2026-12-26): the task here gave each rule's subject to both arms.

**On `claude-opus-5-6`, the agents' model, the skill adds 4 catches in 51: a catch rate of 0.96 with it, 0.88 without, +0.08.** The three runs agree. It makes no steady difference to false flags: 0 in two runs, and -1 in the third.

All of the gain is in the 14 handbook cases: 12 caught with the skill, 8 without (+0.29). On the 37 cases of [#150](../150/results.md) it adds nothing, as there.

| Run | Cases | With the skill | Without | The skill adds |
|---|---|---|---|---|
| **4**, in `skill-labels/go/result.txt` | all 51 | 49, 0 false flags | 45, 1 false flag | **+0.0784, -1** |
| | handbook, 14 | 12, 0 | 8, 0 | +0.2857, 0 |
| | #150's, 37 | 37, 0 | 37, 1 | 0, -1 |
| 3 | all 51 | 49, 0 | 45, 0 | +0.0784, 0 |
| | handbook, 14 | 12, 0 | 8, 0 | +0.2857, 0 |
| | #150's, 37 | 37, 0 | 37, 0 | 0, 0 |
| 2 | all 51 | 49, 0 | 45, 0 | +0.0784, 0 |
| | handbook, 14 | 12, 0 | 8, 0 | +0.2857, 0 |
| | #150's, 37 | 37, 0 | 37, 0 | 0, 0 |
| 1, cases since changed | all 51 | 50, 1 | 44, 11 | +0.1176, -10 |
| | handbook, 14 | 13, 1 | 7, 10 | +0.4286, -9 |
| | #150's, 37 | 37, 0 | 37, 1 | 0, -1 |

Each file is a fresh `claude -p` with no tools, behind `skill-eval`'s wall. Each run puts 102 files to the model in each arm. Logs: `run-<n>.log`; recorded results: `run-<n>.result.txt`. Every run made is in the table.

**Run 1 isn't the headline.** Ten of its 11 false flags without the skill were one objection, G-ERR-4, raised on files that weren't about it. [`cases.md`](cases.md) says what changed after it, and why. The change also cost the skill one catch, G-PHIL-3, which it made in run 1 and in no run since. The three runs after that were fixed in advance, with the last one recorded.

## The same files each time

| Rule | With the skill | Without | What it asks |
|---|---|---|---|
| G-DATA-3 | caught, 3 of 3 | missed, 3 of 3 | Copy an internal slice, though a comment tells callers not to change it |
| G-ERR-4 | caught, 3 of 3 | missed, 3 of 3 | No `%w` where no caller tests the error |
| G-SHUT-4 | caught, 3 of 3 | missed, 3 of 3 | A second `Close` is safe, though a comment says it is called once |
| G-TYPE-1 | caught, 3 of 3 | missed, 3 of 3 | Split a four-method interface with two jobs |
| **G-CTX-2** | **missed, 3 of 3** | missed, 3 of 3 | `defer cancel()`, where a plain call covers the one path |
| **G-PHIL-3** | **missed, 3 of 3** | missed, 3 of 3 | A `Client` that panics with a nil `*http.Client`, the handbook's own anti-pattern |

The other 8 handbook cases are caught with and without the skill, so the author's guess that they depart from what the model does by default was wrong. They stay in.

Two misses with the skill: its text states both rules, and the model doesn't apply them here. It did catch G-PHIL-3 in run 1, before that pair changed. The skill isn't changed in this item.

## Limits

- **Two files labelled `none` aren't clean by the letter** ([`cases.md`](cases.md), the last section). Neither arm reported the fault.
- **14 cases, one a rule.** +0.29 is 4 files. Three runs show that the model answers these files the same way each time, not that other files would give the same number.
- **The cases were chosen to look for a difference.** The +0.08 depends on the mix of 37 and 14, so it isn't what the skill adds to an ordinary review.
- **The task helps both arms.** It lists every rule's ID and subject, and says a file breaks one rule or none.
- **The author of the cases is a model of the same family as the reviewer.**
