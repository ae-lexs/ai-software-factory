---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#267
created: 2026-12-26
attempt: 1
verdict: fail
safety: []
findings:
  - {id: F1, severity: important, kind: fail-open, status: open}
  - {id: F2, severity: important, kind: fail-open, status: open}
  - {id: F3, severity: important, kind: fail-open, status: open}
  - {id: F4, severity: important, kind: other, status: open}
  - {id: F5, severity: important, kind: fail-open, status: open}
  - {id: F6, severity: important, kind: docs-code-mismatch, status: open}
  - {id: F7, severity: important, kind: docs-code-mismatch, status: open}
  - {id: N1, severity: nice-to-have, kind: test-gap, status: open}
  - {id: N2, severity: nice-to-have, kind: other, status: open}
  - {id: N3, severity: nice-to-have, kind: other, status: open}
  - {id: N4, severity: nice-to-have, kind: fail-open, status: open}
  - {id: N5, severity: nice-to-have, kind: other, status: open}
  - {id: N6, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: N7, severity: nice-to-have, kind: other, status: open}
---

# Work item 267: review against the ticket

**Spec source:** issue #267, as `spec.md`. **Diff:** the pull request for #267, `main...66b08e6df6219b6acd942c054b1d43ffbd46072f`.
**Reviewer:** Claude, 2026-12-26, fresh context, the handed set only. **Attempt:** 1

**Verdict: fail.** No path was found on which the teardown destroys something its record doesn't name, or runs after the settings changed. The open findings are all on the other side: an environment that stays up and costs money, in four cases with nobody told.

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present | Problem, done-when, decision and scope are there; the test and measurement plans are inside done-when 8 |
| Decision section: every concern cited or answered | yes; #24 D1, D2, D5, D7, and the orchestrator's two |
| Definition of done names artifacts; Documents present | yes, item 9 |

**Grade:** usable as is.

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| The window | `internal/train/` (4 sources, 2 test files), `cmd/factory/main.go` | yes |
| Declaration, schema, pin | `deploys.yaml`, `schemas/environment.schema.yaml`, `scripts/tests/artifact-check.test.sh`, `factory.yaml` | yes |
| Documents | ADR-002, `docs/ADOPTING.md`, `stages/verify.md`, `standards/artifacts.md`, `docs/work/267/` | yes |

No context packet was handed over, so "predicted" means done-when 9 and the scope.

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `04cd492` | `docs/work/267/red-1.log`: a build failure, then 27 mutants of the finished code, each red | not checked: the handed set has no history |

`go test -race ./internal/train ./cmd/factory` passes on a copy of the head in the pinned Go image. The handed gate log ends in PASS for this head.

## Claims checked against the diff

| Ticket claim | Where it holds | Result |
|---|---|---|
| 1. `open` refuses, records, arms, then deploys; stopped at its limit | `open.go` (`open`), `launchd.go` (`Run`) | holds while `open` lives; not after it is killed (F1, F4) |
| 2. Nothing before the deadline; tears down after it with no session | `open.go` (`teardown`) | holds after a whole deploy; not when the session died during it (F4). A tick in a deploy alarms (N3) |
| 3. Destroys only what is recorded, in the same project; else names, notifies, retries | `teardown`, `inventory` | destroying: holds. Notifying: not always (F5) |
| 4. Closes only when proven empty | `teardown` | does not hold (F1, F2, F3) |
| 5. One event per deploy attempt | `window.go` (`event`) | not when `open` is killed (F4) |
| 6. `status`, `join`, `record`, `close`; cost | `cmd.go`, `open.go` | holds |
| 7. No dependence on the clone | `open.go` (`job`, `atCommit`) | holds for the factory clone and a removed worktree; not for the target repo's clone (F7) |
| 8. Tests, red then green, a live run | the logs | holds, with gaps (F5, N1); the paid window is pending, as the PR says |
| Settings masked in every line printed | `window.go` (`settings`, `say`) | does not hold (F6) |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 to 7 | as above | the table above | partly |
| 8 | Tests and the live run | `red-1.log`, `green-1.log`, `live-1.log` | yes; the paid window comes after the merge |
| D | ADR-002, `stages/verify.md`, `standards/artifacts.md`, `docs/ADOPTING.md`, `--help` | all in the diff | present; they differ from the code in F5, F6, F7 and N6 |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | |
| L2 A PR claim without a link | no | |
| L3 Reading outside the handed set | no | |
| L4 Go skill | yes, N7 | `launchd.go:126`, `window_test.go:487` |
| L5 Terraform skill | no | no Terraform |

