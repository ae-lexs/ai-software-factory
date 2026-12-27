---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#274
created: 2026-12-27
attempt: 1
verdict: fail
safety: [F1]
findings:
  - {id: F1, severity: important, kind: fail-open, status: open}
  - {id: F2, severity: important, kind: fail-open, status: open}
  - {id: F3, severity: important, kind: docs-code-mismatch, status: open}
  - {id: F4, severity: important, kind: other, status: open}
  - {id: F5, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: F6, severity: nice-to-have, kind: other, status: open}
  - {id: F7, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: F8, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: F9, severity: nice-to-have, kind: claim-without-proof, status: open}
  - {id: F10, severity: nice-to-have, kind: other, status: open}
---

# Work item 274: review against the ticket

**Spec source:** issue #274 (the issue body, as it is). **Diff:** the pull request for #274, `main...d9c2328431ecb582ad9cfd47480a5df1e751dbae`.
**Reviewer:** a fresh Claude Code agent, 2026-12-27, given the handed set only. **Attempt:** 1

**In short:** each repair in the table works on `main`'s code when it is made without a mistake, and no repair tried here, right or wrong, made `factory train` destroy anything it shouldn't. The problems are in the two places a person relies on when something is off: the teardown by hand (F1) and the check at the end (F2, F3). F4 is a way to lose the last good copy.

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present | Problem, done when, decision, scope and class are there. No test plan or measurement plan; acceptable for a half-day documents-only item |
| Decision section | One concern, decided by the orchestrator, linked |
| Definition of done | Four items, each checkable. Not tagged; the document is named |

**Grade:** usable as is.

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| Documents | `docs/ADOPTING.md` | yes |
| The item's record | `docs/work/274/spec.md`, `docs/work/274/tried.log` | yes |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| none | recorded exception in the pull request's body: a document only | not applicable; the exception holds, as the diff has no code |

## Claims checked against the diff

"Run" is a throwaway test in a copy of the head, with the package's own stand-in cloud. "Read" is from the code only.

