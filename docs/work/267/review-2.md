---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#267
created: 2026-12-27
attempt: 2
verdict: fail
safety: [P1, P2]
findings:
  - {id: F1, severity: important, kind: fail-open, status: fixed}
  - {id: F2, severity: important, kind: fail-open, status: fixed}
  - {id: F3, severity: important, kind: fail-open, status: fixed}
  - {id: F4, severity: important, kind: other, status: fixed}
  - {id: F5, severity: important, kind: fail-open, status: fixed}
  - {id: F6, severity: important, kind: docs-code-mismatch, status: fixed}
  - {id: F7, severity: important, kind: docs-code-mismatch, status: fixed}
  - {id: N1, severity: nice-to-have, kind: test-gap, status: open}
  - {id: N2, severity: nice-to-have, kind: other, status: open}
  - {id: N3, severity: nice-to-have, kind: other, status: fixed}
  - {id: N4, severity: nice-to-have, kind: fail-open, status: fixed}
  - {id: N5, severity: nice-to-have, kind: other, status: fixed}
  - {id: N6, severity: nice-to-have, kind: docs-code-mismatch, status: fixed}
  - {id: N7, severity: nice-to-have, kind: other, status: fixed}
  - {id: P1, severity: important, kind: fail-open, status: open}
  - {id: P2, severity: important, kind: fail-open, status: open}
  - {id: P3, severity: important, kind: fail-open, status: open}
  - {id: P4, severity: important, kind: other, status: open}
  - {id: P5, severity: important, kind: docs-code-mismatch, status: open}
  - {id: P6, severity: important, kind: claim-without-proof, status: open}
  - {id: P7, severity: nice-to-have, kind: other, status: open}
  - {id: P8, severity: nice-to-have, kind: test-gap, status: open}
---

# Work item 267: review against the ticket

**Spec source:** issue #267, as `spec.md`. **Diff:** PR #270, `main...5549fa0191c9f98fd9272fe69cea9e88ab3f8a1e`.
**Reviewer:** Claude, 2026-12-27, fresh context, the handed set only. **Attempt:** 2

**Verdict: fail.** The seven important findings of review 1 are fixed as they were reproduced. Attempt 2's new recovery code opens a path on which the unattended job adds something to its own record and destroys it in the same run (P1). A manifest put back to the text of an *earlier open window* makes the job tear down the present one early (P2). A deploy can still outlive the stop (P3).

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present | Problem, done-when, decision and scope are there; the test and measurement plans are inside done-when 8 |
| Decision section: every concern cited or answered | yes |
| Definition of done names artifacts; Documents present | yes, item 9 |

**Grade:** usable as is.

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| The window | `internal/train/` (`recover.go` is new in attempt 2), `cmd/factory/main.go` | yes |
| Declaration, schema, pin | `deploys.yaml`, `schemas/environment.schema.yaml`, `factory.yaml` | yes |
| Documents | ADR-002, `docs/ADOPTING.md`, `stages/verify.md`, `standards/artifacts.md`, `docs/work/267/` | yes |

No context packet was handed over, so "predicted" means done-when 9 and the scope.

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| Attempt 1: not named in a way that resolves (P6) | `docs/work/267/red-1.log`: a build failure, then 27 changes, each red | not checked: no history in the handed set |
| Attempt 2: the same | `docs/work/267/red-2.log`: a build failure, then 62 changes, 61 red. The counts match the PR body | not checked |

`go vet` and `go test -race ./internal/train ./cmd/factory` pass on a copy of the head in the pinned Go image. The handed gate log ends in PASS for this head.

## Review 1's findings at this head

