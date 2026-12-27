---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#271
created: 2026-12-27
attempt: 1
verdict: fail
safety: [F1]
findings:
  - {id: F1, severity: important, kind: fail-open, status: open}
  - {id: F2, severity: important, kind: fail-open, status: open}
  - {id: F3, severity: important, kind: fail-open, status: open}
  - {id: F4, severity: important, kind: claim-without-proof, status: open}
  - {id: F5, severity: important, kind: docs-code-mismatch, status: open}
  - {id: F6, severity: important, kind: claim-without-proof, status: open}
  - {id: F7, severity: important, kind: fail-open, status: open}
  - {id: F8, severity: important, kind: docs-code-mismatch, status: open}
  - {id: N1, severity: nice-to-have, kind: fail-open, status: open}
  - {id: N2, severity: nice-to-have, kind: claim-without-proof, status: open}
  - {id: N3, severity: nice-to-have, kind: other, status: open}
  - {id: N4, severity: nice-to-have, kind: claim-without-proof, status: open}
  - {id: N5, severity: nice-to-have, kind: other, status: open}
  - {id: N6, severity: nice-to-have, kind: test-gap, status: open}
---

# Work item 271: review against the ticket

**Spec source:** issue #271, as `docs/work/271/spec.md`. **Diff:** the pull request that tracks #271, `main...f9df17c3f290aaaaf928886fe77f308862222fa6`.
**Reviewer:** a fresh agent session that didn't write the change, 2026-12-27, given the spec, the PR body, the diff, the head's tree and the checks. **Attempt:** 1

**Verdict: fail.** One damaged file is repaired well in every way the tests list, and `repair` never runs `up` or `down`. But a repair can record a commit the window didn't deploy, and the teardown then runs that commit's code (F1, safety). Seven more important findings are open.

"Seen" below means in a run: throwaway tests added to a copy of the head, with the package's own stand-in cloud, in the pinned Go image. "Read" means concluded from the code only.

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | Problem, decision, scope, rules, test plan and definition of done are there. No measurement plan; none is needed for a repair command |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | Yes, three rows, each with its source |
| Definition of done: each item tagged and naming an artifact; Documents row present | It points to the issue's seven items; item 7 names the documents |

**Grade:** usable with one gap. "The commit from the window's checkout" is taken as a fact about the window, and it isn't one (F1).

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| `internal/train` | 6 changed; `repair.go` and `repair_test.go` new; `window_test.go` changed | yes |
| Documents | `ADR-002.md`, `ADOPTING.md`, `standards/artifacts.md`, `--help` | yes |
| Usage line and pin | `cmd/factory/main.go`, `factory.yaml` (0.38.0) | yes |
| Work item | `spec.md`, `red-1.log`, `green-1.log`, `live-1.log` | yes |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `4821350` | `docs/work/271/red-1.log`: the new tests fail; `TestLoadedReadsTheJob` came with the code, and the PR body says so | Not checked: the handed set has no git history |

## Claims checked against the diff

