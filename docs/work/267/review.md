---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#267
created: 2026-12-27
attempt: 3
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
  - {id: P1, severity: important, kind: fail-open, status: fixed}
  - {id: P2, severity: important, kind: fail-open, status: fixed}
  - {id: P3, severity: important, kind: fail-open, status: open}
  - {id: P4, severity: important, kind: other, status: open}
  - {id: P5, severity: important, kind: docs-code-mismatch, status: fixed}
  - {id: P6, severity: important, kind: claim-without-proof, status: fixed}
  - {id: P7, severity: nice-to-have, kind: other, status: open}
  - {id: P8, severity: nice-to-have, kind: test-gap, status: open}
  - {id: Q1, severity: important, kind: other, status: open}
  - {id: Q2, severity: nice-to-have, kind: fail-open, status: open}
  - {id: Q3, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: Q4, severity: nice-to-have, kind: other, status: open}
  - {id: Q5, severity: nice-to-have, kind: other, status: open}
  - {id: Q6, severity: nice-to-have, kind: other, status: open}
  - {id: Q7, severity: nice-to-have, kind: other, status: open}
---

# Work item 267: review against the ticket

**Spec source:** issue #267 (`ticket.md`, with Alexis's two decisions of 2026-12-27) and `spec.md`. **Diff:** PR #270, `main...eeae428163aa8f16ad7aca24bdafc86016d214ae`.
**Reviewer:** Claude, 2026-12-27, fresh context, the handed set only. **Attempt:** 3

**Verdict: fail, with no open safety finding.** The two safety findings of review 2, P1 and P2, are fixed, and no way around the fix was found that destroys something the window's deploy didn't label. Three important findings are open. P3 and P4 were left open on purpose, outside this attempt's limit. Q1 is new, and this attempt introduced it: the window's own copy is now needed by every command, and when it is damaged or missing nothing tears the environment down until a person repairs it by hand, with no instruction. The person is told at every tick.

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present | Problem, done-when, decision and scope are there; the test and measurement plans are inside done-when 8 |
| Decision section: every concern cited or answered | yes; attempt 3's limit and the rule for kinds with no label are Alexis's comments on the issue |
| Definition of done names artifacts; Documents present | yes, item 9 |

**Grade:** usable as is.

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| The window | `internal/train/`, `cmd/factory/main.go` | yes |
| Declaration, schema, pin | `deploys.yaml`, `schemas/environment.schema.yaml`, `scripts/tests/artifact-check.test.sh`, `factory.yaml` | yes |
| Documents | ADR-002, `docs/ADOPTING.md`, `stages/verify.md`, `standards/artifacts.md`, `docs/work/267/` | yes |

No context packet was handed over, so "predicted" means done-when 9 and the scope. Attempt 3 is meant to change provenance only. Its new code, as the spec describes it, stays inside that.

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `04cd492`, attempt 1 | `docs/work/267/red-1.log` | not checked: no history in the handed set |
| `d717dbd`, attempt 2 | `docs/work/267/red-2.log` | not checked |
| `9e55143`, attempt 3 | `docs/work/267/red-3.log`: 13 tests fail on attempt 2's code, those for P1 and P2 among them; then 36 changes, 34 caught. The counts match the PR body | not checked |

`go vet` and `go test -race` on `./internal/train` and `./cmd/factory` pass on a copy of the head in the pinned Go image. The handed gate log ends in PASS for this head, and its six CI checks passed.

## P1 and P2, reproduced

Attempt 2's code isn't in the handed set. Its behaviour was put back on a copy of the head: the label check off, the comparison with the window's copy off. The same probes then ran on the untouched head.

| Case | With attempt 2's behaviour | On this head |
|---|---|---|
| P1 (a): `open` killed in its deploy, the first tick 14 hours later, a stranger's resource live | destroyed, exit 0 | nothing destroyed at three ticks, `record` and `close`: exit 3, named, notified at each tick, never added |
| P1 (b): the read after the deploy failed for 5 hours, then worked | destroyed, exit 0 | the same refusal |
| P2 (a): an earlier window's text put back over the open one | torn down hours early | refused before any command ran, notified. With only the comparison off, the label still refuses it: two independent guards |
| P2 (b): `window: null` put back, other settings | the job removes itself, silent | refused, the job stays, notified |
| P2 (c): the same with `open` | opens over the first window | refused |

**Ways around the fix that were tried, all on stand-ins:**

