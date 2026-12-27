---
type: spec
schema_version: 1
work_item: ae-lexs/ai-software-factory#271
created: 2026-12-27
---

# Spec: repair a damaged window file (factory#271)

The issue body, then the rules it is built by.

The one follow-up of #267 (Alexis, 2026-12-27, [decision](https://github.com/ae-lexs/ai-software-factory/issues/267#issuecomment-8110469238)). [Review 3](https://github.com/ae-lexs/ai-software-factory/blob/c9a3913c750bc9660ec198d6c7f9c8b8552ca738/docs/work/267/review.md) has no open safety finding and one new important one, Q1.

## Problem

An open window is written in three places: the environment manifest, the window's own copy (`window.yaml`) and, while a deploy isn't recorded yet, a note (`deploying.json`). When one of them is cut, empty, missing or put back to an older text, every `factory train` command refuses. That is right, and nothing is destroyed. But the message doesn't say what to do, or names a way out that is refused too, and the environment goes on costing until somebody repairs the file by hand.

## Done when

1. When the manifest's window, the copy or the note is damaged, missing or disagrees, `status`, `join`, `record`, `close`, `open`, the timer and `pending` each exit 3 and say which file is wrong and what to run. The timer's notification has both before macOS cuts it.
2. `factory train repair OWNER/REPO` makes the three agree again, and the next command works. The timer's own job says which window is open.
3. It destroys nothing: it runs no deploy and no teardown, and removes no timer. Before it lists what is live, it stops a command that a dead session left running, as every tick does. Each file it replaces is kept beside the original.
4. It never invents: what it can't know from the files, the job, the window's checkout and the repo's own list of what is live, it refuses, and says what to do by hand.
5. The copy and the note are written whole or not at all.
6. Tests, red then green, and a live run with the real timer and stand-in commands.
7. ADR-002 (amended), `standards/artifacts.md`, `docs/ADOPTING.md`, `--help`.

## Decision

| Concern | Decided in | Status |
|---|---|---|
| One follow-up: a clear repair message and a repair command | Alexis, 2026-12-27, on #267 | decided |
| It restores a consistent record without destroying anything | Alexis, 2026-12-27 (this issue) | decided |
| Threat class: mistakes, as #267 | #267 | cited |

## Scope and class

Out of scope: P3 of review 2 (a deploy step outside its process group), and a damaged row in the deploy events file: that file is shared and kept in git, so the message names the row and the way to correct it. `threat_class`: `mistakes`. Appetite: 1 day.

## Rules

**Which window is open.** The timer's job was armed with one window's id, commit, deadline and settings digest, so the job says which window is open and all that never changes in it (review 1, F1 and F2: a checkout or a file can't). Its owner, riders and resources come from the copy and the manifest, together. When neither shows the window, its resources are what is live and carries its label; the owner is `unknown` and the riders are lost; it says so, and names what is live and isn't the window's.

With no job, nothing runs unattended: the copy and the manifest have to agree on the window, or only one of them shows it. Two files that agree on a later window than the job's are right, since `open` writes them before it arms the timer; two that agree on an earlier one were put back.

**When the job's window has nothing live and nothing billable left:** the damaged copy is set aside, the manifest shows no window, and the timer removes itself at its next tick after its own check.

**It refuses, and says what to do by hand,** when the settings aren't the ones the window was opened with; when the job can't be read; when what is live can't be read and is needed; when something is there and nothing of it carries the window's label; when the manifest is damaged outside its window; when, with no job, the two files disagree, or nothing whole shows a window.

**No timer.** When no job is loaded for the open window, `repair` still puts the record right, promises no teardown, names `close`, and exits 3.

**The note.** A damaged `deploying.json` is set aside. With a window open and no deploy event for it, a new note says a deploy began at the window's start, its outcome unknown, so the next command records it as `stopped`, as it does for a session that died. A missing note, or one of another window, is the same case: a tick, `record` or `close` records the deploy by itself, and `status`, `pending` and `join` say so.

**What it writes.** The manifest's window and one line of history, the copy, the note. Each file it replaces is kept as `<name>.damaged-<time>` in the environment's state folder. Nothing else: it runs only the repo's reading commands, and only when it needs them. Before one of them runs, a command that a dead session left running is stopped, as at every tick, and it says so.

**The messages.** Every refusal about these files begins with what is wrong and `factory train repair OWNER/REPO`, before any path, so the notification, cut at 200 characters, has both. A damaged events file names the row and says to put it right from git.

**`pending`** compares too, when this Mac keeps the environment's state folder (Q3 (a) of review 3).

**An absent copy and other settings** (Q2 of review 3): `repair` can leave no copy, so a tick with no window and no copy compares the job's settings digest.

## Test plan

| Test | Proves |
|---|---|
| Each file damaged each way (cut, empty, missing, older text), against each command | Exit 3, the file and the command named, nothing run, nothing destroyed |
| `repair` after each, then `status`, a tick before the deadline, and one after | The record is consistent and the teardown works |
| Both the copy and the manifest's window lost, with and without something live, and with a stranger's resource | Rebuilt from the job; or refused and named |
| Every refusal above | Nothing changed on disk |
| `repair` with nothing damaged | Says so, changes nothing |
| The commands `repair` ran, over all tests | Never `up`, `down`, a stop or a disarm |
| Live, the real timer and stand-ins: a cut copy, a refused tick, `repair`, the teardown at the next tick | The whole path |

## Definition of done

The issue's list. ADR-002 is amended to v1.1.

## Changelog

| Date | Change |
|---|---|
| 2026-12-27 | Created. |
| 2026-12-27 | Attempt 2, after review 1: the job is the authority for all that never changes in a window; no timer, a missing note, both files lost, and what to do by hand. |