| # | State | How it was checked |
|---|---|---|
| F1 | fixed | Real runner, `open` killed outright 2.5 s into its deploy, then `close`: the deploy is stopped and nothing is live later. Not when a step has left the group: P3 |
| F2 | fixed | The earlier manifest (`window: null`) put back: the tick refuses, names what is live, notifies, and the job stays. With changed settings as well: P2 |
| F3 | fixed | The teardown passes and leaves something, or `remaining` names no project: the window stays open. Tests, and the PR's own changes to the code |
| F4 | fixed | Killed during the deploy, then ticks: one `stopped` event, the record filled, torn down at the limit. The way it is filled is P1 |
| F5 | fixed | No config, no declaration, no settings, and a wrong pin (run with a binary of another version): each notifies, or logs that the notification failed. `status` exits 3 past the limit. Part (c) stays unproven: `live-2.log` says that it doesn't show the notification on the screen |
| F6 | fixed | Values are replaced in lists, errors, riders' data, the notification and `status`; `--help` says what `logs/` holds. No pair of different resources was found that the masking makes equal, short of a name that holds a setting's key |
| F7 | fixed | Both clones removed, the job's own environment: the tick tears down |
| N1 | open | The first two are tested now. Still green when changed: a window with no owner, the manifest's read-back, `up_minutes` past `limit_minutes`. The spec says so |
| N2 | open | Each refusal ends with a next step, but the one for changed settings asks for the old file back, and only a digest of it is kept. One added comment line is enough: `tick` and `close` both refuse (reproduced). A private copy beside `window.yaml` would do |
| N3 | fixed | A tick that meets the lock exits 0 and says nothing |
| N4 | fixed | Every git command has two minutes, and the checkout no longer has the clone's hooks. Read; no test covers it (P8) |
| N5 | fixed | (a) to (e), by the new tests and by reading |
| N6 | fixed | D1's row is whole; `live-2.log` names its commit, and its `bootout` ends with no error |
| N7 | fixed | Both have a `go-skill:` line, and the reasons hold |

## Claims checked against the diff

| Ticket claim | Where it holds | Result |
|---|---|---|
| 1. `open` refuses, records, arms, then deploys; stopped at its limit | `open.go`, `launchd.go` | holds, except a step outside the process group (P3) |
| 2. Nothing before the deadline; tears down after it with no session | `teardown` | does not hold when the manifest shows an earlier window (P2) |
| 3. Destroys only what is recorded; else names, notifies, retries | `teardown`, `settle` | does not hold after a dead session (P1) |
| 4. Closes only when proven empty | `teardown` | holds at that moment; not when a deploy still runs (P3) |
| 5. One event per deploy attempt | `event` | holds; no path to two rows was found |
| 6. `status`, `join`, `record`, `close`; cost | `cmd.go`, `open.go` | holds, except `status` (P5) |
| 7. No dependence on the clone | `job`, `atCommit` | holds |
| 8. Tests, red then green, a live run | the logs | holds; the paid window is pending, as the PR says |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 to 7 | as above | the table above | partly |
| 8 | Tests and the live run | `red-2.log`, `green-2.log`, `live-2.log` | yes |
| D | ADR-002, `stages/verify.md`, `standards/artifacts.md`, `docs/ADOPTING.md`, `--help` | all in the diff | present; ADR-002 differs from the code in P3 and P5 |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | |
| L2 A PR claim without a link | yes, P6 | PR body, *Red first* |
| L3 Reading outside the handed set | no | |
| L4 Go skill | no | departures carry a reason |
| L5 Terraform skill | no | no Terraform |

## Findings

