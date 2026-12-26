# Spec: a window that tears itself down (#267)

Part 2 of [#24](https://github.com/ae-lexs/ai-software-factory/issues/24) (its D8). The problem, the decisions and the scope are in [the issue](https://github.com/ae-lexs/ai-software-factory/issues/267); how the unattended teardown is held to its own window is in [ADR-002](../../adr/ADR-002.md).

## Rules

| Rule | Why |
|---|---|
| Record, arm, deploy, record: in that order | At no moment does something exist that isn't on record with a teardown armed |
| The deadline is the start plus the limit, and a tick compares it with the clock | The job runs every 5 minutes and after a sleep; it never counts |
| Before a teardown, every live resource must be in the record, in one named project, with the settings and the checkout unchanged. Otherwise nothing is destroyed and the reason is told | A wrong refusal costs under a dollar an hour. A wrong teardown can't be undone |
| A window closes when the teardown passed and a separate read finds nothing | One teardown stopped after 23 of 38 resources |
| The records are written before the job removes itself | Unloading its own job ends the process |
| The job has its own copy of the binary, the config and the declaration, and a checkout of the deployed commit | A pull or a removed worktree must not disarm it |
| The settings are data, never run; private; and replaced by their names in every line printed | They name the cloud project |
| One `factory train` at a time for an environment, by a file lock | A tick during a deploy |

## Test plan

`internal/train/window_test.go` passes the time in and stands in for the repo's commands and the scheduler. `System`, which runs the real commands, has its own test: no shell, and the whole process group stopped at the limit. `launchctl` itself is only tested live, on macOS. Red: [`red-1.log`](red-1.log). Green, and the live run with the real timer: [`green-1.log`](green-1.log), [`live-1.log`](live-1.log).

## Definition of done

| Item | Artifact |
|---|---|
| 2 h 59 min 59 s does nothing, 3 h tears down, and so does the first tick after a sleep | tests; `live-1.log` |
| Each refusal destroys nothing and is named | tests; `live-1.log` |
| One event per attempt: success, failed, stopped | tests |
| One paid window reaches its limit and is torn down with no session | the verify report, after the merge |

**Threat class:** mistakes. **Rollback:** revert the merge. A window that is open keeps its own copies and is still torn down.
