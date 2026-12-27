---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#271
created: 2026-12-27
attempt: 2
verdict: fail
safety: [F1]
findings:
  - {id: F1, severity: important, kind: fail-open, status: fixed}
  - {id: F2, severity: important, kind: fail-open, status: fixed}
  - {id: F3, severity: important, kind: fail-open, status: fixed}
  - {id: F4, severity: important, kind: claim-without-proof, status: fixed}
  - {id: F5, severity: important, kind: docs-code-mismatch, status: fixed}
  - {id: F6, severity: important, kind: claim-without-proof, status: fixed}
  - {id: F7, severity: important, kind: fail-open, status: fixed}
  - {id: F8, severity: important, kind: docs-code-mismatch, status: fixed}
  - {id: N1, severity: nice-to-have, kind: fail-open, status: fixed}
  - {id: N2, severity: nice-to-have, kind: claim-without-proof, status: fixed}
  - {id: N3, severity: nice-to-have, kind: other, status: fixed}
  - {id: N4, severity: nice-to-have, kind: claim-without-proof, status: open}
  - {id: N5, severity: nice-to-have, kind: other, status: fixed}
  - {id: N6, severity: nice-to-have, kind: test-gap, status: fixed}
  - {id: P1, severity: important, kind: other, status: open}
  - {id: P2, severity: important, kind: fail-open, status: open}
  - {id: P3, severity: nice-to-have, kind: claim-without-proof, status: open}
  - {id: P4, severity: nice-to-have, kind: other, status: open}
  - {id: P5, severity: nice-to-have, kind: fail-open, status: open}
  - {id: P6, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: P7, severity: nice-to-have, kind: other, status: open}
  - {id: P8, severity: nice-to-have, kind: other, status: open}
  - {id: P9, severity: nice-to-have, kind: fail-open, status: open}
  - {id: P10, severity: nice-to-have, kind: other, status: open}
  - {id: P11, severity: nice-to-have, kind: other, status: open}
---

# Work item 271: review against the ticket

**Spec source:** issue #271, as `docs/work/271/spec.md`. **Diff:** the pull request that tracks #271, `main...1b18ab8b8a68203f5480ad63f22a6e53831d99f9`.
**Reviewer:** a fresh agent session that didn't write the change, 2026-12-27, given the spec, the PR body, the diff, the head's tree, the checks and review 1. **Attempt:** 2

**Verdict: fail.** Nothing critical and no safety finding is open. F1, the one safety finding of review 1, is fixed, and so are F2 to F8. Two new important findings are open. P1: after an `open` whose timer couldn't be armed, every command refuses, `repair` says there is nothing to repair, and `open` can't be used again. `main` doesn't do that. P2: `repair` promises a teardown when the timer's own files are gone.

**For the landing condition.** By severity and class nothing here stops the merge. P1 is a way to fail that this change adds: on the same input, `main` opens the window and this head refuses. It fails closed, so it isn't literally the "lets through, or a weakened check" of **Never worse than `main`**. Whether that rule covers it is the coordinator's or Alexis's call. P4 is a smaller loss against `main`.

"Seen" below means in a run: throwaway tests added to a copy of the head, with the package's own stand-in cloud, in the pinned Go image. "Seen on `main`" is the same on a copy with the diff taken out. "Read" means concluded from the code only.

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | Problem, decision, scope, rules, test plan and definition of done are there. No measurement plan; none is needed for a repair command |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | Yes, three rows, each with its source |
| Definition of done: each item tagged and naming an artifact; Documents row present | It points to the issue's seven items; item 7 names the documents |

**Grade:** usable with one gap. "The job says which window is open" is true of a job that launchd has. A job's file that launchd never loaded, or one whose program is gone, isn't covered (P1, P2).

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| `internal/train` | `cmd.go`, `launchd.go`, `open.go`, `records.go`, `recover.go`, `window.go`, `window_test.go` changed; `repair.go`, `repair_test.go` new | yes |
| Documents | `ADR-002.md`, `ADOPTING.md`, `standards/artifacts.md`, `--help` | yes |
| Usage line and pin | `cmd/factory/main.go`, `factory.yaml` (0.38.0) | yes |
| Work item | `spec.md`, `review-1.md`, the red, green and live logs of both attempts | yes |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `4821350` | `docs/work/271/red-1.log`: the new tests fail | Not checked: the handed set has no git history |
| `e387257` | `docs/work/271/red-2.log`: review 1's findings fail on attempt 1's code | Not checked, the same |