"Reproduced" means a Go test on a copy of the head, in the pinned image. No cloud command, `launchctl` or real window was run. Review 1's findings are in the table above.

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| P1 | important, safety | fail-open | **After a dead session, the job records whatever is live and then destroys it, in the same run, with nobody asked.** `settle` calls `record`, which adds every live name, and `teardown` follows at once when the deadline has passed. ADR-002's reason is "nothing was live before the deploy, so what is there afterwards is the window's". That holds minutes after the deploy, not hours: the Mac may have slept, or every read of what is live may have failed since. Done-when 3 says that an unrecorded resource means nothing is destroyed. Attempt 1 refused here (review 1, F4). It also happens with a live session, when only the read after the deploy failed, such as an expired login. What the command really deletes depends on the repo's own teardown | `recover.go` (`settle`, `finish`), `cmd.go` (`locked`). Reproduced twice. (a) `open` killed in its deploy, the first tick 14 hours later, `someone-elses/db` live: "Added to the record: someone-elses/db", then `down`, exit 0. (b) The deploy passed, the live list failed for 5 hours, then worked: the same | open. Let `settle` add unexpected names only soon after the deploy's start (`up_minutes` and a margin, by the note's `began`). Later, write the event, drop the note, add nothing: `teardown` then refuses and names them, and `record` is the way out. The spec's own rule supports it: a wrong refusal costs under a dollar an hour, a wrong teardown can't be undone. Correct the ADR's sentence |
| P2 | important, safety | fail-open | **The job trusts whichever window the manifest shows, though it has its own copy of the right one.** `window.yaml` is written and never compared. (a) The manifest is put back to a text from an *earlier* window while that one was open: its deadline has passed and the resource names are the same at each deploy, so the next tick tears the present window down, hours early, at the earlier window's commit. (b) `window: null` put back and the settings changed: `idle` doesn't compare settings, reads another project, finds it empty, and removes the job. The first environment stays up and nobody is told. (c) The same with `open` instead of a tick: it opens over the first window and replaces its copy and its job | `cmd.go` (`locked`), `recover.go` (`idle`), `window.go` (`save`). All three reproduced: (a) 22 minutes into window 2, `down` ran, exit 0, no notification; (b) exit 0, `disarm`, no notification; (c) exit 0 | open. In `locked`, once: if `window.yaml` exists and its id or its settings digest differs from the manifest's window, or there is none, treat it as a manifest put back. Refuse and name the file, except when `idle` with the same settings finds nothing live |
| P3 | important | fail-open | **A deploy can still outlive the stop, and the window then closes over it.** `Stop` signals one process group. (a) A step in a group of its own isn't in it: GNU `timeout` and a shell's `set -m` make one. The lock is still held, and that is the one sign that something runs, but the code takes it as "it is no deploy", removes the file and says "stopped". (b) A script that uses descriptor 3 for itself (`exec 3>&1`) drops the lock, so `Stop` finds nobody. (c) A step in a container isn't a child at all: a killed client leaves it running, and the pilot's `deploys.yaml` says every step runs in one. `Run` at its limit has (a) and (c) too. ADR-002 item 6 says the command "is found and stopped" | `launchd.go` (`Run`, `Stop`: the `alive` check). Reproduced with the real runner. (a) `timeout 60` around the step, `open` killed, `close`: "stopped", window closed, job removed, exit 0; six seconds later `tf/a` is live. `Run` at its limit: the step goes on. (b) `Stop` returns false and the step goes on. (c) A container of this review's own was still up after its client was killed; not tried with the pilot's scripts | open. Smallest: when the lock is still held after the group is gone, don't report a stop: refuse, name `lsof`, and keep the window open. Then stop the whole process tree, not one group, and count a live group as running even with the lock free. For containers, say it in the ADR, and check on the pilot, before the paid window, that a stopped deploy leaves no container |
| P4 | important | other | **A damaged bookkeeping file blocks every teardown, and for one of them the stated way out can't work.** (a) `deploying.json` is written in place. If it is empty or cut, `settle` refuses in every command. The message says to remove it "once `factory train record` has recorded what is live", and `record` stops at the same error. With no window open, `open` and every tick refuse for ever too. (b) While the note exists, a `deploys.csv` that can't be read stops `settle` before what is live is recorded, so `tick`, `close` and `record` all refuse. Without the note the teardown never reads that file. The person is told each time, and can get out only by hand | `recover.go` (`note`, `settle`, `finish`). Reproduced with an empty note, with and without a window, and with a cut row in the events file: exit 3 for `tick`, `record` and `close`, no command run. Not reproduced: a crash or power cut that leaves the note empty | open. Write the note beside itself and rename it. Take an unreadable note as a stopped deploy that began at the window's start, and with no window drop it. An event that can't be written is reported, and doesn't stop the record or the teardown |
| P5 | important | docs-code-mismatch | **`status` says "window: none open" and exits 0 while the environment is up and every tick is refused.** That is the state of review 1's F2, a manifest put back. ADR-002 and the PR body give `status` as the answer to a missed notification ("the job's log and `status` have the same words"). The refusal is on file and isn't printed. It isn't printed before the deadline either | `open.go` (`status` returns before it reads the refusal). Reproduced: a refused tick, then `status`: exit 0, "none open", three live | open. Print the refusal whenever there is one, and exit 3 when `window.yaml` exists and the manifest has no window |
| P6 | important | claim-without-proof | **The PR body's two links to the red commits aren't links to a commit.** They hold a search text (`commit/:/^test(train): ...`), with a space and an open bracket in the address, instead of a commit id. The agent-merge rule asks for a link to the red commit | PR body, *Red first*, both items | open. Put the two commit ids in. This needs no new commit |
| P7 | nice-to-have | other | **Small defects:** (a) a refusal outlives its window: a refused tick, then `close`, and the next window's `status` past its limit shows the old one, a day old; (b) a stale `index.lock` in the checkout, left by a crash, refuses every teardown, though the checkout is already at the right commit; (c) the notification is cut at 200 bytes, so with many names the next step is lost, and it can end inside a character; (d) two settings with the project's id as value make `open` refuse with "another project is involved" and the other key's name; (e) after a failed read, the notice says that the session ended when it didn't | (a), (b), (d) and (e) reproduced; (c) read: `launchd.go` (`Notify`) | open. (a) Remove the refusal when a window closes. (b) Skip the `git checkout` when `HEAD` is the commit |
| P8 | nice-to-have | test-gap | **Fourteen more changes to the code leave every test green.** The ones that matter: `settle` and `record` no longer check the settings and the checkout; a note of another window is taken as this one's; an unreadable note is ignored; a held lock with no id on file counts as nobody; the deploy goes on when it couldn't be noted; git has no limit. Also: the hold file isn't removed, `Stop` ignores a cancel, `status` with the lock held, `idle`'s dropped note and its fallback commit, the window's copy kept after a close, `status` not masked | changes to `recover.go`, `launchd.go`, `cmd.go` and `open.go` on copies; four others went red | open. The first two matter most: they hold the job to its project |

