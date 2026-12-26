# Spec: `factory train pending` (#266)

Part 1 of [#24](https://github.com/ae-lexs/ai-software-factory/issues/24) (its D8). The problem, the decisions and the scope are in [the issue](https://github.com/ae-lexs/ai-software-factory/issues/266).

## What it is

- **`internal/train`**, one new package, behind `scripts/train.sh`. It reads and never writes a record. It does fetch `origin/main` in the repo's clone.
- **`deploys.yaml`** declares each repo's environment and the paths a deploy takes its code from. The issue first said a block in `factory.yaml`. `manifest.sh` refuses a `factory.yaml` that names a repo outside its `repos:` entry (#123), and that guard stays as it is, so the declaration has its own file.
- **Two artifact types**, `environment` and `baseline`: a schema and a template each. The environment manifest names its deploy events file, so the local config needs no new key. An older binary refuses a config key it doesn't know, and the deletion guard reads that config.
- **`live_check`** (`owed`, `done`) in the manifest schema.

## Rules

| Rule | Why |
|---|---|
| The list starts at the successful deploy that finished last, by time, not by row | A failed or stopped deploy puts nothing new in the environment |
| One bad row refuses the whole events file | It could be the last deploy |
| `window` and `next_window` must be there, and may be null | A key left out is not "none open" |
| A list that can't be told is named on stderr and gives exit 3; it never prints as an empty one. The other list is still printed | "Nothing waits" and "can't tell" must not look alike |
| The deployed commit must be on `main` | Otherwise the difference means nothing |
| The path match is literal and from the repo's top, with no `GIT_*` variable of the caller's | The same reading in every session |

## Test plan

`internal/train/train_test.go` runs the command against real git repositories and files: the lists, the start point, fourteen refusals, an unreadable manifest, the declaration. `scripts/tests/artifact-check.test.sh` renders both templates and checks them against their schemas. Red: [`red-1.log`](red-1.log), with 20 behaviours removed one at a time. Green and the live run: [`green-1.log`](green-1.log).

## Definition of done

| Item | Artifact |
|---|---|
| The two types, `deploys.yaml`, `live_check` | `schemas/`, `templates/`, `standards/artifacts.md` |
| `factory train pending` | its tests |
| The pilot's list equals a count by hand | `green-1.log`; again after the merge, on its real records |

**Threat class:** mistakes. **Rollback:** revert the merge; nothing else reads these files.
