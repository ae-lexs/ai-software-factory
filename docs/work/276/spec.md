---
type: spec
schema_version: 1
work_item: ae-lexs/ai-software-factory#276
created: 2026-12-27
---

# Spec: the teardown by hand reads the lists as the commands print them (factory#276)

The issue body, with one addition from the brief of 2026-12-27: each step is checked against the current scripts and the pilot's dev project.

## Problem

The note on repairing a damaged window file by hand (`docs/ADOPTING.md` §9, #274) has two wrong steps under *Tearing down by hand*. Both were found by [review 2](https://github.com/ae-lexs/ai-software-factory/blob/c646d16/docs/work/274/review.md), and neither destroys anything.

- **N1.** The `live` and `remaining` commands always print a `project` line, also when nothing is there, and `factory train` refuses a list without one. The note says to stop when a line doesn't end in the window's label, so it stops every correct teardown. It also asks for an empty output afterwards, which can't happen after a good teardown.
- **N2.** The note says "Nothing live: go to 4", which closes the records without reading `remaining`. After a half-finished teardown something billable can stay with no record.

**Found while checking the pilot:** its `main` has neither list command (`scripts/env-inventory.sh` is in an unmerged pull request, ae-lexs/realtime-messaging-platform#160). Its real windows are opened with `make deploy` and torn down with `make teardown` by a person ([decision](https://github.com/ae-lexs/ai-software-factory/issues/267#issuecomment-8110469238)). So the note, even corrected, can't be followed there today, and doesn't say so.

## Outcome

1. Each list has exactly one `project` line, and it names the project in the settings file. None, or a second one: stop.
2. Every `resource` line of `live` ends in the window's label. "Nothing there" is the `project` line alone.
3. Step 4 comes only when both `live` and `remaining` show nothing there, in both places that go to it.
4. With the same edit: past the deadline, check the event row too (N3); where the label comes from with no timer file, and a wrong settings path (N4); check the checkout's commit and that no deploy still runs (N5).
5. The note says what to do for a repo whose `main` doesn't have the list commands: the pilot today.
6. Documents only.

## Test plan

- Steps 1 to 4: a throwaway test in `internal/train` with its stand-in cloud, the lists as the commands print them. Its output is `tried.log`.
- The shell helper and the running-deploy check: run in bash and zsh.
- Step 5: the list commands run against the pilot's dev project, reads only, with nothing deployed. `make teardown` isn't run: there is nothing to tear down.

## Measurement plan

None: a document. Nothing is deployed.

## Decision

| Concern | Decided in | Status |
|---|---|---|
| The repair and the teardown stay manual, written down | the orchestrator, 2026-12-27 ([on #271](https://github.com/ae-lexs/ai-software-factory/issues/271#issuecomment-8122407340)) | decided |
| The teardown of a real window on the pilot is manual | Alexis, 2026-12-27 ([on #267](https://github.com/ae-lexs/ai-software-factory/issues/267#issuecomment-8110469238)) | decided |

## Definition of done

| # | Item | When | Artifact |
|---|---|---|---|
| 1 | Outcome 1 to 5 in the text | pre-merge | `docs/ADOPTING.md` §9 |
| 2 | Each step tried | pre-merge | `docs/work/276/tried.log` |
| D | Documents: `docs/ADOPTING.md` | pre-merge | the diff |

`threat_class`: `mistakes`. Appetite: half day.

## Changelog

| Date | Change |
|---|---|
| 2026-12-27 | Created from the issue, with outcome 5 from the brief. |
