---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#280
created: 2026-12-27
attempt: 1
verdict: fail
safety: []
findings:
  - {id: F1, severity: important, kind: fail-open, status: open}
  - {id: F2, severity: nice-to-have, kind: fail-open, status: open}
  - {id: F3, severity: nice-to-have, kind: fail-open, status: open}
  - {id: F4, severity: nice-to-have, kind: other, status: open}
  - {id: F5, severity: nice-to-have, kind: other, status: open}
  - {id: F6, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: F7, severity: nice-to-have, kind: test-gap, status: open}
  - {id: F8, severity: nice-to-have, kind: claim-without-proof, status: open}
  - {id: F9, severity: nice-to-have, kind: other, status: open}
---

# Work item 280: review against the ticket

**Spec source:** `docs/work/280/spec.md`. **Diff:** the pull request for #280, as handed in `diff.patch`.
**Reviewer:** a fresh Claude Code agent, 2026-12-27, given the spec, the PR body, the diff, the head's tree and review 2 of #276. **Attempt:** 1

**In short:** the script closes the problem it was written for. All 13 lists run from a pasted block, and N2, N3, N4 and F6 of #276 are answered. One way to a false clean is left: when the shell can't write its temporary files (a full disk), the script drops what a list showed and prints `CLEAN, 13 of 13 passed` with exit 0 (F1). It is a cost gap, not a safety finding. The rest is nice-to-have.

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
| Script and suite | `scripts/teardown-check.sh`, `scripts/tests/teardown-check.test.sh` | yes |
| Documents | `docs/ADOPTING.md` | yes |
| The item's record | `docs/work/280/` (spec, three logs) | yes |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `01c87d8` | `docs/work/280/red-1.log`: 17 passed, 86 failed, before the script was there | Not checked: the handed set has no git history |

## Claims checked against the diff

"Run" was seen in this review, on macOS with bash 3.2, with a stand-in `docker`. "Read" is concluded from the code or the text.

| Claim | Where it holds | Result |
|---|---|---|
| 1. 13 lists, one line each, by name | `check` | holds (run: suite, 104 passed) |
| 2. A pass needs a list that ran, exited 0, gave no warning and showed no name | `check` | does not hold when temporary files can't be written (F1) |
| 3. Clean is one last line; a cut run never prints it | `finish` | holds for a cut (run: Ctrl-C to the whole process group during the 13th list, with a `docker` that then exits 0: NOT CLEAN, exit 1). F1 breaks the other half |
| 4. All 13 run from a pasted block, then the next line | `</dev/null` | holds (run: `bash`, `bash -s`, `zsh -s`) |
| 5. Only the settings, `HOME`, `PATH`, `USER`; the settings' project | `env -i`, `-e CLOUDSDK_CORE_PROJECT` | holds (read; the test for it proves nothing on macOS, F7) |
| 5. Settings or a checkout it can't use: exit 2 before any list | `die` | settings: holds. Checkout: in part (F6) |
| 6. #276's F6, N3, N4 in §9; N2 in the script | `docs/ADOPTING.md` §9; `check` | holds (read; run for N2) |
| PR body: green on macOS and Linux, each of the 13 fails by name | `green-1.log` | the suite does this; the log doesn't show it (F8) |
| PR body: tried with the real `gcloud`, 13 `FAIL` lines | `tried.log` | log only; it isn't the script's whole output (F8) |