## Findings

"Reproduced" means a Go test on a copy of the head, in the pinned image, with a stand-in scheduler. No cloud command, `launchctl` or real window was run.

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important | fail-open | **A window can be closed while its deploy is still running.** The deploy has its own process group, and the lock isn't passed to it. When `open` is killed outright (SIGKILL, an out-of-memory kill, a harness that kills after its grace time), the deploy goes on with no limit and the lock is free. `close` then finds nothing live yet, closes the window and removes the job; the deploy finishes afterwards. Nothing records the environment and nothing will tear it down. The same gap lets a second teardown start beside one whose tick was killed | `launchd.go:35`, `open.go:26`. Reproduced with the real runner: `open` killed 0.5 s into a 4 s deploy; `close` exits 0, window null, job gone; 6 s later two resources are live | open. Keep the running command's process group in the environment's folder (written before it starts work, removed after). Whoever takes the lock and finds one alive stops it, or refuses, before reading what is live. Passing only the lock to the child isn't enough: a hung deploy would then block the teardown for good |
| F2 | important | fail-open | **`window: null` in the manifest disarms the teardown with no look at what is live.** The manifest is a tracked note that sessions and an editor also write. A checkout, a stash or a stale editor buffer that puts back the earlier text makes the next tick, within 5 minutes and before the deadline too, remove the job, exit 0 and tell nobody | `open.go:233`. Reproduced: the earlier manifest put back after `open`, then a tick: only `disarm` runs, three resources live, no notification | open. With no window on record, the tick reads what is live and what remains first. It disarms only when both are empty; otherwise it notifies and stays |
| F3 | important | fail-open | **The proof that the environment is empty is weaker than the ticket's.** (a) After the teardown command exits 0, `live` isn't read again, so a recorded resource that is still there doesn't keep the window open. (b) `remaining` proves nothing when it prints nothing: `live` and `expected` must name the project or are refused, `remaining` needn't, so a script whose list call failed without an exit code reads as empty | `open.go:271`. Reproduced: the teardown exits 0 and leaves `tf/a` live, `remaining` prints nothing: window closed, job removed, exit 0 | open. After the teardown, read `live` again through `inventory` and require none; read `remaining` through `inventory` too, so that it must name the project |
| F4 | important | other | **If `open` is killed during the deploy, the timer can't tear down what it made.** Only the expected resources are on record then. Any other one, such as those a controller makes (the PR's own stand-in deploy makes one), is refused at every tick until a person acts. No deploy event is written either (done-when 5). A dead session is the problem this item exists for, and neither ADR-002 nor `--help` says that it ends in a refusal | `open.go` (`open`, the calls after `up`). Reproduced: `open` killed, the deploy finished, a tick past the deadline: refused on the unexpected resource, everything live, no new event | open. Record the deploy's start with the window. A tick that takes the lock and finds a deploy started and not recorded does what `open` would have done: stops what is left of it (F1), writes the `stopped` event, records what is live, notifies. Otherwise, state the limit in ADR-002 |
| F5 | important | fail-open | **A refusal can reach nobody.** (a) Three failures of a tick return before the notifying code: the pin check, the config, the declaration. (b) The notification's own failure is dropped, and it is the only thing that reaches a person. (c) The live log shows the refusal in the job's log and not that a notification appeared, so that half is unproven. (d) Past the limit, after a refused tick, `status` exits 0 with no reason, and the manifest has no line about it. The job's files are in a cache folder, which people clear: with the binary gone, launchd has nothing to run and `status` still finds the job armed | `cmd.go:124`, `cmd.go:128`, `cmd/factory/main.go` (`train`, the pin check), `launchd.go:138`, `open.go:314`. Reproduced: config or declaration missing: exit 2 or 3, three live, no notification; `status` past the limit: exit 0. The pin case is read, not run | open. Notify on every failure of `tick`, from one place in `main`. Log a notification that fails. Keep the last refusal in the environment's folder, and have `status` print it and exit 3 when past the limit. Show in the live log that the notification appeared |
| F6 | important | docs-code-mismatch | **Settings values are not masked in every line printed.** The PR body says they are, `--help` says "no record or log line this command prints holds them", and a comment says they are never in a manifest or a log. (a) Only keys with `_ID` in the name and values of 6 characters or more are masked. (b) Resource names are not masked where they are refused (`already live`, `the window doesn't record`), so they reach the terminal, the job's log and the notification. (c) They are written as they are into the manifest's `resources`. (d) Each command's own log has its raw output. Names like a bucket's often hold the project's id. The inventory script is expected to replace it, but nothing here checks that | `window.go:128`, `open.go:137`, `open.go:260`, `open.go:150`, `open.go:210`, `window.go:169`. Reproduced: a resource named after the project is in the manifest, `close`'s output and the notification; a `STATE_BUCKET` value is in all of them and in `record`'s line | open. Replace every setting's value in `inventory`'s result, once, before anything uses it, and mask in `fail` and in the notification. Or refuse a list that holds a setting's value. Then say in `--help` that `logs/` has raw output |
| F7 | important | docs-code-mismatch | **The job does depend on a clone: the target repo's.** The checkout is a worktree of it. When that clone is moved or deleted, every tick is refused at `git status` and the environment stays up. The PR body says "The job depends on no clone". The test removes only the factory's clone. It does notify, but the message says "has changes, or can't be read", with nothing to do | `open.go:48`, `open.go:54`. Reproduced: the clone renamed after `open`, a tick past the deadline: exit 3, no command run, all live. With only the worktree removed, it recovers | open. Make the checkout a clone of its own (`git clone --no-hardlinks` from the local clone). Otherwise correct the claim in the PR body, ADR-002 and done-when 7 |
| N1 | nice-to-have | test-gap | **Nine changes to the code leave every test green:** the teardown runs at whatever commit the checkout is on; a signal during the deploy cuts the event and the record; a signalled deploy counts as failed; the teardown has no real limit; an inventory read has none; a window with no owner opens; the manifest isn't read back; `up_minutes` may pass `limit_minutes`; an unreadable list after the deploy isn't an error. A tenth, the control, went red. Also untested: `Arm`, `Disarm` and `Notify` of `System` | mutants of `open.go` and `window.go` on copies | open. The first two matter most: move `main` after `open` and check the teardown's commit; cancel the context during `up` |
| N2 | nice-to-have | other | **Some refusals don't say what to do:** changed settings (the old values are lost, only a digest is kept), a checkout with changes, another project, a list that can't be read. A deploy that leaves one untracked, unignored file in the checkout refuses every teardown this way | `open.go:54`, `open.go:250`, `window.go:221`. Reproduced: one untracked file from the deploy, then exit 3 at the tick | open. End each with the next step. Check on the pilot, before the paid window, that `git status --porcelain` is empty after a deploy |
| N3 | nice-to-have | other | **Every tick during a deploy or a `close` sends a false alarm,** "refused: another factory train is working". A deploy of 5 to 43 minutes gives up to eight. `--help` says a tick does nothing before the deadline. False alarms teach the reader to ignore the real one | `cmd.go:135`. Reproduced | open. On a held lock, a tick exits quietly unless the deadline is well past |
| N4 | nice-to-have | fail-open | **git has no time limit in the job,** outside `fetch`. `git checkout` and `git worktree add` run the clone's hooks at every teardown. One that hangs holds the lock, and launchd starts no second run of a job still running, so nobody is told | `cmd.go:93`. Reproduced: a `post-checkout` hook of 8 s holds the tick for 8 s, with no limit applied | open. A limit on every git call `teardown` makes |
| N5 | nice-to-have | other | **Small defects in the records and the job:** (a) `FACTORY_TRAIN_SETTINGS` set in the session is what `open` reads, but the job gets the default path, so its teardown is refused; (b) an events file with no final newline gets the new row on its last line, and the file is then unreadable; (c) `close` and `record` take their commands from the clone's present `deploys.yaml`, the timer from the copy; (d) a deploy that exits 0 with a background child still holding its output counts as failed after 30 s; (e) the manifest's mode becomes 600 | `open.go:99`, `window.go:347`, `cmd.go:126`, `launchd.go:37`. (a), (b) and (d) reproduced; (c) and (e) read | open |
| N6 | nice-to-have | docs-code-mismatch | **ADR-002's D1 row is broken:** a stray `\| A job` cell, so the *Rejected* column shows only "A job" and the real text falls outside the table. **`live-1.log` doesn't name the commit it ran,** and its first window ends in `train: launchctl bootout: signal: killed`, which a comment in `Disarm` says must not read as a failure. The log doesn't say whether that was fixed or still happens | `docs/adr/ADR-002.md` (D1), `docs/work/267/live-1.log`, `launchd.go` (`Disarm`) | open |
| N7 | nice-to-have | other | **Two departures from the Go skill with no `go-skill:` line:** G-CONC-1, a goroutine nobody waits for; G-TEST-2, a `time.Sleep` in a test. Both have a fair reason (a helper that ends with the process; proof that a child did not outlive its limit) and the repo's own tests sleep in places, so this is below the lens's usual severity | `launchd.go:126`, `window_test.go:487` | open |