| Claim | Where it holds | Result |
|---|---|---|
| Where the three files are; `<state>`; lower case | `newDesk`, `lastWindow`, `notePath`, `jobLabel`, `ReadEnvironment` | holds (read; the state paths and the label also run) |
| The `grep` finds the id | `Plist`, `job` | holds (run: the note's `grep` on `Plist`'s real output prints the id on the second line). Not tried on a real timer |
| The manifest's block, put back from `window.yaml` | `current`, `save` | holds (run, before and after the deadline) |
| Both, from an older text with the same id | `record` | holds for resources (run); riders are not restored (F10) |
| The `deploying.json` line | `deploying`, `settle`, `finish` | holds (run: the row is written as `stopped`, the file goes) |
| A damaged `deploying.json` is named by `record`, `close` and the timer, not by `status` | `settle` | holds (run, all four) |
| `record` refuses until it is repaired, against its own message | `settle` | holds (run) |
| `status` has to exit 0 after a repair | `status`, `overdue` | does not hold past the deadline (F3), and exit 0 isn't proof (F2) |
| If it says the teardown is NOT armed, run `close` | `status` | holds before the deadline (read); past it, `status` stops earlier and never says that (F3, run) |
| The timer removes itself once nothing is live, after a teardown by hand | `idle` | holds (run in `tried.log`; read) |
| When one is cut, empty, missing or old, `factory train` exits 3 | `current`, `settle` | not always (F7) |
| No code, message, check or ADR changed | `diff.patch` | holds |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | A short note: where, which window, how to repair each, how to check | `docs/ADOPTING.md` §9 | in part: the check is wrong or silent in F2 and F3, a manifest damaged outside its block has no repair (F5) |
| 2 | Each step tried against `main`'s code | `tried.log` | in part (F9) |
| 3 | When not to repair and to tear down by hand | the note's last paragraph | in part: it says when, and leaves out what makes it safe (F1) |
| 4 | Documents only | `diff.patch` | yes |
| D | `docs/ADOPTING.md` | updated; F3 and F7 don't match the code | in part |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no code |
| L2 A PR claim without a link to its source | no | claims are linked; one link doesn't show all it is cited for (F9). CI and the gate have no link, and the body says so for the gate |
| L3 Reading outside the handed set | no | see Read scope |
| L4 Go skill | no | no Go in the diff |
| L5 Terraform skill | no | no Terraform in the diff |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important, **safety** | fail-open | **The teardown by hand skips every guard and doesn't say so.** The note says to run "the repo's own teardown at the commit in `<state>/checkout`". `factory train` runs that command only after it has listed what is live and found all of it recorded, labelled by this window and in the one project, and it gives the command the private settings (which name the project) and `DEPLOY_WINDOW`. Followed as written, the teardown runs from the person's own shell with none of these: against whatever project that shell names, with no look at what else is live, and without the label the repo's own second check needs. | Run: `down` gets exactly `HOME`, `PATH`, `LANG`, the settings and `DEPLOY_WINDOW`; with one resource of someone else's live, `close` refuses. Read: `teardown`, `env`; `deploys.yaml` (`down: [make, teardown]`); ADR-002, *Accepted*: the repo's teardown gets the label "so it can check again what it deletes by name", and "the namespace's delete takes what is in it". **Not known:** whether the target's `make teardown` refuses without them; it isn't in the handed set | open. Say: with the lines of the settings file and `DEPLOY_WINDOW` (the id in lower case without `-` and `:`) in the environment, run the `live` command first, and go on only if every line carries that label and the project is the right one; run `remaining` afterwards |
| F2 | important | fail-open | **The check can pass on a repair that is wrong.** The note's one stated condition is that `status` exits 0. (a) Both files written with another window's id: `status` exits 0 while the timer refuses at every tick, so nothing will tear down. `record` exits 3, but the note doesn't say that it has to exit 0. (b) `deploying.json` written with a wrong id: `record`, `status`, the timer and `close` all exit 0, no event row is written, and the file stays until the next `open` overwrites it. (c) Both files gone (`window: null`, no copy): `status` prints "none open" and exits 0 with the environment live. (d) `deploying.json` with a mistyped outcome: all exit 0, and the bad row then makes the next `open` refuse. | Run, all four. Read: `status` never compares the timer's id (`current(e, "")`), and `settle` ignores a note for another window | open. Ask for both commands to exit 0, for `status` to print the id from step 2, and, after a `deploying.json` repair, for the file to be gone and the events file to have a valid row for that id |
| F3 | important | docs-code-mismatch | **Past the deadline, step 4 misreads both a good repair and a lost timer.** (a) After a correct repair, `status` still exits 3 with the old refusal ("the last tick: ... put the window back ...") until the next tick. (b) If that tick comes first, it tears down, rightly, and `record` then exits 3 with "no window is open". A reader takes either for a failed repair. (c) With the timer gone, `status` says "no tick has said why: is the job running?" and never "NOT armed", so the note's one instruction, `close`, isn't reached, and the environment goes on costing. | Run, all three. Read: `status` returns from `overdue` before it asks whether the job is armed | open. Say what to expect past the deadline, and that `close` is the answer there |
| F4 | important | other | **A half-cut `window.yaml` can lead to the last good text being overwritten.** Cut after `started`, it still parses and shows the right id. The command then blames the manifest: "the manifest's window X isn't the open one, X: put it back from window.yaml". Row 1 of the table says the same, and step 3's test ("one that shows that id") passes for both files. Followed, it puts the cut block in the manifest, and now both are damaged. Step 1 copies only "the damaged files", so the good block may be in no copy. Not safety: nothing is destroyed, and git history may have the text. | Run: the message, the overwrite, and then exit 3, "its window has no id, owner, commit, ..." | open. Copy all three files in step 1. When both show the id, the source is the one with every field, down to `resources`, whatever the message says |
| F5 | nice-to-have | docs-code-mismatch | The note speaks of a file that is empty or missing, but the manifest's row repairs only its block. A manifest that is empty, missing or cut elsewhere needs its other fields too (`type`, `project`, `environment`, `events`, `next_window`): the whole file from git, then the block from `window.yaml`. | Run: an empty manifest, then the text of `window.yaml` put in it: exit 3 both times | open |
| F6 | nice-to-have | other | Step 2 stops at "No such file: no teardown is armed". It doesn't say that the window may be closed already and the manifest just an older text, which is what the refusal hints at. Following row 2 there reopens a closed window, and `close` then writes a false length and cost to the history. Nothing is destroyed. | Run: a 29-minute window, closed; its text put back three days later; `close` records "Open 72h29m0s, about US$36.24" | open. With no timer and nothing live, the repair is `window: null` |
| F7 | nice-to-have | docs-code-mismatch | "When one is cut, empty, missing or put back to an older text, `factory train` exits 3" isn't true of: a missing `deploying.json` (all exit 0, and the event row is lost silently); a `window.yaml` cut inside its resources (all exit 0); a damaged `deploying.json` under `status` (exit 0, which the note does say further down). | Run | open |
| F8 | nice-to-have | docs-code-mismatch | Two documents now say otherwise. `standards/artifacts.md`: "Nobody edits an open `window` by hand". ADR-002, *Accepted*: a cut `deploying.json` "makes every command refuse until a person removes it", where the note says not to delete it and that `status` passes. | Read | open. The spec allows no ADR change; one line in the note, or in the standard in a later change, is enough |
| F9 | nice-to-have | claim-without-proof | `tried.log` shows less than it is cited for. Its header says that each case sees "every command and a tick refuse"; for `deploying.json` it shows `status` passing and has no tick, though the pull request's body cites it for the timer. Step 2's `grep` (the body says so) and "NOT armed, run `close`" were not tried. | `tried.log`, `TestManualNote`. The timer claim and the `grep` are true: run here | open |
| F10 | nice-to-have | other | Two losses that the note doesn't mention. An older text also lacks riders who joined later, and `record` doesn't bring them back. After a teardown by hand, moving `deploying.json` away leaves the deploy with no event row, the very thing the table warns of. | Run (riders); read (`idle`, `event`) | open |

Four important findings are open, F1 a safety finding in the item's class (`mistakes`). None is critical. All can be fixed in the note's text.

**Tried with no harm found:** the timer firing between the repair and `record`; the timer firing with only one of two damaged files repaired; an older text with the same id. In each, nothing that wasn't the window's was destroyed, because the label check doesn't depend on the files' resource list.

## Read scope

Only the handed set.

## Raise the bar (not blocking)

- `status` could compare the id in the timer's file with the open window's, and name a damaged or foreign `deploying.json`. That would make F2 a check and not a sentence. It is code, so not for this item.

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings: F1 to F4 are open
- [ ] Every document in the definition of done updated and matching the code: F3, F5, F7
- [ ] Head still green after this commit. At review: the gate passed on the reviewed head, five checks passed, `test-macos` was still queued (a late check; the merge waits for it)

## Changelog

| Date | Change |
|---|---|
| 2026-12-27 | Review attempt 1 of the pull request for #274. |