Settings files tried (run). Refused with exit 2 before any list: CRLF on `PROJECT_ID` or `REGION`, quotes, spaces around `=`, a leading space, an `export` line, a byte order mark, a comment after the value, a space at the end. No newline at the end is read correctly. None gave a false clean; F2 and F5 are what is left.

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 to 6 | The outcomes | the table above | 1, 4, 6 yes; 2 and 3 no (F1); 5 in part (F6) |
| D | `docs/ADOPTING.md` | §9, the scripts table, the changelog | yes; one gap in the text (F9) |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no keys |
| L2 A PR claim without a link to its source | no | each claim is linked, or says why not; two linked logs show less than the claim (F8) |
| L3 Reading outside the handed set | no | see Read scope |
| L4 Go skill | no | no Go in the diff |
| L5 Terraform skill | no | no Terraform in the diff |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important | fail-open | **With no room for temporary files, a list that shows a cluster passes, and the run ends CLEAN.** `check` reads the names with `done <<<"${out}"` and the warnings with `grep ... <<<"${err}"`. bash 3.2 writes a here-string to a temporary file. When that write fails, the loop and the `grep` don't run, `names` and `why` stay empty, and the check passes. The same full disk loses a warning on its way to `errf`. bash's own "cannot create temp file" lines are on the screen, but the last line and the exit code say clean, and §9 says to trust the last line. The old block on `main` printed the names straight to the screen, so in this case the change is worse than `main`. | Run: a stand-in where `container clusters list` prints `prod-cluster`. Control: NOT CLEAN, exit 1. The same with file writes failing (`trap '' XFSZ; ulimit -f 0`, output to a pipe): 13 `PASS`, `teardown-check: CLEAN, 13 of 13 passed`, exit 0. This stands in for a full disk; a really full disk wasn't tried, and one that is full from the start may already stop at `tmp_file` | open. Read the names without a file (`done < <(printf '%s\n' "${out}")`), match the warnings with `[[ ]]` or `case`, and write an end mark to `errf` after each list and require it, else `rc=1`. Run: a copy with the first and the last of these gives NOT CLEAN, 0 of 13, exit 1. Add the case to the suite |
| F2 | nice-to-have | fail-open | **A region that isn't found becomes `us-central1` without a word.** Settings with `region=europe-west1`, or the region under another name, pass, and 4 of the 13 lists look in the wrong region. The first line shows the region, but not that it was assumed. | Run: `PROJECT_ID=p` and `region=europe-west1`: "region us-central1", then CLEAN, exit 0 | open. Print "(the default: SETTINGS has no REGION)" on the first line, and ask in §9 to read that line |
| F3 | nice-to-have | fail-open | **The person's own `gcloud` configuration can hide what the check relies on.** Only the project and the partial-error setting are fixed. `core/verbosity` at `error` or `none` hides the warning of a zone that didn't answer, and `core/user_output_enabled=false` hides the names, with exit 0. | Read: the `-e` options in `check`. The effect on the real `gcloud` is from knowledge of its properties, not run | open. Also pass `-e CLOUDSDK_CORE_VERBOSITY=warning -e CLOUDSDK_CORE_USER_OUTPUT_ENABLED=true` |
| F4 | nice-to-have | other | **A false `FAIL` that a person can't clear.** The pattern matches any `WARNING:` line and the words `partial` and `incomplete` anywhere in the messages, compose's own included. (a) A checkout folder named `partial-refunds` fails all 13, because compose prints the container's name. (b) A login that uses impersonation prints a `WARNING:` on every command and fails all 13. Both say "the list may be incomplete", which isn't so. | Run: a stand-in that prints compose's "Container partial-refunds-toolbox-run-1a2b Creating", and one that prints the impersonation warning: 0 of 13 passed, exit 1, in both | open. Look for `partial` and `incomplete` only in lines that aren't compose's (` Container ...`, `time=...`). For any other warning, say "gcloud warned: read it" |
| F5 | nice-to-have | other | **Messages that don't show what to put right.** (a) Only the last 5 lines of a list's messages are printed. For a missing login, `gcloud`'s `ERROR:` line and `gcloud auth login` come first and are cut; a warning followed by 5 lines is cut too. §9 says "put right what its message says". (b) A settings line that isn't KEY=VALUE is named without its number; for a blank line in a CRLF file nothing can be seen. (c) With CRLF, the carriage return is printed raw, and the terminal shows a normal-looking id. (d) When a list fails and still shows names, the names are dropped. | Run: (a) both cases; (b) `PROJECT_ID=p`, then a line with only a carriage return; (c) `my-proj` with a carriage return, seen with `cat -v`; (d) a list that prints `left-redis` and exits 1: "it says nothing" | open. Print the `ERROR:` and `WARNING:` lines, or all of them; give the line's number, never its text; say "Windows line endings" for a carriage return; add the names |
| F6 | nice-to-have | docs-code-mismatch | **A checkout that can't be used isn't always exit 2.** The header and outcome 5 say exit 2 before any list. A folder with no compose file is accepted and the 13 lists are tried, and an empty CHECKOUT (`""`, an unset variable) means the current folder. With the real compose each list then fails, so it isn't a false clean. A relative CHECKOUT also follows `CDPATH`, to another folder than the one named. | Run: an empty folder: 13 calls made. `""`: 13 calls made in the current folder. With `CDPATH` set, `co` ran in the other `co` | open. Refuse an empty CHECKOUT, `unset CDPATH`, and run `docker compose config --services` once, with exit 2 when `toolbox` isn't in it |
| F7 | nice-to-have | test-gap | **On macOS, the test that nothing of the shell's leaks can't fail.** Its `grep -vxE '...\|'` ends in an empty alternative. macOS's `grep` refuses that ("empty (sub)expression") and prints nothing, and nothing is what the test wants. | Run: with `env -i` changed to `env` in a copy of the script, the suite still says 104 passed, 0 failed, that test included. On Linux, not run | open. Drop the empty alternative and remove empty lines with a second `grep -v '^$'`. Check once that the changed copy fails |
| F8 | nice-to-have | claim-without-proof | **Two logs show less than the PR body says.** (a) `green-1.log` is cited for "on macOS and Linux" and "each of the 13 fails by its own name". It has one summary line, no run marked as Linux, and no line for the 13. (b) `tried.log` has no message under any of its 13 `FAIL` lines. The script prints them whenever there are any, and a missing login gives one, so lines were left out and the log doesn't say so. | Read: both logs, and the last line of `check` | open. Put both whole outputs in, or say what was cut |
| F9 | nice-to-have | other | **§9, step 4, on what a list shows.** (a) "That is still there, and costs" isn't so for every list, a network for one. (b) A name that isn't this environment's has no way out: it isn't to be deleted, and the check has to be run "until it is clean", so the closing is never written. (c) It says to run the teardown again, but not to do step 3 again first. The current context may have changed since, and the teardown deletes a namespace in whatever cluster that is. (d) "So is a run that was cut": a cut run prints NOT CLEAN or no last line, not a `FAIL`. | Read: §9 | open. "May cost"; say to write the name and its owner in the closing; "do 3 and 4 again"; "a run that was cut isn't clean" |

One important finding is open, F1. By the factory's definition a cost gap isn't a safety finding. "Never worse than `main`" also asks for it to be fixed before this lands.

**Tried with no harm found:** Ctrl-C and TERM in the middle and in the last list; a `docker` that fails; a settings file that changes `PATH` (13 `FAIL`); starting the script with `zsh`, or as `bash teardown-check.sh` from its own folder (both stop before any list).

## Read scope

Only the handed set. F3 also rests on knowledge of `gcloud`'s properties, as it says. Not checked: that the pilot's teardown "can be run twice", and its default state bucket, as the pilot's scripts weren't handed over.

## Raise the bar (not blocking)

- Name the project on the last line too, so that a copied result says what it is about.

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings: F1 is open
- [x] Every document in the definition of done updated and matching the code (F6 and F9 are nice-to-have)
- [ ] Head still green after this commit. At review: this suite passed on macOS; no other check was handed over

## Changelog

| Date | Change |
|---|---|
| 2026-12-27 | Review attempt 1 of the pull request for #280. |