## Claims checked against the diff

| Ticket claim | Where it holds | Result |
|---|---|---|
| 1. A damaged, missing or disagreeing manifest window, copy or note: every command exits 3 and names the file and the repair | `current`, `noted`, `unreadable` | Holds for each damaged file, and for the manifest's window and the copy lost together. A missing note is said, and the next tick records it, as the spec's rules ask. Not when both files are an earlier window's: only the timer says so (P5) |
| 1. The notification has both before the cut | `fix` comes before any path | holds |
| 2. `repair` makes the three agree and the next command works | `repair`, `which` | Holds in the damaged states tried. Not for P1; P8 until the next tick |
| 3. No deploy, no teardown, no timer removed; it says what it stopped | `repair`, `stop` | holds in every run |
| 3. Each file it replaces is kept | `keep` | holds, except another window's note (P6) |
| 4. It never invents; it refuses and says what to do by hand | `which`, `agreed`, `armedFor` | Holds in the refusals tried. P3 and P9 are the edges |
| 5. The copy and the note are written whole or not at all | `put` | holds for a killed process (read) |
| 6. Tests and a live run | the logs | Holds. Three behaviours changed by this review: the tests noticed two; the third is under N6 |
| No timer: promises no teardown, names `close`, exits 3 | `repair` | Holds for no job and for one that isn't loaded. Not when the job's files are gone (P2) |
| `pending` compares on a Mac with the state folder | `pending` | holds; see P10 |
| A tick with no window and no copy compares the settings digest | `idle` | holds |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | Every command names the file and the repair | `TestEveryCommandSaysHowToRepair`; P5 | yes, but for P5 |
| 2 | The three agree and the next command works | P1 | in part |
| 3 | It destroys nothing | every run of this review | yes |
| 4 | It never invents, and says what to do by hand | F1, F2, F6 fixed | yes |
| 5 | Whole or not at all | `put` | yes |
| 6 | Tests red then green, live run | `docs/work/271/` | yes |
| D | Documents: ADR-002 v1.1, `standards/artifacts.md`, `docs/ADOPTING.md`, `--help` | All updated. They match the code but for "keeps every file it replaces" (P6). The amendment check's rules pass on the ADR's two texts | yes |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no keys in the diff |
| L2 A PR claim without a link to its source | no | each claim names an issue, a commit or a file in the diff |
| L3 Reading outside the handed set | no | see Read scope |
| L4 Go that breaks a rule of the Go skill | no | `Scheduler` has five methods, under the departure recorded on `Runner` |
| L5 Terraform that breaks a rule of the Terraform skill | no | no Terraform |

## Findings