No finding is a safety finding: by the repo's definition a cost gap is never one, and no path to a wrong destroy was found. F6 exposes a project's name, not a credential, to private places.

## Killed between any two steps

| Killed after | What is left | Result |
|---|---|---|
| `open`: the window is saved, not armed | nothing deployed | safe; `status` exits 3 |
| `open`: armed, before the deploy | nothing deployed | safe; torn down at the deadline |
| `open`: during the deploy, by a signal it can handle | deploy stopped, event and record written | safe, untested (N1) |
| `open`: during the deploy, killed outright | the deploy goes on alone | F1, F4 |
| `open`: after the deploy, before the record | expected resources only | F4 |
| teardown: during the command | the command goes on alone; the next tick starts another | F1 |
| teardown: command done, window not closed | nothing live | safe; the next tick closes |
| teardown: closed, job not removed | an idle job | safe; it removes itself |
| while the manifest is written | the old file, plus a `.new` | safe |
| while an event is written | perhaps half a row | `open` refuses next time; the teardown doesn't read it |

## Read scope

Only the handed set.

## Not checked

- `launchd`, `caffeinate` and `osascript` themselves, and whether a notification from a launchd job shows on this macOS.
- The pilot's scripts: what its inventory prints, whether a deploy leaves its checkout clean (N2), and whether 30 seconds is enough for its deploy tool to stop without leaving a state lock behind.
- CI on the pull request, the red commit's place in the history, and the blob links.

## Raise the bar (not blocking)

- After the deploy, `open` records whatever is live, someone else's resource included, and the teardown may then destroy it. Notify when a name is neither expected nor of a kind the deploy makes.
- `record` names what it adds only after adding it. A dry list first would match "look at the names first".

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings
- [ ] Every document in the definition of done updated and matching the code
- [ ] Head still green after this commit

## Changelog

| Date | Change |
|---|---|
| 2026-12-26 | Review attempt 1 of the pull request for #267. |
