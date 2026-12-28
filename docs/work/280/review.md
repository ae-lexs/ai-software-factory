---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#280
created: 2026-12-27
attempt: 2
verdict: pass
safety: []
findings:
  - {id: F1, severity: important, kind: fail-open, status: fixed}
  - {id: F2, severity: nice-to-have, kind: fail-open, status: fixed}
  - {id: F3, severity: nice-to-have, kind: fail-open, status: fixed}
  - {id: F4, severity: nice-to-have, kind: other, status: fixed}
  - {id: F5, severity: nice-to-have, kind: other, status: fixed}
  - {id: F6, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: F7, severity: nice-to-have, kind: test-gap, status: fixed}
  - {id: F8, severity: nice-to-have, kind: claim-without-proof, status: fixed}
  - {id: F9, severity: nice-to-have, kind: other, status: fixed}
  - {id: N1, severity: nice-to-have, kind: fail-open, status: open}
  - {id: N2, severity: nice-to-have, kind: test-gap, status: open}
  - {id: N3, severity: nice-to-have, kind: fail-open, status: open}
  - {id: N4, severity: nice-to-have, kind: fail-open, status: open}
  - {id: N5, severity: nice-to-have, kind: other, status: open}
---

# Work item 280: review against the ticket

**Spec source:** `docs/work/280/spec.md`. **Diff:** the pull request for #280, head `6ce01ea`, as handed in `diff.patch`.
**Reviewer:** a fresh Claude Code agent, 2026-12-27, given the spec, the PR body, the diff, the change since review 1, review 1 and the head's tree. **Attempt:** 2

**In short:** the false clean of review 1 (F1) is gone: with no room for temporary files the run ends NOT CLEAN. Eight of the nine findings are fixed, and F6 is fixed in part. No input that the real `docker compose` or `gcloud` is known to give was found that prints the CLEAN line wrongly. Five new points, all nice-to-have. The one to fix first is N1: a list that shows a name and is also incomplete gives only the name as its reason, and §9 then lets it be counted as looked at.

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present | Problem, outcome, threat class and out of scope. No test plan, measurement plan or decision section |
| Decision section | None; no open decision seen |
| Definition of done | No separate list; the six numbered outcomes serve as one, and outcome 6 names the document |

**Grade:** usable as is; the outcomes can be tested.

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| Script and suites | `scripts/teardown-check.sh`, `scripts/tests/teardown-check.test.sh`, one target in `scripts/tests/tmp.test.sh` | yes |
| Documents | `docs/ADOPTING.md` | yes |
| The item's record | `docs/work/280/` (spec, review 1, five logs) | yes |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `01c87d8` | `docs/work/280/red-1.log` | Not checked: the handed set has no git history |
| `64cab73` | `docs/work/280/red-2.log`: 106 passed, 14 failed | Not checked, as above |

## Claims checked against the diff

"Run" was seen in this review, on macOS with bash 3.2 and a stand-in `docker`. "Read" is concluded from the code or the text.

| Claim | Where it holds | Result |
|---|---|---|
| 1. 13 lists, one line each, by name | `check` | holds (run: suite, 120 passed, 0 failed) |
| 2. A pass needs a list that ran, exited 0, gave no warning and showed no name | `check` | holds for what `docker compose` and `gcloud` are known to print (run); N3 is a gap in the pattern |
| 3. Clean is one last line, exit 0; anything else exits non-zero | `finish` | holds for TERM in the fifth and in the last list (run). One rare exit 0 without the line (N4) |
| 4. All 13 run from a pasted block, then the next line | `</dev/null` | holds (run, in the suite: `bash`, `bash -s`, `zsh -s`) |
| 5. Only the settings, `HOME`, `PATH`, `USER`; the settings' project | `env -i` | holds (run: the suite's test now fails on a copy without `env -i`) |
| 5. Settings or a checkout it can't use: exit 2 before any list | `die` | settings: holds (run). Checkout: in part (F6) |
| 6. #276's F6, N2, N3, N4 | §9; `check` | holds (read; run for N2) |
| PR body: green on macOS and Linux, each of the 13 by name, the pasted block | `green-2.log` | the log shows it. macOS was run here too; Linux is from the log only |
| PR body: no room for temporary files, nothing says clean | `check` | holds (run), but see N2 |
| PR body: the real `gcloud`, 13 `FAIL` lines with their messages | `tried.log` | the log shows it, and says what was left out |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 to 6 | The outcomes | the table above | 1, 2, 4, 6 yes; 3 yes but for N4; 5 in part (F6) |
| D | `docs/ADOPTING.md` | §9, the scripts table, the changelog | yes; N1 is a gap in the text |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no keys |
| L2 A PR claim without a link to its source | no | the claims are linked, or say why not |
| L3 Reading outside the handed set | no | see Read scope |
| L4 Go skill | no | no Go in the diff |
| L5 Terraform skill | no | no Terraform in the diff |