| Ticket claim | Where it holds | Result |
|---|---|---|
| 1. A damaged, missing or disagreeing manifest window, copy or note: every command exits 3 and names the file and the repair | `current`, `noted`, `unreadable` | Holds for each single file in `damages()`. Doesn't hold when the manifest's window and the copy are both lost (F3), or when the note is missing (F4) |
| 1. The notification has both before the cut | `fix` comes before any path | holds (`TestEveryCommandSaysHowToRepair`) |
| 2. `repair` makes the three agree and the next command works | `repair`, `which` | Holds for one damaged file. Not for F1, F2, F7, N2, N4 |
| 3. No deploy, no teardown, no timer removed; each replaced file is kept | `repair`, `keep` | holds in every run |
| 3. It stops no process | `System.Run` calls `Stop` first | does not hold (F5) |
| 4. It never invents; it refuses and says what to do by hand | `which` | does not hold (F1, F2, F6, F8, N1) |
| 5. The copy and the note are written whole or not at all | `put` | holds for a killed process, which is what the ADR claims |
| 6. Tests and a live run | the three logs | holds |
| `pending` compares on a Mac with the state folder | `pending` | holds, except F3 |
| A tick with no window and no copy compares the settings digest | `idle` | holds (`TestTheJobKnowsItsSettings`) |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | Every command names the file and the repair | F3, F4 | no |
| 2 | The three agree and the next command works | F1, F2, F7 | no |
| 3 | It destroys nothing and stops nothing | F5 | in part |
| 4 | It never invents, and says what to do by hand | F1, F2, F6, F8 | no |
| 5 | Whole or not at all | `put` | yes |
| 6 | Tests red then green, live run | `docs/work/271/` | yes |
| D | Documents: ADR-002 v1.1, `standards/artifacts.md`, `docs/ADOPTING.md`, `--help` | All updated. The ADR's point 10 and `--help` say "no process stopped" (F5) and "refuses, with what to do by hand" (F6) | in part |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no keys in the diff |
| L2 A PR claim without a link to its source | no | each claim names #271, a commit or a log in the diff |
| L3 Reading outside the handed set | no | see Read scope |
| L4 Go that breaks a rule of the Go skill | no | `Scheduler` gains a fourth method, under the departure already recorded on `Runner` |
| L5 Terraform that breaks a rule of the Terraform skill | no | no Terraform |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important, **safety** | fail-open | **A repair can record a commit the window didn't deploy, and the teardown then runs that commit's code.** `which` takes the commit from the checkout's `HEAD`, over the one the manifest shows. But `open` moves the checkout to `main`'s tip before it finds that something is live and refuses. This gets around the guard that "a teardown runs only the deployed commit's own code" | Seen. The manifest's window and the copy were lost, `main` moved, and an `open` was refused. (a) `repair` exited 0 with the new tip as the window's commit, and the tick at the deadline ran `live`, `down` and `remaining` at it. (b) The same, but the manifest was put back whole first: `repair` replaced its right commit with the wrong one, while the window's row in the events file still had the right one. On `main` nothing rewrites the commit, so the teardown refuses | open |
| F2 | important | fail-open | **An edited copy is taken as the truth.** A copy with the timer's id is used whole. Its start, deadline, commit and settings aren't checked against the id, the limit, the checkout or the job's digest, though `repair` has them all and uses them on the manifest | Seen. The copy's deadline was changed from 13:00 to 23:00 and the manifest was right. The tick refused; `repair` wrote 23:00 into the manifest and said "Repaired"; a tick at 14:00 did nothing. A changed commit is taken the same way. Not listed as safety: it needs a hand edit of a file no person writes, and the likely one, the deadline, costs money and destroys nothing foreign | open |
| F3 | important | fail-open | **With the manifest's window and the copy both lost, only the timer names the repair.** The job knows its window, and no other command asks it | Seen, with three resources live and the timer armed: `status` exits 0 with "window: none open"; `pending` prints "window: none open"; `close` and `record` say "no window is open"; `open` says "already live, and no window records them". Read: `join` says "no window is open". A person who follows the notification by running `status` is told all is well | open |
| F4 | important | claim-without-proof | **A missing note isn't noticed.** The spec says damaged, *missing* or disagreeing, for the note too. A window with no deploy event and no note is that case, and `repair` has both facts | Seen. A deploy was killed and its note removed: `status` exits 0 and `repair` says "nothing to repair". No deploy event is ever written. What the deploy made late isn't recorded, so the tick at the deadline refuses. Read: a note that names another window is passed over in silence by `settle` | open |
| F5 | important | docs-code-mismatch | **`repair` can stop a running deploy, and doesn't say so.** Whenever it needs a list, `System.Run` first calls `Stop` on whatever holds the `running` file. The spec, the ADR's point 10, `--help` and the PR body all say no process is stopped. `settle` prints a line when it does this; here the result is dropped | Seen, with the real `System` runner: a command left by a dead session was ended by SIGTERM within 0.1 s of `repair`, which printed only "Repaired". The test stand-in can't show it. Not safety: the next tick stops the same command by design | open |
| F6 | important | claim-without-proof | **Some refusals don't say what to do by hand.** Instances in `find` and `which`: the timer's file can't be read; it names no window; nothing says which commit was deployed; a list that fails or can't be read | Seen, for a cut job file with a damaged copy: `repair` says "the timer's own file can't be read, so nothing says which window is open" and stops there; `close` refuses and names `repair`. The two send a person round in a circle while the environment costs. The list failures were seen too (no project, no labels); the other two are read | open |
| F7 | important | fail-open | **`repair` promises a teardown that no timer will run.** Two ways: it returns at "nothing to repair" before the line about a missing timer; and `System.Loaded` answers from the property list on disk, so a job launchd no longer has counts as armed | Seen. No timer and good files: exit 0, "nothing to repair: … torn down from 13:00". A cut copy, the file on disk and the job not loaded: exit 0, "Repaired … torn down from 13:00", with no warning. `status` does say it in both cases, if someone runs it | open |
| F8 | important | docs-code-mismatch | **Other settings aren't refused.** The spec says `repair` refuses when the settings aren't the ones the window was opened with. Only the rebuild from the job alone checks | Seen. (a) A cut copy and other settings: exit 0, "Repaired"; the next `record` refuses, so nothing unsafe follows. (b) No timer, no window in the manifest, a damaged copy and settings of an empty project: it lists that project, sets the copy aside and says "no window is open" | open |
| N1 | nice-to-have | fail-open | When the state folder's own `deploys.yaml` can't be read, the limit is taken from the clone without a word, over a deadline the manifest still shows | Seen: a limit of 180 minutes at `open` and 600 in the clone. The deadline went from 13:00 to 20:00 | open |
| N2 | nice-to-have | claim-without-proof | With both files put back to an earlier window and the timer armed for the open one, `repair` and the tick say `close` "tears down now". It doesn't: the open window's resources don't carry the older label. The spec says "`close` works there" | Seen: `close` exits 3 and destroys nothing, so it is safe, but no command leads out | open |
| N3 | nice-to-have | other | A repair that stops between setting the damaged note aside and writing the new one loses the deploy's event: run again, it finds nothing to repair | Seen, with the second write made to fail | open |
| N4 | nice-to-have | claim-without-proof | A manifest window that lost a resource or a rider counts as agreeing with its copy, so `repair` says "nothing to repair". The next save then writes the loss into the copy | Seen for the first part: the tick refuses and names `record`, which restores the resource. The rider's loss from the copy is read | open |
| N5 | nice-to-have | other | A window rebuilt beside somebody else's resource is reported as repaired, and the resource isn't named, though the list just showed it. The teardown will refuse because of it | Seen, and in part [b] of `docs/work/271/live-1.log` | open |
| N6 | nice-to-have | test-gap | `damages()` covers one damaged file at a time. It has no missing note, no missing manifest, no edited copy and no pair of lost files, though the test plan lists "missing" and "older text" for each file against each command | Read. F2, F3 and F4 sit in these gaps | open |