**Safety.** P1 and P2 are safety findings by the repo's definition: infrastructure is destroyed past the item's own guarantee, by honest mistakes. P3 to P5 cost money or attention, so they aren't.

**Never worse than `main`.** Nothing is. `main` has no window command, and `pending` behaves as before; it gains a limit on git.

## Killed between any two steps

| Killed after | Result |
|---|---|
| `open`: the window saved, or the job armed | safe; nothing deployed |
| `open`: the note written, the deploy not started | safe; an event `stopped` for a deploy that never ran |
| a command started, its id not yet on file | refused with the `lsof` hint while it runs; clears itself when it ends |
| `open`: during the deploy | F1 and F4 fixed; P1 and P3 remain |
| `open`: deploy done, outcome not noted | recorded as `stopped`, though it passed |
| the event written, the record not | the next tick goes on; no second event |
| the record written, the note not dropped | the next tick records again, minutes later |
| the teardown command running | the next tick stops it and runs it again |
| the window closed, the job not removed | the next tick finds nothing and removes it |
| the note cut while written | P4 |

`Stop` ends within its grace time and 10 seconds. A wrong group could be killed only if a step outside the group still holds the lock, every process of the group is gone, and the system has given its number to another group. `Stop` clears the file at the next command, so this wasn't counted as a finding. It can't be the caller's own group.

## Read scope

Only the handed set.

## Not checked

- `launchd`, `caffeinate` and `osascript` themselves, and whether a notification shows on this macOS.
- The pilot's scripts: whether a step leaves the process group, what happens to its containers when a deploy is stopped, whether two minutes is enough for its deploy tool, whether a deploy leaves the checkout clean, and whether anything needs the `origin` remote, which the new checkout doesn't have.
- CI on the pull request, the history, and the links.

## Raise the bar (not blocking)

- `record` names what it adds only after adding it. A dry list first would match "look at the names first".

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings
- [ ] Every document in the definition of done updated and matching the code
- [ ] Head still green after this commit

## Changelog

| Date | Change |
|---|---|
| 2026-12-27 | Review attempt 2 of PR #270 against #267. |