## Findings

### Review 1's findings

| # | Severity | Kind | Now | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important | fail-open | No room for temporary files no longer ends CLEAN. | Run, with `trap '' XFSZ; ulimit -f 0` and output to a pipe: with `prod-cluster` left, and with nothing left, NOT CLEAN, 0 of 13. Also with room for part of the messages only (`ulimit -f 1`, the warning lost): NOT CLEAN | fixed |
| F2 | nice-to-have | fail-open | A key with "region" in its name and no `REGION` is exit 2. The default is named on the first line. | Run: `region=`, `TF_VAR_region=`: exit 2, no list. `LOCATION=europe-west1`: the default, and the first line says so | fixed |
| F3 | nice-to-have | fail-open | Both options are passed to all 13 lists. | Run: the suite's test on the recorded calls. The effect on the real `gcloud` wasn't run | fixed |
| F4 | nice-to-have | other | A folder named `partial-refunds` and the impersonation notice no longer fail. | Run: clean, exit 0, in both. What is left for other warnings is N5 | fixed |
| F5 | nice-to-have | other | All messages are shown, a bad line has its number, a carriage return is visible, a failed list shows its names. | Run: each of the four | fixed |
| F6 | nice-to-have | docs-code-mismatch | **In part.** An empty checkout, a folder with no compose file and `CDPATH` are fixed. The check is on the file's name only, so it is wrong both ways. (a) A compose file without the service `toolbox` is accepted, and the 13 lists are tried; the header and outcome 5 say exit 2 before any list. With the real compose each list then fails, so it isn't a false clean. (b) A compose file that the settings name with `COMPOSE_FILE` is refused, though compose would use it. | Run: (a) `services: {}`: 13 calls made. (b) `COMPOSE_FILE=deploy/compose.yaml`, with the file there: "has no compose file", exit 2 | open. Run `docker compose config --services` once, as the lists are run, and exit 2 when `toolbox` isn't in it |
| F7 | nice-to-have | test-gap | The leak test can fail. | Run: on a copy with `env` for `env -i`, that test fails, 119 passed, 1 failed | fixed |
| F8 | nice-to-have | claim-without-proof | `green-2.log` marks both systems and has a line for each of the 13. `tried.log` has every message. | Read. `green-2.log` is an excerpt and doesn't say so | fixed |
| F9 | nice-to-have | other | §9 now says "may cost", gives a name of somebody else's a way out, sends the reader back to step 3, and says that a cut run isn't clean. | Read. The new way out brings N1 | fixed |

