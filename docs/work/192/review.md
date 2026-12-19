---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#192
created: 2026-12-19
findings:
  - {id: F1, severity: important, kind: fail-open, status: open}
  - {id: F2, severity: nice-to-have, kind: fail-open, status: open}
  - {id: F3, severity: nice-to-have, kind: test-gap, status: open}
  - {id: F4, severity: nice-to-have, kind: claim-without-proof, status: open}
---

# Work item 192: review against the ticket

**Spec source:** issue #192 (with #191 folded in), its design comment, the native macOS findings of 2026-12-15 and Alexis's attempt-3 approval of 2026-12-19 (`spec/`; no ticket template version). **Diff:** PR #206, `main...b525956cb4e608a23c7a436bb87bdc1b321a7250`; under review: attempt 3 only, `409f4f4..b525956` (`diff-attempt3.patch`).
**Reviewer:** fresh-context reviewer child, 2026-12-19, context given: the handed set only (spec, PR body, both diffs, head tree, reviews 1 and 2, gate, red, native macOS, kill-50, Linux count-30, CI and procps reproduction logs, the review stage, lenses, hooks-and-checks standard, review template, deny patterns). **Attempt:** 3

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | Unchanged since review 2 (its F9): problem, reproduction, Done when and design present; no decision table, no measurement plan. Attempt 3's scope is stated precisely in `spec/attempt3.md` (three items, out-of-scope list). |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | Attempt 3 is approved by Alexis (2026-12-19, with the issue-comment link). Nothing awaits approval. |
| Definition of done: each item tagged and naming an artifact; Documents row present | Attempt 3's three items each name a checkable artifact (a table test, the four tests, a 50-run native log). No Documents row; attempt 3 changes no user-facing document. |

**Grade:** usable as is for attempt 3. Every scope item can be checked against the diff and `checks/`.

## Diff stat

Attempt 3 (`diff-attempt3.patch`, 6 files):

| Area | Files | Inside the predicted set? |
|---|---|---|
| ps age parsing | `internal/procsweep/procsweep.go` (+53 −15: `parsePS` split out of `list`, new `etimeRE`, `parseEtime`, `procpsStartedDuringRead`), `procsweep_test.go` (+81 −10: `TestParseEtime` table, `TestParsePS`) | yes (scope 1) |
| Test seam | `internal/runattempt/runattempt.go` (+17 −9: `Opts.HardAfter`, threaded through `launch` into `runWatched`; nil keeps the real timer) | yes (scope 2; product code, test-only seam, production never sets it: `grep HardAfter` finds only the field, the pass-through and two test assignments) |
| Kill tests | `internal/runattempt/clock_test.go` (+15 −6), `sweep_test.go` (+60 −1: `pidTo`, `waitFile`, `firedTimer`) | yes (scope 2, 3) |
| Sandbox test | `internal/sandbox/sandbox_test.go` (+12 −2: `sameSet`) | yes (scope 2, `TestReviewerFragment`) |

Nothing outside the scope; #209 is untouched.

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `492c482` (per the PR body) | `checks/red-execute-3.log`, first block: `TestParseEtime` fails on `60:00`, `60:59`, `99:59` ("out of range") and `100:00` ("is not dd-hh:mm:ss with the day and hour parts optional"); `TestParsePS` "can't read the ps line \"712 60:00\""; `TestWatchdogKillsGroup` and `TestWatchdogKillsBashSession` "the hard deadline never fired" | yes, by the log's own label ("base 409f4f4 + test changes and stubs"); the commit sha itself is not in the log (F4) |
| `3491942` (per the PR body) | same log, second block: `TestParseEtime` and `TestParsePS` refuse `441077234-00:18:40` ("is not mm:ss, hh:mm:ss or dd-hh:mm:ss") | yes, by the log's text; sha not in the log (F4) |
| (none) | `TestCancelStopsGroup`, `TestReviewerFragment`: the log notes they pass with their test changes alone; their red is `checks/native-macos-409f4f4….log` (both FAIL on 409f4f4) | n/a: test-only fixes, red shown on the base |

## Claims checked against the diff