| Try | Result |
|---|---|
| Two live rows with one name, one with the label and one without | refused |
| Ten odd rows: empty label, empty name, a fourth column, a label in capitals, spaces or a carriage return around it, another first word, an empty line, spaces for tabs | all refused; nothing destroyed |
| A name added to the manifest's list by hand | refused without the label; destroyed with it, which is right, but see Q3 |
| A timer of an earlier window; a manifest with another deadline, start, commit or settings | refused (the PR's own tests, run here) |
| `open` or `close` killed between the copy and the manifest | `open` refuses, the next tick or `close` clears it when nothing is live, and a new window opens |
| The copy cut, empty or gone | refused by every command: safe, but Q1 |
| The copy gone, no window in the manifest, other settings | the job removes itself: Q2 |
| Something made by hand between `open`'s look and its deploy, which then labels it | destroyed: Q5 |

## Earlier findings at this head

| # | State | How it was checked |
|---|---|---|
| F1 to F7 | fixed | The tests that hold them pass here, and the code was read. F1 and F4 now also hold for a stranger's resource. What is left of F1 is P3 |
| N3 to N7 | fixed | By reading, and the tests |
| N1 | open, as review 2 described it | A window with no owner: the check removed, every test still passes. The other two weren't run again |
| N2 | open, as described | One added comment line in the settings file: `close` refuses and asks for the old file, of which only a digest is kept |
| P1, P2 | fixed | above |
| P3 | open, as described | Real runner. (a) A step under `timeout`: `Stop` says "stopped" and the step finishes its work later. (b) A script that uses descriptor 3: `Stop` finds nobody and the step goes on. (c) Containers: not run. ADR-002 item 7 now states (a) and (c). One thing is better: what such a deploy makes late carries the old label, so the next window can't take it for its own |
| P4 | open, as described | (a) An empty `deploying.json`: `tick`, `close` and `record` refuse, and the stated way out, `record`, is refused too. (b) A cut row in the events file after a dead session: `close` refuses. ADR-002 accepts (a) and doesn't mention (b) |
| P5 | fixed | `status` exits 3 for a manifest that doesn't show the open window. What is left is Q6 |
| P6 | fixed | The three links hold full commit ids. They weren't opened |
| P7 | open; (c) is a little worse | (a), (b), (d) and (e) reproduced as described. (c) The refusal now names a stranger's resource twice, so with one ordinary name on the pilot the next step starts at byte 209 of a notice cut at 200 |
| P8 | open, one of fourteen closed | The copy kept after a close has a test now. Eleven of the others were made again and every test passes. Two weren't run again: the hold file not removed, and `idle`'s fallback commit. The spec is right that the first two, settings and checkout, can no longer add a stranger's resource to the record |

## Claims checked against the diff

| Ticket claim | Where it holds | Result |
|---|---|---|
| 1. `open` refuses, records, arms, then deploys; stopped at its limit | `open.go`, `launchd.go` | holds, except a step outside the process group (P3) |
| 2. Nothing before the deadline; tears down after it with no session | `teardown`, `current` | holds; not with a damaged bookkeeping file (P4, Q1) |
| 3. Destroys only what is recorded, in the dev project; else names, notifies, retries | `live`, `teardown`, `record` | holds, given a `live` list that tells the truth |
| 4. Closes only when proven empty | `teardown`, `idle` | holds at that moment; not when a deploy still runs (P3) |
| 5. One event per deploy attempt | `event` | holds, except the case in Q7 (a) |
| 6. `status`, `join`, `record`, `close`; cost | `cmd.go`, `open.go` | holds |
| 7. No dependence on the clone | `job`, `atCommit` | holds |
| 8. Tests, red then green, a live run | the logs | holds; the paid window is pending, as the PR says |
| Attempt 3: label from creation, both record and label, armed id must be current | `env`, `live`, `current` | holds on the factory's side. The label itself is the target repo's part, in realtime-messaging-platform#160, not in this pull request |

`live-3.log` shows what the PR body says of it. It ran the binary of `3188b59`, not of the head; the log says so and names the one later change, which couldn't be checked without the history.

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 to 7 | as above | the table above | partly (P3, P4, Q1) |
| 8 | Tests and the live run | `red-3.log`, `green-3.log`, `live-3.log` | yes |
| D | ADR-002, `stages/verify.md`, `standards/artifacts.md`, `docs/ADOPTING.md`, `--help` | all in the diff | present; small differences from the code in Q3 |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | |
| L2 A PR claim without a link | no | the gate's local run says why it has none |
| L3 Reading outside the handed set | no | |
| L4 Go skill | no | departures carry a reason |
| L5 Terraform skill | no | no Terraform |

## Findings

"Reproduced" means a Go test on a copy of the head, in the pinned image, with stand-in commands. No cloud command, `launchctl` or real window was run. Earlier findings are in the table above; only new ones are here.

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| Q1 | important | other | **A damaged or missing `window.yaml` stops every teardown, and nothing says how to get out.** Attempt 3 makes every command compare the manifest with this copy first. The file is written in place, at every save, the one right before the teardown included. Cut, empty or gone, it makes `tick`, `close`, `record` and `status` refuse. The manifest still holds the whole window. The messages say "can't be read" or "an older text of the manifest looks like this", and no next step, though the spec's answer to N2 says that each refusal has one. With no window open, an empty copy blocks `open`, `close` and every tick in the same way. It is P4's kind of failure in a second file, and one that attempt 2 didn't have: there the copy was never read. ADR-002 accepts it for `deploying.json` only. Refusing is right; leaving no way out isn't. It costs money, it destroys nothing, and the timer tells the person every five minutes | `window.go` (`save`), `recover.go` (`current`). Reproduced: a cut copy, a missing one, and an empty one with no window: exit 3 for each command, no command run. The manifest's window block copied into the file by hand: the next tick tears down. Not reproduced: a crash that leaves the file cut; the time in which it can happen is very short | open. Write the copy beside itself and rename it, as `save` already does for the manifest. Name the way out in both messages: check that the manifest's window is the open one, by its id in the timer's own arguments, then copy its block into the file. Add the file to the ADR's accepted line |
| Q2 | nice-to-have | fail-open | **With the copy gone as well, P2 (b) is still there.** No window in the manifest, no copy, and other settings: the job reads another project, finds it empty and removes itself. Exit 0, nobody told, the first environment stays up. ADR-002 item 6 says that this read uses the window's own settings; that needs the copy. It takes three mistakes at once, and no path in the code removes the copy while something is live | `recover.go` (`current`, `idle` with `kept` nil). Reproduced. With the settings unchanged it refuses, as it should | open. Give the job the settings' digest beside its window id, and have `idle` compare it |
| Q3 | nice-to-have | docs-code-mismatch | **Three sentences say more than the code does.** (a) ADR-002 item 6 and the spec: a manifest that differs is refused by every command. `pending` doesn't compare: with an earlier text put back it prints "window: none open" and exits 0 while the environment is up. (b) `standards/artifacts.md`: the teardown "refuses one that differs". The resource list, the owner and the riders aren't compared, so a name added by hand is taken as recorded. The label still has to be there, so nothing of anybody else's is destroyed. (c) The spec: "ADR-002 now states P3 and P4". P4 (b) and P3 (b) aren't in it | `cmd.go` (`pending`), `recover.go` (`current`). (a) and (b) reproduced; (c) read | open. Correct the sentences, or have `pending` print the refusal and `current` compare the list |
| Q4 | nice-to-have | other | **A setting's value that occurs inside the window's label makes the window refuse its own resources.** Values are replaced in the live list before the label is compared. With a value of `2026`, every label comes back changed, everything is "not this window's", and no teardown ever runs. It fails to the safe side, and `open` says so right after the deploy | `window.go` (`inventory`, `live`). Reproduced | open. Compare the label before replacing values, or leave the third column as it is |
| Q5 | nice-to-have | other | **The label says who labelled a resource last, not who created it.** `open` reads what is live, then what is expected (up to 10 minutes), then deploys. Something made by hand in between, under a name the deploy uses, is destroyed at the limit if the deploy adopts it and labels it. On the factory's side the contract is "everything it creates", so whether this can happen depends on the target repo's deploy: a tool that updates what it finds can do it, one that refuses an existing name can't. That is why it isn't ranked as a safety finding here. The time is short and one person uses the project | `open.go` (`open`). Reproduced with a stand-in deploy that labels what it finds | open. Say in `docs/ADOPTING.md` that the deploy must refuse to label what it didn't create, check it in the review of realtime-messaging-platform#160, and read `live` again right before `up` |
| Q6 | nice-to-have | other | **Before the limit, a stranger's resource found after a dead session is told once and then forgotten.** The tick that finishes the record notifies and exits 3. The next tick passes and removes the stored refusal, and `status` never shows one before the limit: exit 0, no word of it, until the teardown refuses hours later. The history in the manifest has the line | `recover.go` (`remember`, `finish`), `open.go` (`status`). Reproduced | open. Print the refusal in `status` whenever there is one, and keep this one until the resource is gone |
| Q7 | nice-to-have | other | **Small ones.** (a) `open` killed in its deploy, the manifest put back to no window, nothing live: the tick drops the note and the window closes with no deploy event and no line in the history. (b) `status` takes no lock, so during a save it can read the copy and the manifest from two moments and refuse for no reason. (c) A copy that exists and can't be opened: the check removed, every test passes | (a) reproduced; (b) read; (c) a change on a copy: `recover.go` (`current`) | open |

**Safety.** P1 and P2 are the safety findings, and both are fixed. None is open. Q1, Q4 and Q6 cost money or attention. Q2 leaves an environment up and destroys nothing. Q5 is explained in its row.

**Never worse than `main`.** Nothing is. `main` has no window command. `pending` gives the same answers, and it now requires the new fields of an open window, which only `factory train` writes.

## Read scope

Only the handed set.

## Not checked

- `launchd`, `caffeinate` and `osascript` themselves; whether a notification shows on this macOS.
- The pilot's scripts: whether the label is on everything from its creation, how the Terraform state is stamped, whether its `live` list tells the truth, and whether its teardown deletes anything that list doesn't show. The whole guarantee rests on them.
- The history, the red commits' order, and the links.

## Raise the bar (not blocking)

- Give the repo's teardown the list of names it may destroy, so it can compare it with its own plan.

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings: no, P3, P4 and Q1 are open
- [ ] Every document in the definition of done updated and matching the code: except Q3
- [ ] Head still green after this commit

## Changelog

| Date | Change |
|---|---|
| 2026-12-27 | Review attempt 3 of PR #270 against #267. |