### New findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| N1 | nice-to-have | fail-open | **A list that shows a name and is also incomplete says only "still there", and §9 lets it be counted as looked at.** `check` gives one reason, and names come before a missing end mark and before a warning. §9 says of a name that isn't this environment's: write its owner "and count that list as looked at". So a list with one name of another team's and a zone that didn't answer can be closed, and a cluster in that zone is missed. The same goes for a list that failed after it showed a name: §9 has a rule for a `FAIL` with a name and one for a `FAIL` with none, and this one is both. It isn't rated important because the script does say NOT CLEAN with exit 1, and the warning or error stands right under the line. | Run: `container clusters list` prints `other-team` and "WARNING: The following zones did not respond: us-central1-a. List results may be incomplete.", exit 0: `FAIL container clusters list: still there: other-team`, with the warning only among the messages. With exit 1: "the list failed (exit 1), so it says nothing but it did show: other-team" | open. Give every reason that holds ("still there: X; and the list may be incomplete"). In §9: count a list as looked at only when a name is its **only** reason |
| N2 | nice-to-have | test-gap | **The end mark isn't tested, and on a full disk the reason shown is wrong.** When the mark can't be written, macOS's bash keeps its text and prints it again, into the list of names and onto the screen. The line then says `still there: teardown-check: end of messages`, which §9 reads as a thing in the project. "Its messages couldn't be kept (is the disk full?)" is never shown. The suite passes for that reason, not because of the mark. | Run: `ulimit -f 1`, and a list whose messages are longer than that: the line above. A copy without the mark's test (`marked`): the suite still says 120 passed, 0 failed | open. Write the mark in a subshell: `( printf '\n%s\n' "${MARK}" >>"${errf}" ) 2>/dev/null`. Run on a copy: "its messages couldn't be kept", NOT CLEAN; the same copy without the mark's test says CLEAN, so the mark is then what holds. Add that case (messages over the limit, no name) and ask for the reason by its text |
| N3 | nice-to-have | fail-open | **A message line that begins with "container", "network" or "volume" is never read for a warning.** The rule is there for compose's own lines, but matches any line with that start, in any case, and drops all of it. No real `gcloud` message like this is known. | Run: "Container clusters: these locations did not respond, the list is incomplete", exit 0: CLEAN, exit 0. The same for a warning on the same line as compose's " Container x Created" | open. Match compose's lines whole: `^ (Container\|Network\|Volume) [^ ]+ +(Creating\|Created\|Starting\|Started\|Running)$` and so on, with case counted |
| N4 | nice-to-have | fail-open | **A run that the shell itself cuts can exit 0.** When bash 3.2 can't open a pipe, it ends after the first line with exit 0, without the end trap. The header and outcome 3 say that a cut run is exit 1. It never prints the CLEAN line, and §9 goes by that line. | Run: `ulimit -n 6` to `ulimit -n 11`: only the "project" line, exit 0. From 12 up it runs to its end. Such a low limit isn't expected on a real machine | open. Say in the header that the last line is the result and the exit code alone isn't; or run the body in a child and turn an exit 0 without the line into 1 |
| N5 | nice-to-have | other | **Two messages that point the wrong way.** (a) Any other `WARNING:` line still says "the list may be incomplete" (the rest of F4). One that `gcloud` prints on every command, such as a log folder it can't write to, fails all 13, and they stay so until its cause is put right. (b) An empty `REGION=` gives "has REGION and no REGION; name the region as REGION". | Run: (a) "WARNING: Could not setup log file in ...": that reason. (b) `REGION=`: exit 2 with that text | open. (a) "gcloud warned: read it below". (b) "REGION is empty" |

No critical or important finding is open, and none is a safety finding.

**Never worse than `main`:** nothing found that `main`'s block refuses and the script passes as clean, on output that `gcloud` is known to give. N1 is the nearest: `main`'s text allows no other name at all, and the new text allows one with an owner. That way out was asked for in review 1 (F9), and the run still ends NOT CLEAN.

**Tried with no harm found:** warnings with characters outside ASCII and with invalid UTF-8, in the C and UTF-8 locales; a fork refused in the middle (no last line, exit 128); TERM in the last list (NOT CLEAN, cut after 12, exit 1); a carriage return on `REGION` and on a blank line (exit 2).

## Read scope

Only the handed set. Not run: the other suites (`tmp.test.sh` has a new target for this script), ShellCheck, the public-artifact check, Linux, the real `docker` and `gcloud`. What compose and `gcloud` print is from the logs and from general knowledge.

## Raise the bar (not blocking)

- Name the project on the last line too, so that a copied result says what it is about.
- Ask in §9 to read the first line: the project and the region it looked in.
- The header's line 14 is much longer than the others.

## Gate

- [ ] `review.md` committed on the PR head
- [x] No open critical or important findings
- [x] Every document in the definition of done updated and matching the code (F6 and N1 are nice-to-have)
- [ ] Head still green after this commit. At review: this suite passed on macOS; no other check was handed over

## Changelog

| Date | Change |
|---|---|
| 2026-12-27 | Review attempt 2 of the pull request for #280. |