| Attempt-3 claim (PR body, code comments) | Where it holds | Result |
|---|---|---|
| `parseEtime` reads `mm:ss` with minutes of any count, `hh:mm:ss`, `dd-hh:mm:ss` (hours 0-23 with days) | `procsweep.go` `etimeRE`, `parseEtime` switch; `TestParseEtime` rows `59:59`, `60:00`, `60:59`, `99:59`, `100:00`, `1:00:00`, `01:00:01`, `23:59:59`, `24:00:00`, `1-00:00:00`, `104-23:54:49`. My probe (copy in `out/scratch/mod`, `go test -run 'TestParseEtime|TestParsePS'`): ok | holds |
| Anything else is an error that names the raw value | refusal rows each checked for `strconv.Quote(in)` in the error; `TestParsePS` checks the ps-line error names the line. Probe: `106752-00:00:00` and `999999-23:59:59` are accepted with a wrapped, negative duration (F1); `1:5:00`, `000060:00` accepted (F2) | does not hold for day counts 106,752-999,999 (F1) |
| "each part at most six digits so no value overflows" (`etimeRE` comment) | `time.Duration` overflows past 106,751 days; six digits of days reach 999,999 | does not hold (F1) |
| ps line error says why the line was refused (`parsePS`, split out of `list`) | `parsePS`: field count, pid, and `%w` of the etime error; `list` now only runs ps and passes `now` (taken after `Output`, as before) | holds |
| `Opts.HardAfter` (nil is the real timer) lets a test fire the hard deadline on an event | `runWatched`: `hardAfter != nil` uses its channel, else `time.NewTimer` with `defer t.Stop()`; the real path is unchanged otherwise; `launch(...0, 0, nil)` for the no-clock path | holds |
| Kill tests fire the deadline, or cancel, once the stub's pid file exists, written whole by a rename | `pidTo` (`echo $! > p.tmp && mv p.tmp p`, same folder, so an atomic rename); `afterReady`/`firedTimer.after` waits on `waitFile`; `TestCancelStopsGroup` cancels from a goroutine after `waitFile` | holds; but a `waitFile` timeout still fires the deadline (F3a) |
| `TestReviewerFragment` compares the lists as sets, since the order of a path's two spellings follows which one exists | `sameSet`: sorted equality plus no duplicates in `got`; `spellings` in `sandbox.go` returns the as-written spelling first, so the order depends on `EvalSymlinks`' result | holds (the vendor claim "the sandbox reads each list as a set" is not checkable in the handed set; not relied on) |
| procps-ng 4.0.4 prints the fixed value `441077234-00:18:40` for a process that started after ps took its time; read as age 0; any other day count past six digits still refused | `checks/ci-50523048087-go-fail.txt` (the CI refusal), `checks/procps-repro-output.txt` (3 of 3000 listings, all this value, just-forked `sh`/`sleep`); exact-string match before the regex; `441077235-00:18:40` and `441077234-00:18:41` refused in the test | holds; see the judgement below |
| "on amd64 and arm64 alike" | the repro output says arm64; the CI log line names no architecture | not shown in the handed set (F4d) |
| Kill tests 50 of 50 native on `b525956` (and on `ae788bf`) | `checks/kill50-b525956….log` and `kill50-ae788bf….log`: "kill50: 50 of 50 passed, 0 failed", loop over the six kill tests with `-race -count=1` | holds |
| Native `go test -race -count=1 ./...` on `b525956`: every package ok | `checks/native-macos-b525956….log`: every package `ok`, no `FAIL` line (grep count 0) | holds |
| Same tests `-count=30` in the go container with `--init`: ok | `checks/linux-kill30.txt`: one `ok internal/runattempt 90.817s` line, no head, filter or count recorded | not shown in the handed set (F4a) |
| `gate-check.sh` PASS on `b525956` | `checks/gate-b525956….log` last line | holds |
| CI on the head | `checks/merge-checks-b525956.log`: 6 passed, 0 failed | holds |

### The procps placeholder read as age 0: right and safe

