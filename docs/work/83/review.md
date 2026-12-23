---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#83
created: 2026-12-23
attempt: 2
verdict: fail
safety: []
findings:
  - {id: N1, severity: important, kind: docs-code-mismatch, status: open}
  - {id: F4, severity: nice-to-have, kind: test-gap, status: open}
  - {id: N2, severity: nice-to-have, kind: fail-open, status: open}
  - {id: N3, severity: nice-to-have, kind: docs-code-mismatch, status: open}
---

# Work item 83: review against the ticket

**Spec source:** issue #83, as `spec.md` in the handed set. **Diff:** PR #237, `main...a24973db1a74c39441bc2009f45cacea4a20c3a6`.
**Reviewer:** Claude Opus 5.6, 2026-12-23, fresh context, the handed set and the tool's public source. **Attempt:** 2

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | Yes; the context is in Problem and Scope |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | The handed spec still says `needs-human-approval` for the tool. The PR body links Alexis's answer, and this review was given the decision as settled |
| Definition of done: each item tagged and naming an artifact; Documents row present | Yes |

**Grade:** usable as is.

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| `internal/mutationreport` | 3 Go files, 1 test file, 2 recorded outputs | yes |
| `scripts/mutation-report.sh` and its suite | 2 | yes |
| `cmd/factory/main.go`, `factory.yaml` (pin 0.33.0) | 2 | yes |
| `ci.yaml`, `run-tests.test.sh` | 2 | declared exception in the PR body |
| `stages/verify.md`, `templates/verify-report.md`, `docs/ADOPTING.md` | 3 | yes, row D |
| `docs/work/83/red-1.log`, `red-2.log` | 2 | yes |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `95ddab3` | `docs/work/83/red-1.log`: the unit tests don't build; 12 of the 14 end-to-end checks fail | Not checkable here: the handed set has no git history |
| `c4e221c` | `docs/work/83/red-2.log`: 7 unit tests and 3 of the 17 end-to-end checks fail on attempt 1's code | Same |

## Findings of review 1

| # | State | Why |
|---|---|---|
| F1 | fixed | The top folder is resolved first and used for every git call. `TestWhatCountsAsChanged` uses the real git and fails without the fix; the end-to-end suite has the subfolder case too |
| F2 | fixed for every instance it listed | `go list` in the container names the built files, and `.git/info/attributes` in the scratch clone brings back a file with `-diff`. Covered by `TestEveryGapIsNamed` and the end-to-end cases `gaps`. A different group of unmutated files is still left out: N1 |
| F3 | fixed | (a) has a stated "no link" reason, (b) links the checks on the head |
| F4 | open in part | The listed gaps have tests now, except a `docker kill` that can't start. More are listed under F4 below |
| F5 | fixed | The kill's exit code is read; `TestKillThatFails` fails without it. The download has its own `timeout`, also tested |
| F6 | fixed as a stated limit | Half the usual CPU share; the help text and the PR body say there is no memory or process limit |
| F7 | fixed | The sentence is now true for removed lines, renames and deletions; tested with the real git |
| F8 | fixed | (a) The suite looks only for containers named after its own runs' process ids. (b) `public` replaces the scratch, repo and home paths; tested |

## Claims checked against the diff

| Claim | Where it holds | Result |
|---|---|---|
| "A changed Go file that no mutant was made of is named, with the reason" (PR body, Summary) | `parse.go` (`gaps`) | **does not hold: N1** |
| A stopped or failed run never reads as finished | `report`, `parseText`, `parseJSON`; `TestNotRun`, `TestStoppedSaysSoAndListsWhatItHad` | holds |
| The release is pinned by SHA-256 for both architectures and checked on every use | `tool.go` (`fetch`) | holds; both sums match the archives and `checksums.txt`, downloaded for this review. Either check removed: a test fails |
| Mutants run with no network; writable are only the build cache and the run's own folder | `mutationreport.go` (`report`, `container`); `TestContainers` | holds |
| The container that has a network runs none of the repo's code | `go mod download`, source mounted read-only | holds |
| The nested shell script is quoted correctly; a `go list` that fails ends the run | `script`, run as it is in the pinned image | holds: exit 1 on a file that doesn't parse, exit 124 at the limit, a non-ASCII file name read correctly |
| Live numbers for #232, #226 and the stopped run | `checks/live-3-232.log`, `checks/live-3-226.log`, `checks/live-2-192.log` | match the PR body. The last log names a commit, not a pull request, so "#206" isn't checkable here |
| `test-linux` runs the suite with the real gremlins | the gate log: 17 passed, 0 failed | holds locally; CI itself isn't in the handed set |
| The whole suite passes on macOS | `checks/native-macos-a24973db1a74c39441bc2009f45cacea4a20c3a6.log` | holds |