### New

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| P1 | important | other | **After an `open` whose timer couldn't be armed, nothing opens again, and no command leads out.** `System.Arm` writes the job's file, then loads it. When the load fails, `open` closes the window and leaves the file. `current` now asks for the job whenever no file shows a window, and drops the answer to "does launchd have it" (`j, _, jerr := k.armedFor(ctx)`). So it takes the leftover file for an armed timer. Its message says the timer "removes itself at its next tick", and there is no tick. The way out is to delete the job's file by hand, which nothing says; by reading, the next login would also load the job and let it clean up. The same state follows when a person unloads the job and leaves its file, with no window open. Not safety: it fails closed | Seen, with the real `System` as the scheduler and no `launchctl` to load the job: `open` exits 3, "nothing was deployed". Then `status`, `pending`, `open` and `close` exit 3 and name `repair`; `repair` exits 0, "nothing to repair: no window is open"; and `open` still refuses when loading would work again. Read: `record` and `join` take the same path. **Seen on `main`:** `status` says "none open", exit 0, and the second `open` deploys. `TestOpenAgainAfterTheJobCouldNotBeArmed` misses it, because its stand-in leaves no file behind | open |
| P2 | important | fail-open | **`repair` promises a teardown that the timer can't run, because the job's own files are gone.** It asks whether launchd has the job, not whether what the job runs is still there. `status` checks both (`jobFiles`). One ordinary mistake does it: the environment's state folder is removed. The copy goes with it, so the refusal sends the person to `repair`. A job with no program can't notify either. This is F7's effect by a third way. Cost, not safety | Seen: the state folder removed, the job loaded. `repair` exits 0: "Repaired: its copy … torn down from 13:00". Run again: "nothing to repair … torn down from 13:00", exit 0. `bin/factory`, `config`, `factory.yaml` and `deploys.yaml` aren't there. `status` does say "its teardown is NOT armed, or its files are gone: close it", if someone runs it. The same with only `bin/factory` removed. That the job can't start is read | open |
| P3 | nice-to-have | claim-without-proof | **An events file put back from git turns a good deploy into a stopped one.** The refusal about a damaged row advises "take the file back from git". If the open window's row wasn't committed, no event has its id, and the next tick writes one as `stopped` and tells the person that the session died. The manifest's own history says "Deploy: success". The spec's rule asks for this, so it is an edge of the rule; the advice should say to keep the window's row | Seen: one tick after the file was put back, the row says `stopped`, and the manifest has both lines | open |
| P4 | nice-to-have | other | **One bad row in the shared events file now hides the window from `status` and `pending`, and stops `join`.** `status` returns before it prints the window, so it no longer says that the timer isn't armed or that the limit is past. `settle` says it and goes on. Worse than `main`, but it needs two faults to hide something, still exits 3, and names the fix | Seen, with a bad row and no timer: `status` prints only the row; `pending` says "window: not known"; `join` exits 3. **Seen on `main`:** `status` prints the window and "NOT armed"; `join` exits 0 | open |
| P5 | nice-to-have | fail-open | **With both files put back to an earlier window, only the timer names the repair.** The other commands don't ask the job when the two files agree. The rest of N2 | Seen, with the earlier window's limit not reached: `status` exits 0 and shows the earlier window; `join` exits 0 and adds a rider to a closed window; `close` refuses and destroys nothing, but says "move the rest out, or tear down by hand". With its limit past, `record` refuses the same way and `pending` exits 0. The tick names `repair`, and `repair` works | open |
| P6 | nice-to-have | docs-code-mismatch | **Another window's note is written over and not kept,** though the spec, `--help` and the ADR say every replaced file is, and the output says "What was there is in …, as *.damaged-*". `settle` writes over it too | Seen: "Repaired: the note of its deploy", and no `damaged` file. `settle` is read | open |
| P7 | nice-to-have | other | **A repair that stops between moving the copy away and writing the new one loses the owner and the riders,** when the manifest shows no window. Run again, it finds no file and rebuilds from what is live. They are still in the kept file, which it doesn't say. A copy instead of a move would close the gap | Seen, with the write made to fail | open |
| P8 | nice-to-have | other | **Past the limit, `status` still tells you to run `repair` right after a repair that worked,** until the next tick. It shows the last tick's refusal | Seen, and in all three parts of `docs/work/271/live-2.log` | open |
| P9 | nice-to-have | fail-open | **With no timer and only one file that shows the window, its commit is believed and not compared with the window's row in the events file.** Not safety in the class `mistakes`: it needs the timer gone, the manifest's window lost, and the copy's commit edited by hand to another real commit | Seen: `repair` accepted the edited commit and wrote it to the manifest, and `close` ran `down` at it | open |
| P10 | nice-to-have | other | **Any window command makes the state folder, even one that is refused, and from then on `pending` compares.** On a second Mac, where the window wasn't opened, `pending` then says "not known" and names `repair` | Seen, with the state folder and the settings file taken away to stand for that Mac: `pending` exits 0; `status` refuses; `pending` exits 3 | open |
| P11 | nice-to-have | other | **When the job's file can't be read, or was armed by an older version, `repair` says to remove the timer, and not that nothing tears the environment down after that.** It says so even when the record is whole and the loaded timer may still work. The next `repair` does say it | Seen, with a job that lacks the new values and good files: `status` exits 0, `repair` tells you to remove the timer. That the loaded job still works is read | open |