**Where the value comes from (my derivation from the numbers; procps source is not in the handed set).** 2^64 / 100, as a double, is exactly 184,467,440,737,095,520 s. That is 2,135,039,823,346 days and 1,120 s, and the day count modulo 2^32 is 441,077,234: so `441077234-00:18:40` is an unsigned wrap of a small negative tick difference, divided by USER_HZ (100 on Linux), with the days printed as a 32-bit value. Doubles at that size are 32 s apart, so every negative age under about 12 s prints the same string. That fits the observations (CI and local Docker, different boot times, identical value) and explains why an exact match is enough. A larger negative age would print a different value, which is still refused (fail closed, K1).

**Reading it as age 0 is right.** The process started after ps read the clock and before ps exited. `list` takes `now` after `Output` returns, so the computed start, `now`, is at or after the true start, late by at most the ps run. That is the direction the design already assumes for the 1 s etime truncation (review 2: "the computed start is at or after the true start").

**It can't make the sweep kill a non-child process.** A late date can move a process *into* a span only across the span's `from`, the record's time, less 2 s slack. That needs a process of session S that started before S's record by more than 2 s. Two things rule that out. The prefix records before it execs anything, so nothing in S starts before the record. And a session id can't become a new session while the old session S still has members (the kernel keeps the pid allocated while it is anyone's session id, and setsid refuses an existing group id; my own kernel knowledge, consistent with review 2). If the placeholder process is the *leader* pid of a recorded session, it started after this read's records were read (`observe` reads records before ps), so it is not the recorder. It is correctly seen as reused (`st.After(from+5s)`) once the record is over 5 s old. `until` is then late by at most the ps run, the same class as review 2 F3(a), and no worse than the existing 1 s truncation.

**It can't make the sweep skip one that is the child's.** A late date can move a process *out of* a span only past `until`. An `until` set by an earlier read predates this process's true start, since the process started during this read's ps. An `until` set by this same read is `now + slack`, after `now`. `p.start.Before(launched - slack)` is false for `now`. So no child process is skipped because of the placeholder.

**Conclusion:** the reading is right and safe. The only residual risk is a different placeholder value, from a negative age over about 12 s or another procps build. That fails closed: the attempt is refused with exit 3 and an error naming the line. It costs reliability, not safety.

### Timing assumptions left in the four tests