**The writable build cache:** Go keys its entries by content, and gremlins runs tests with `-count=1`, so an earlier run's result is never taken as a verdict. Spoiling it takes code that writes there on purpose, outside the `mistakes` class. No finding.

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | Prints the section for a merge within 10 minutes | the live logs, 42 s and 215 s | yes |
| 2 | An unfinished or failed run never reads as clean | the tests above | yes. N1 is about a finished run |
| 3 | Version and both SHA-256 in the code, checked before unpacking | `tool.go` and its test | yes |
| D | Documents: `stages/verify.md`, `templates/verify-report.md`, `docs/ADOPTING.md` | in the diff; they match the code | yes |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | |
| L2 A PR claim without a link to its source | no | each claim has a link or a stated reason; one is false: N1 |
| L3 Reading outside the handed set | listed below | Read scope |
| L4 Go that breaks a rule of the Go skill | no | |

## Findings

None of these is on `main`: the command is new. None is a safety finding.

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| N1 | important | docs-code-mismatch | **A changed file that is built, but in which gremlins finds nothing to mutate, is left out of a finished report without a word.** The PR body promises the opposite: "A changed Go file that no mutant was made of is named, with the reason". The comment on `gap` in `parse.go` says the same. `gaps` names only files that aren't built, or that gremlins didn't read. The sentence "No mutant could be made of the changed lines, so this says nothing about their tests" appears only when the whole run has no mutant. So one mutated file next to several unmutated ones reads as if all were looked at. **It happens on #232, the PR body's own example:** `internal/prompt/prompt.go` changed in 4 places and got no mutant, and the report doesn't mention it. `TestFinished` leaves that file out of its list of changed files, so it doesn't show | `testdata/finished.json`: `prompt.go` is under `diff.files`, `walked: true`, with no entry under `files`. `checks/live-3-232.log` doesn't name it. With `prompt.go` added to the changed files of `TestFinished`: exit 0, "Finished", 31 mutants, not named. With the pinned binary on a small module, the same for a file that only joins strings and one that only returns a constant or makes a call | open. Name such files ("nothing in its changed lines to mutate"), or correct the PR body's sentence and the comment. The first is better: the reader needs to know |
| F4 | nice-to-have | test-gap | **Guards that can be removed with the unit tests still green,** and that by reading the end-to-end suite doesn't cover: (a) the refusal when `docker kill` can't start (from review 1); (b) `context.WithoutCancel` for the kill: without it a real interrupt can't run `docker kill`, and the fake docker doesn't notice; (c) "the limit passed before the first mutant", and the 1 s floor of the download: without them `timeout` gets 0, which means no limit; (d) `!r.stopped` in `gaps`: without it a stopped run calls every built file unread; (e) the error for a missing `built.txt`; (f) the `CgoFiles` part of `go list`; (g) `--no-relative` and `--no-ext-diff`; (h) the removal of the scratch folder; (i) `--cpu-shares` and `GOMAXPROCS` | each removed by hand in a copy, then the package's tests run | open |
| N2 | nice-to-have | fail-open | **A stopped run drops the lines a `//nomutant:` comment holds back.** gremlins prints them as `SKIPPED`, with no reason, like the lines outside the diff, and `parseText` passes over every `SKIPPED`. A finished run does list them ("skipped (suppressed)"). The stopped section says its lists are incomplete, but its count of mutants without a verdict doesn't include these. The help text doesn't mention the comment | `parse.go` (`parseText`, the `statusSkipped` branch); the pinned binary's output for such a line | open |
| N3 | nice-to-have | docs-code-mismatch | **A file can be mutated and also named under "Changed, not mutated".** `go list ./...` leaves out folders that `go.mod` lists under `ignore`; gremlins mutates them. This repo has no such line | the container's script on a module with `ignore ./skipped`: `skipped/k.go` has a mutant in the report and isn't in `built.txt` | open |

## Read scope

| Source | Why read | Relied on (finding or verdict) |
|---|---|---|
| gremlins v0.10.1: its release archives, `checksums.txt` and source, at https://github.com/go-gremlins/gremlins/tree/v0.10.1 | to check the pins, and what the tool reads, skips and prints; allowed by this review's brief | yes: N2, N3. N1 stands on the handed set alone |

**Run for this review,** in the pinned Go image: the package's tests with `-race` and `go vet` (pass); about 45 hand-made changes to the code, one at a time (F4); one test of this review's own (N1); the container's script with the pinned arm64 binary on a small module, three times: finished, stopped at 2 s, and with a file that doesn't parse. Not run: `scripts/mutation-report.sh` and its end-to-end suite, which need Docker from the host.

## Raise the bar (not blocking)

- An interrupt between docker's create and start can leave a container that never ran; "is not running" then counts as ended, and the section says it was killed. Removing it by name would cover that.
- "All of it is under the limit", on the container's script, isn't true of the copy before `timeout`. The outer limit covers that one.

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings: N1 is open
- [x] Every document in the definition of done updated and matching the code
- [ ] Head still green after this commit

## Changelog

| Date | Change |
|---|---|
| 2026-12-23 | Review attempt 2 of PR #237 against #83. |