**Ways out, for the executor to weigh.** F1: take the commit from the window's row in the events file or from the manifest, and refuse when the sources differ; or keep `open` from moving the checkout while a job is armed. F2: check the copy by the same derived facts. F3 and F7: ask launchd and the job's file in every command that says what is open.

## What held

Seen in runs, each safe, with nothing written on a refusal:

- the copy as a folder, as a dangling link and unreadable (mode 000, as an ordinary user): repaired; for the folder and the link, the teardown worked after it;
- the note unreadable: repaired. The manifest unreadable or gone: refused, with "take it back from git";
- a live list that names another project, no project, no labels or an odd row: refused;
- a repair while another command holds the lock: refused;
- a closed window whose copy stayed: `repair` puts the window back on record, and `close` clears it without a teardown.

Read only: a repair killed between its writes to the manifest and the copy leaves a state that a second run repairs, because the copy is written first.

The package's own tests pass on the copy, with the throwaway tests beside them. The six checks on the head are green in the handed results.

## Read scope

Only the handed set.

| Source | Why read | Relied on (finding or verdict) |
|---|---|---|
| none | | |

## Raise the bar (not blocking)

- One function that answers "which window is open, and how do we know" from the job, the copy, the manifest and the events file, used by `status`, `pending` and `repair` alike.
- `repair` could end by saying what `status` would say.

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings: eight are open
- [ ] Every document in the definition of done updated and matching the code: F5, F6
- [ ] Head still green after this commit

## Changelog

| Date | Change |
|---|---|
| 2026-12-27 | Review attempt 1 against #271. |