- `TestWatchdogKillsGroup`: the readiness is real (the pid file is written after `sleep 30 &`). What is left is `el > 3 s` from the fired deadline to `Run`'s return. That bounds the property under test (SIGTERM, 300 ms grace, sweeps), not a start-up guess. Acceptable.
- `TestWatchdogKillsBashSession`: the pid file is written by the Bash line after the prefix recorded its session (the prefix records before exec), so the sweep's own `observe` sees the record, and the sleep's start is at or before the sweep's `now`, inside the span. No wall-clock assumption is left besides `gone`'s 2 s poll (#191, unchanged).
- `TestCancelStopsGroup`: the cancel follows the pid file. Nothing else is timed except `gone`.
- `TestReviewerFragment`: not a timing test; the order comparison is gone.
- In all three kill tests, `waitFile` gives up after 30 s and the deadline or cancel then fires anyway (F3a). That is a bound against a hang, not a timing assumption on the happy path.

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | ps age parsing reads every form, with a table test of real outputs and the edges 59:59, 60:00, 99:59, 1:00:00, 1-00:00:00; an unreadable age fails closed naming the raw value | `TestParseEtime` (all five edges present, plus real macOS and procps rows); refusals checked for the quoted raw value | partly: day counts 106,752-999,999 are misread, not refused (F1) |
| 2 | The four native failures get real synchronization, not longer timeouts | pid-file readiness via `pidTo`/`waitFile`, `Opts.HardAfter`, cancel on readiness; `sameSet` for the ordering; no timeout lengthened in the diff | yes |
| 3 | Kill tests 50 of 50 native passes | `checks/kill50-b525956….log` | yes |
| D | Documents: none named for attempt 3 | No user-facing text describes the etime forms (`grep` of head for `etime`/`mm:ss` outside the code finds only the earlier reviews). The `run-attempt` help's "ps unreadable" still matches. | yes |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types in the attempt-3 diff |
| L2 A PR claim without a link to its source | no (borderline, listed in F4e) | PR body, attempt-3 bullet: the reproduction "3 of 3000 listings" shares a sentence with the CI run link but has no `(no link: ...)` of its own |
| L3 Reading outside the handed set | no | see Read scope |

## Public artifacts

`pr-body.md`: `PUBLIC_ARTIFACT_DENY_FILE=deny.txt scripts/public-artifact-check.sh` (head's script, on a copy in `out/scratch`): "clean (1 input(s), 17 patterns)". A grep for a wiki-link opener, `/Users/`, `/private/` and `/tmp/` finds nothing. Local artifacts are marked `(no link: local artifacts)`.

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important | fail-open | **A day count of 106,752 to 999,999 is accepted and misread, not refused.** `etimeRE` allows six digits of days, but `time.Duration` holds at most about 106,751 days. `time.Duration(d)*24*time.Hour` wraps silently, so a ps age of 106,752 days or more reads as a large *negative* age, and the process's start is dated about 290 years in the future. The comment "each part at most six digits so no value overflows" is false, and the attempt-3 promise "an age that still can't be read keeps failing closed with an error that names the raw value" is not kept for these values. No refusal row covers them. **Not a safety finding:** no ps output seen (macOS, procps, or the procps placeholder, which is nine digits and matched exactly) produces such a value, so it is not reachable on factory-produced input. A misdated process is still signalled only if its session is recorded. As a leader, it would close its span, which is a miss, not an extra kill. | Probe against head's `parseEtime` (`out/scratch/mod/internal/procsweep/probe_review_test.go`): `"106752-00:00:00" -> -2562047h34m33.7s err=<nil>`, `"999999-23:59:59" -> -1620477h52m49.5s err=<nil>`, `parsePS(" 5 200000-00:00:00")` accepted with a start in the future. Hours (≤999,999 h) and minutes don't overflow. | Open. Allow at most five digits of days and refuse `d > 106751`, or check `d*24+h` against `math.MaxInt64/time.Hour`. Add `106752-00:00:00` and `999999-23:59:59` to the refusal rows, and fix the comment. |
| F2 | nice-to-have | fail-open | **Shapes ps never prints are accepted (K1: accept only the shapes you know).** Three instances. (a) `parsePS`'s pid uses `strconv.Atoi`, so `+5` reads as 5 and `-0` as 0 (the `pid < 0` check doesn't catch a sign). (b) In `hh:mm:ss`, minutes may be one digit (`1:5:00` reads as 1 h 5 min), while seconds need two. (c) Zero-padded over-long parts (`000060:00` reads as 1 h). Each reads to the value the text means, so nothing is misdated; the cost is only a looser contract than the comment's "a sign, a space or any other text" is an error. | Probe: `1:5:00 -> 1h5m0s`, `000060:00 -> 1h0m0s`, `parsePS(" -0 00:05\n +5 00:05")` accepted as pids 0 and 5 | Open. Match the pid with `^[0-9]+$`; require two-digit minutes when an hour field is present; optionally refuse leading zeros past two digits. |
| F3 | nice-to-have | test-gap | Two instances. (a) `waitFile` returns false after 30 s, but `firedTimer.after` and `TestCancelStopsGroup`'s goroutine ignore the result and fire, or cancel, anyway. A stub that never writes its pid file is then reported as a `readFile` failure, or as a kill that "worked", not as "the stub never got ready". `firedAt`'s "never fired" can only catch a `HardAfter` that was never called. (b) `firedTimer.after` ignores the `hardIn` it is given, so `TestWatchdogKillsGroup` and `TestWatchdogKillsBashSession` no longer check that the watchdog's deadline is the hard limit. Before attempt 3, `TestWatchdogKillsGroup`'s "took ≤3 s from start" did. Only `TestItemLimitParks` (real timer) checks it, coarsely: it fails only if hard comes after the stub's 30 s sleep. | `sweep_test.go` `waitFile`, `firedTimer.after`; `clock_test.go` `TestCancelStopsGroup`; diff-attempt3 removes `start := time.Now()` and the bound from launch | Open. Record `hardIn` in `firedTimer` and assert it is close to the configured hard limit; have `after` report a `waitFile` timeout (a field read by `firedAt`, which then fails with "the stub never wrote its pid file"). |
| F4 | nice-to-have | claim-without-proof | **Some attempt-3 claims are not tied to their artifacts.** Five instances. (a) `checks/linux-kill30.txt` records no head, `-run` filter or count; it holds only `ok internal/runattempt 90.817s`. So the PR's "the same tests `-count=30` in the go container with `--init`: ok" can't be tied to `b525956` from it. (b) `red-execute-3.log` labels the red runs "base 409f4f4 + test changes and stubs" and by time, not by the red commits `492c482` and `3491942` the PR names. (c) The PR says the four `TestParseEtime` red failures were "out of range"; `100:00` failed with "is not dd-hh:mm:ss with the day and hour parts optional" (minor). (d) "On amd64 and arm64 alike": the CI failure line names no architecture; only the reproduction says arm64. (e) The reproduction "3 of 3000 listings" has no `(no link: ...)` reason of its own (L2 borderline). | `checks/linux-kill30.txt`, `checks/red-execute-3.log`, `checks/ci-50523048087-go-fail.txt`, `pr-body.md` attempt-3 bullet and Red first | Open. Put the head sha, command and count at the top of each log; name the red sha in the red log; correct (c); add `(no link: local reproduction)` to (e). |

No critical findings. One important finding (F1), not a safety finding: it is not reachable from any ps output in the item's threat class (`mistakes`), and it can't lose data, leak a secret, change repos destructively or get around a guard.

## Read scope

| Source | Why read | Relied on (finding or verdict) |
|---|---|---|
| Probes in `out/scratch/mod` (a copy of `head/`), run with the handed Go toolchain (`GOTOOLCHAIN=local`) | to check `parseEtime`/`parsePS` edges (F1, F2), and to run `TestParseEtime`, `TestParsePS`, `TestReviewerFragment` | yes (F1, F2). The `internal/runattempt` kill tests could not be run: their modules (`goleak`, `mvdan.cc/sh`, `yaml/v4`) need a download, and the network is out of bounds. The native and Linux logs in `checks/` are used instead. |
| My own arithmetic on the placeholder (Python, no files read) and my own knowledge of Linux pid and session allocation and USER_HZ | the placeholder judgement | supports the judgement; no finding rests on it alone |

Otherwise only the handed set. The probe test file is left in `out/scratch/mod/internal/procsweep/`: the delete guard refused to remove it, and it is inside `out/`.

## Raise the bar (not blocking)

- Read start times at full resolution: `/proc/<pid>/stat` starttime on Linux, `kinfo_proc` `p_starttime` via sysctl on macOS. That removes the etime text format entirely, including both attempt-3 defects (macOS `60:00`, the procps placeholder) and the 1 s slack, as review 2 F3 already suggests.
- Document the placeholder's mechanism next to `procpsStartedDuringRead`: 2^64/100 as a double, days modulo 2^32, the same value for any negative age under about 12 s. A later reader can then tell when the exact match stops being enough.
- Count how often the placeholder is read (a debug counter or a log line in the sweep error path), so a different placeholder on another procps build shows up as a known cause, not as an opaque exit 3.
- `TestParsePS` could add a line with leading and trailing blank lines, and an empty `ps` output. The empty output is refused today ("want a pid and an elapsed time"), which is right, but no test pins it.

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings (F1 important open)
- [x] Every document in the definition of done updated and matching the code (none named for attempt 3)
- [x] Head green: `checks/merge-checks-b525956.log` 6 of 6 passed; `checks/gate-b525956….log` PASS

**Verdict:** meets the landing condition (review attempt 3: nothing critical, no in-class safety finding), but it is not a clean pass: F1 is important and open. The three scope items hold, except the "fail closed on an unreadable age" half of item 1, for day counts of 106,752 to 999,999. Reading the procps placeholder as age 0 is right and safe.

## Changelog

| Date | Change |
|---|---|
| 2026-12-19 | Review attempt 3 of PR #206 against #192 (execute attempt 3, `409f4f4..b525956`). |
