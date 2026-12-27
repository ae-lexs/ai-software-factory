# Spec: a window that tears itself down (#267)

Part 2 of [#24](https://github.com/ae-lexs/ai-software-factory/issues/24) (its D8). The problem, the decisions and the scope are in [the issue](https://github.com/ae-lexs/ai-software-factory/issues/267); how the unattended teardown is held to its own window is in [ADR-002](../../adr/ADR-002.md).

## Rules

| Rule | Why |
|---|---|
| Record, arm, deploy, record: in that order | At no moment does something exist that isn't on record with a teardown armed |
| The deadline is the start plus the limit, and a tick compares it with the clock | The job runs every 5 minutes and after a sleep; it never counts |
| Every resource a window creates carries the window's label from its creation, and the live list says which window made each | A record can be wrong, or filled late; the label says who made it (Alexis, 2026-12-27) |
| Only what carries the label is added to the record, by `open`, `record` or a tick after a dead session | Hours after a deploy, what is live may be somebody else's |
| The timer is armed with one window's id; the open window is the one in the environment's own copy, and a manifest that differs from it is refused by every command | A manifest put back to an earlier text has the same names and an earlier deadline |
| Before a teardown, every live resource must be in the record, carry the window's label, be in one named project, with the settings and the checkout unchanged. Otherwise nothing is destroyed and the reason is told | A wrong refusal costs under a dollar an hour. A wrong teardown can't be undone |
| A window closes when the teardown passed, nothing is live on a new read, and nothing billable is left; each list must name the project | One teardown stopped after 23 of 38 resources; an exit code or an empty answer isn't proof |
| No window on record: the job goes only when nothing is live | A manifest put back to an older text looks the same as a closed window |
| A command whose session died is stopped before anything reads what is live, and a deploy cut that way is recorded | A window closed while its deploy ran on would leave it with no teardown |
| Whatever fails in a tick is told, from one place; `status` shows it past the limit | Nobody reads the job's log |
| The records are written before the job removes itself | Unloading its own job ends the process |
| The job has its own copy of the binary, the config and the declaration, and its own clone of the target repo | A pull, or a clone moved or removed, must not disarm it |
| The settings are data, never run; private; and a value of four characters or more is replaced by its key in what is printed and recorded | They name the cloud project |
| One `factory train` at a time for an environment, by a file lock | A tick during a deploy |

## Test plan

`internal/train/window_test.go` passes the time in and stands in for the repo's commands and the scheduler. `System`, which runs the real commands, has its own test: no shell, the whole process group stopped at the limit, and a command whose starter is gone stopped by `Stop`. `launchctl` itself is only tested live, on macOS. Attempt 1: [`red-1.log`](red-1.log), [`green-1.log`](green-1.log), [`live-1.log`](live-1.log). Attempt 2, after [review 1](review-1.md): [`red-2.log`](red-2.log), [`green-2.log`](green-2.log), and the live run with the real timer again, [`live-2.log`](live-2.log). Attempt 3, provenance, after [review 2](review-2.md): [`red-3.log`](red-3.log), [`green-3.log`](green-3.log), [`live-3.log`](live-3.log).

## Definition of done

| Item | Artifact |
|---|---|
| 2 h 59 min 59 s does nothing, 3 h tears down, and so does the first tick after a sleep | tests; `live-1.log` |
| Each refusal destroys nothing and is named | tests; `live-1.log` |
| One event per attempt: success, failed, stopped | tests |
| One paid window reaches its limit and is torn down with no session | the verify report, after the merge |

## Answers to review 1

| # | Answer |
|---|---|
| F1 | Fixed. A command's process group is on file under a lock it holds; whoever takes the train's lock next stops it first (`Stop`, `settle`) |
| F2 | Fixed. A tick with no window reads `live` and `remaining`, and disarms only when both are empty. A copy of the open window is kept to put back |
| F3 | Fixed. `live` is read again after the teardown; `remaining` must name the project like the other two. The pilot's script needs one line for it (realtime-messaging-platform#159) |
| F4 | Fixed. The deploy's start is noted before it runs; the next tick writes the event and records what is live |
| F5 | Fixed. One place tells of every failed tick, the pin check too; a notification that fails is logged; `status` exits 3 past the limit with the last refusal, and when the job's files are gone |
| F6 | Fixed. Values are replaced once in each list, in every error and in riders' data. `--help` says what `logs/` may hold |
| F7 | Fixed. The checkout is a clone of its own |
| N1 | The first two, the two limits and the signalled outcome have tests now. Not tested: a missing owner, the manifest's read-back, `up_minutes` past `limit_minutes`, and `launchctl` itself |
| N2 | Fixed: each refusal ends with the next step |
| N3, N4 | Fixed: a tick that meets the lock leaves quietly, and every git command has a limit |
| N5 | Fixed, all five |
| N6 | Fixed. The `bootout: signal: killed` line came from the first build; `Disarm` asks again whether the job is still there |
| N7 | Reasons added |

## Attempt 3: provenance only

Alexis allowed a third attempt [limited to provenance](https://github.com/ae-lexs/ai-software-factory/issues/267#issuecomment-8108432816), and decided how a kind that can't carry a label is [proven](https://github.com/ae-lexs/ai-software-factory/issues/267#issuecomment-8108701685).

| Review 2 | Answer |
|---|---|
| P1 | Fixed. The live list says which window made each resource. What isn't this window's is never added to the record, at any time, and never destroyed; it is named and told |
| P2 | Fixed. The timer has its window's id. The manifest is compared with the window's own copy before anything else, by every command. With no window in the manifest, the settings are compared too |
| P5 | Fixed by the same comparison: `status` refuses a manifest that doesn't show the open window |
| P6 | Fixed in the pull request's body |
| P3, P4, P7, P8, N1, N2 | Open, outside this attempt's limit. ADR-002 now states P3 and P4. P8's first gap that matters here, the settings and the checkout on `record` and after a dead session, is held by the label: neither can add what the window didn't make |

**Threat class:** mistakes. **Rollback:** revert the merge. A window that is open keeps its own copies and is still torn down.