### From review 1

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important, **safety** | fail-open | A repair can record a commit the window didn't deploy | The commit comes from the job. Seen: `TestRepairKeepsTheWindowsCommit`, both ways, and `down` ran at the deployed commit. The one way around it that was found is P9 | fixed |
| F2 | important | fail-open | An edited copy is taken as the truth | Seen: a copy with another deadline or commit is put right from the job. With no job and two files that differ, it refuses | fixed |
| F3 | important | fail-open | With the manifest's window and the copy both lost, only the timer names the repair | Seen: all seven commands do, `pending` too. How it is done brings P1 | fixed |
| F4 | important | claim-without-proof | A missing note isn't noticed | Seen: `status` and `pending` say it; a tick or `repair` puts it right, and the event is written once. Another window's note is the same case | fixed |
| F5 | important | docs-code-mismatch | `repair` can stop a running deploy, and doesn't say so | Seen, with the real `System.Stop` and a real process: it is stopped and `repair` says so. The spec, the ADR, `--help` and the PR body say it too | fixed |
| F6 | important | claim-without-proof | Some refusals don't say what to do by hand | Seen for the job's file, a job with no window or no commit, and a list that fails or has an odd row | fixed |
| F7 | important | fail-open | `repair` promises a teardown that no timer will run | Seen for both ways of review 1: no job, and a job that isn't loaded; exit 3, `close` named. A third way is P2 | fixed |
| F8 | important | docs-code-mismatch | Other settings aren't refused | Seen: refused with a job and without one | fixed |
| N1 | nice-to-have | fail-open | A damaged `deploys.yaml` in the state folder changes the deadline without a word | Seen: it is said, and the deadline stays the job's | fixed |
| N2 | nice-to-have | claim-without-proof | Two files of an earlier window: `close` is named and doesn't work | Seen: the tick names `repair`, `repair` puts the open window back, and the teardown works. What is left is P5 | fixed |
| N3 | nice-to-have | other | A repair that stops between the old note and the new one loses the event | Seen, with the second write made to fail: run again, it writes the note | fixed |
| N4 | nice-to-have | claim-without-proof | A manifest window that lost a resource or a rider counts as agreeing | Half fixed. Seen: `repair` now takes a lost resource back from the other file; a rider goes the same way (read). But for a lost rider no command says so: `status` exits 0, the next `join` writes the loss into the copy, and then `repair` finds nothing | open |
| N5 | nice-to-have | other | A stranger's resource beside a rebuilt window isn't named | Seen: it is named, with what follows from it | fixed |
| N6 | nice-to-have | test-gap | `damages()` covers one damaged file at a time | The missing note, the missing manifest, the edited copies and the lost pair have tests. One case is left: no test edits the manifest's commit, so a repair that takes the commit from the manifest passes them all (seen). The code is right | fixed |

**Ways out, for the executor to weigh.** P1: in `current`, count a job only when launchd has it, and let `Arm` or `open` remove the file when the load fails. P2: ask `jobFiles` where `repair` asks whether the job is loaded. Each needs a test whose stand-in keeps the job's file apart from the loaded job.

## What held

Seen in runs. In each, `repair` ran no `up` and no `down`, and removed no timer:

- the copy and the note as a folder, and unreadable (mode 000, as an ordinary user), and the copy as a dangling link: repaired, and the teardown worked. A dangling link in the note's place reads as no note;
- the manifest as a folder, unreadable or gone: refused, with "take it back from git";
- all three lost: refused until the manifest is back from git, then rebuilt; the teardown worked;
- a repair while another command holds the lock: refused, nothing written.

The package's own tests pass on the untouched copy.

## Read scope

Only the handed set.

| Source | Why read | Relied on (finding or verdict) |
|---|---|---|
| none | | |

## Raise the bar (not blocking)

- `repair` could end with what `status` would say. That closes P2.
- One function that answers "which window is open, and is its timer able to run", for every command: P1, P2 and P5 are three answers to it.

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings: P1 and P2 are open
- [x] Every document in the definition of done updated and matching the code, but for P6
- [ ] Head still green after this commit; `test-macos` was still queued on the reviewed head when the set was made, the other five checks passed

## Changelog

| Date | Change |
|---|---|
| 2026-12-27 | Review attempt 2 against #271. |
