---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#215
created: 2026-12-21
findings:
  - {id: F1, severity: important, kind: claim-without-proof, status: open}
  - {id: F2, severity: nice-to-have, kind: test-gap, status: open}
  - {id: F3, severity: nice-to-have, kind: other, status: open}
  - {id: F4, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: F5, severity: nice-to-have, kind: scope-drift, status: open}
---

# Work item 215: review against the ticket

**Spec source:** issue #215, done-when items 1-3 (planned PR 1 of 2, part (b)); items 4-10 are PR 2 and not judged here. **Diff:** PR #216, `main...d34517d` (commits 447b5e5 red, a55b282 green, d4c2d2b red, d34517d green).
**Reviewer:** fresh-context subagent, 2026-12-21, context given: the spec, the diff, the PR body, the head tree and the named evidence logs; nothing from the session that wrote it. **Attempt:** 1

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | Problem (a) and (b) with the observed failure; Done when split per planned PR; Scope and class. No separate measurement plan; the live check (item 3) is the measurement. |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | The split and PR 2's design are recorded as orchestrator decisions (2026-12-20); no open needs-human-approval. |
| Definition of done: each item tagged and naming an artifact; Documents row present | Items 1-3 name the behaviour, the tests and the live output. No explicit Documents row; `run --help` is the natural document and the PR updates it. |

**Grade:** usable as is for PR 1.

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| run coordinator | `internal/run/exec.go`, `internal/run/cmd.go` | yes |
| tests | `internal/run/deny215_test.go` (new) | yes |
| pin | `factory.yaml` (0.22.0 to 0.23.0) | yes |

`scripts/tracker-gh.sh` and `scripts/public-artifact-check.sh` are unchanged, as the PR body says (`gh pr diff 216 --name-only`).

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `447b5e5` (tests only: `internal/run/deny215_test.go`) | red-execute-1.log; re-run by this review on `git archive 447b5e5`: `TestParkPostsWithTheDenyFileFromTheConfig` fails with `FAILED CLOSED. PUBLIC_ARTIFACT_DENY_FILE is unset or empty`; `TestParkFailsClosedWhenTheDenyFileIsGone` fails because the error names the unset variable, not the path; `TestRunRefusesAMissingDenyFile` gets exit 1, not 3. Each is the predicted reason. | yes (before `a55b282`) |
| `d4c2d2b` (tests only: the stub also records the posted text and the row's 4th argument; one new test) | red-execute-1b.log; re-run by this review: `TestParkPostsAReasonThatNamesALocalPath` fails with the check's own `matches /(^|[^A-Za-z0-9_.])/(Users|home)/...`, `/.../(private/(tmp|var)|var/folders)/` and home-relative-path refusals (all three builtin path patterns). The predicted reason. The two removed lines are the stub's old record lines, extended, not a weakened assertion. | yes (before `d34517d`) |

On `d34517d` the package passes (`go test -count=1 ./internal/run/`, re-run by this review). Native `go test -race` ok per native-macos-d34517d….log; gate-check PASS per gate-d34517d….log; CI 6/6 on `d34517d` (`gh pr checks 216`).

## Claims checked against the diff

| Ticket claim | Where it holds | Result |
|---|---|---|
| 1. The deny-list path is resolved once, from the local config | `internal/run/cmd.go:187` (`deny := cfg.Values[...]`), stored in `Exec.Deny` at `cmd.go:194` | holds |
| 1. It is passed to every command that checks or posts a comment | `Exec.denyEnv` (`internal/run/exec.go:103`) used by Review's link check (`exec.go:474`), Merge's link check (`exec.go:638`) and Park's `tracker-gh.sh comment` (`exec.go:720`). Searched every `must`/`sh`/`shEnv` call in `internal/run` and every caller of `tracker-gh.sh` and `public-artifact-check.sh` under `scripts/`: `manifest.sh` advance/reopen mirror only `set-stage` and `close` (`scripts/manifest.sh:384-385`), which do not run the check (`scripts/tracker-gh.sh:62`, only comment and edit-body do); `sync-check.sh` reads only. No other path reaches the check. | holds |
| 1. Still fails closed, with a clear error, when the file is missing | Start: `cmd.go:188-191` refuses (exit 3) a file that can't be opened or isn't regular, naming the key and the path, before the scratch folder is made or the loop starts; an empty or relative value is already refused at `cmd.go:178-183`. Park time: the real check exits 2 naming the path (`scripts/public-artifact-check.sh:51`), `mustEnv` returns it, and the `run (park)` row (`exec.go:723`) runs only after the comment succeeded (K3). | holds |
| 2. Test: a deny-list set only in config gets the park comment posted | `TestParkPostsWithTheDenyFileFromTheConfig` (`deny215_test.go:75`): the real check, process env unset, `e.Deny` only | holds |
| 2. Test: a missing deny-list is refused with an error that names the path | `TestParkFailsClosedWhenTheDenyFileIsGone` (`deny215_test.go:89`, also asserts nothing posted, no row) and `TestRunRefusesAMissingDenyFile` (`deny215_test.go:105`, missing file and a folder; exit 3; no loop; no run folder) | holds |
| 3. Live check: re-run on factory-fixture#1, child refuses, item parks, comment posted, row written, full output kept | live-pr1-run-2.log (exit 0, "the queue is empty", clone at `d34517d`, deny file unset in the environment); the comment exists on factory-fixture#1 (comment 7898289521, created 2026-12-21T01:06:52Z by the agent identity, text equal to live-pr1-park.md); the fixture manifest has the `run (attempt)` pair at 01:06:17Z/01:06:48Z and the `run (park)` row at 01:06:52Z; live-pr1-execute-result.json shows the child refused before step 1 | holds |
| PR body: a `PUBLIC_ARTIFACT_DENY_FILE` in the run's own environment does not override the config's | `shEnv` appends `extra` after `os.Environ()` (`exec.go:58`), and Go's `os/exec` documents that only the last of duplicate keys is used (`Cmd.Env` doc). True in code, but unlinked in the body and untested: see F1, F2 | holds, unproven |
| PR body: a park reason that names a local path is posted with `<local path>`; URLs and `origin/main` left alone; the row keeps the reason | `publicWhy` (`exec.go:697-705`), applied only in `parkText` (`exec.go:716`); the row uses the raw `why` (`exec.go:723`). Probed by this review on 32 inputs: URLs, `origin/main`, `refs/heads/main`, a markdown table cell (`|` ends a path; `cell()` escapes after), tabs, `;`, `=`, `'`, `(` all behave as claimed. The check still runs on the replaced text, so a path shape it misses is still refused, never posted (see F3). | holds |
| PR body: the check is not weakened | `public-artifact-check.sh` and `tracker-gh.sh` unchanged; publicWhy only removes text before the check runs; a deny-file name outside a replaced path still refuses | holds |
| PR body: the first try used no attempt | Fixture manifest: the 01:03:55Z claim and 01:03:57Z release have no `run (attempt)` row between them; but that try did compile `prompt-execute-2.md`, so attempt 2's prompt is `prompt-execute-3.md` and its child called itself "attempt 3" (live-pr1-execute-result.json). Pre-existing prompt numbering, out of this PR's scope; see Raise the bar | holds (attempt count), with a side effect |
| Pin bump | `factory.yaml:175` 0.23.0; CI `pin-bump` pass | holds |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | Resolve once from the config, pass to every comment check, fail closed with a clear error | `cmd.go:187-195`, `exec.go:103`, `:474`, `:638`, `:720`; the search above | yes |
| 2 | Tests, red first | `447b5e5` and `d4c2d2b`, re-run by this review | yes |
| 3 | Live check on factory-fixture#1, full output kept | live-pr1-run.log (first try, refused, kept), live-pr1-run-2.log, live-pr1-park.md, live-pr1-execute-result.json, the posted comment, the fixture manifest rows | yes |
| D | Documents: `factory run --help` | `internal/run/cmd.go:70-73` states the deny file rule and matches the code; it does not mention the park comment's path replacement (F4) | yes, with F4 |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types in the diff |
| L2 A PR claim without a link to its source | yes | PR body, Summary bullet 2 (the environment-override claim) and Verification bullet 3 (the `run (park)` row): F1 |
| L3 Reading outside the handed set | no finding rests on an unlisted source | see Read scope |

Known failure classes (`standards/hooks-and-checks.md`): K1, a missing and a non-regular deny file refuse at start and at park time; an empty or relative value is refused by the existing absolute-path check; an unreadable (mode 000) file is refused by `os.Open` but has no test (Raise the bar). K2 not touched (no make). K3, the row is written only after the comment succeeded (`exec.go:720-723`), asserted by `TestParkFailsClosedWhenTheDenyFileIsGone`. K4, the check runs on `park.md` after it is written (`exec.go:717-720`). K5 not touched.

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important (lens L2; not a safety finding) | claim-without-proof | Two checkable PR-body claims have no source a reader can open. (1) Summary bullet 2: "A `PUBLIC_ARTIFACT_DENY_FILE` in the run's own environment doesn't override it, because `exec.Cmd` uses the last of duplicate keys." The statement is true (`exec.go:58` appends `extra` last; Go's `os/exec` `Cmd.Env` doc says the last duplicate wins), but it is unlinked, no test covers it (F2), and the live check ran with the variable unset, so nothing exercised it. (2) Verification bullet 3: "the `run (park)` row was written" names no source; the manifest is local, so it needs a `(no link: reason)`. | PR #216 body; `internal/run/exec.go:54-59`; mutation `append(extra, os.Environ()...)` in a copy: all tests still pass | Fixable with no new commit: link the `os/exec` `Cmd.Env` documentation (pkg.go.dev/os/exec#Cmd) and add `(no link: the manifest is local)` to the row claim, then a fresh re-check of the body (stages/review.md, On fail, exception) |
| F2 | nice-to-have (not safety) | test-gap | Only the park path is tested with the real check. The Review and Merge link checks get the deny file through the same helper, but their tests stub `public-artifact-check.sh` to `exit 0` (`internal/run/followup201_test.go:71`), and no test sets a different `PUBLIC_ARTIFACT_DENY_FILE` in the process environment to prove the config's path wins. Mutations in a copy that survive the whole package: Merge's check given `nil` env (`exec.go:638`), Review's given `nil` (`exec.go:474`), and the env order reversed (`exec.go:58`). Done-when 2 asks only for the park test, and Review/Merge passing it predates this PR, so this does not block. | this review's mutation runs on `d34517d` | A test that runs Review's and Merge's checks with the real script and the process env pointing at a missing file, expecting the config's file to be used |
| F3 | nice-to-have (not safety: every miss still fails closed) | other | `publicWhy`'s start class `[\s(=`'"]` (`exec.go:697`) is narrower than the check's `(^|[^A-Za-z0-9_.])` (`scripts/public-artifact-check.sh:36-37`). A home or temp path after `[`, `{`, `<`, `,`, `:`, `!`, `*`, `-`, `@` or a non-ASCII character (for example a home path inside square brackets, the shape of a Go `%v` of a `[]string`, or one right after a colon) is not replaced, the check refuses the comment, and the park stops the line, the failure this item removes. Nothing leaks. A start class of `(^|[^A-Za-z0-9_.:/])` covers every shape the check catches except a path right after a colon or a slash (the check refuses those separately), and still leaves URLs, `origin/main`, `refs/heads/main` and table cells alone (probed by this review). | this review's 32-input probe of the regex against the check's builtin patterns | Widen the start class, with those shapes added to `TestParkPostsAReasonThatNamesALocalPath` |
| F4 | nice-to-have (not safety) | docs-code-mismatch | `run --help` says a park writes "a decision table on the issue and a run (park) row" (`cmd.go:59-61`) and, new here, that the park comment's check gets the config's path (`cmd.go:70-73`), but not that the comment's reason has local paths replaced while the row keeps them, which a reader comparing the two would notice. The Park doc comment has one 137-column line (`exec.go:709`), and localPathRE's comment says "two or more parts" while `/Users/` (one part and a slash) also matches (`exec.go:693`). | `internal/run/cmd.go:59-73`; `internal/run/exec.go:693-710` | One sentence in `--help`; rewrap and correct the comments |
| F5 | nice-to-have (not safety) | scope-drift | `publicWhy` changes the park comment's text, which is outside the issue's Scope list ("Only `factory run`'s prompt step, the attempt's permission set …, and the way `tracker-gh.sh` gets the deny file change"), and the PR body says "Recorded exceptions: none". It is needed for done-when 3 on any park whose reason names a path (live-pr1-run.log shows the stop it prevents), and the PR body explains it, so it is justified; it should be recorded as an exception. | issue #215 Scope and class; PR #216 body | Record it as an exception in the PR body or on the issue |

No critical findings. One important finding (F1), fixable in the PR body.

## Read scope

| Source | Why read | Relied on (finding or verdict) |
|---|---|---|
| issue #215 (body) | the spec | yes (all) |
| PR #216 body, diff, checks | the change and its claims | yes (all) |
| the head tree at `d34517d`, and `git archive` of `447b5e5`, `d4c2d2b` | code, tests, contracts, red re-runs, mutations | yes |
| the evidence logs named in the brief (red-execute-1.log, red-execute-1b.log, gate-*.log, native-macos-*.log, live-pr1-run.log, live-pr1-run-2.log, live-pr1-park.md, live-pr1-execute-result.json), the fixture item's manifest | red, gate and live evidence | yes (DoD 2, 3) |
| factory-fixture#1 comment 7898289521 via the GitHub API | that the park comment was really posted | yes (DoD 3) |
| Go's `os/exec` source in the local toolchain (`Cmd.Env` doc) | the duplicate-key claim | yes (F1: the claim is true) |

## Raise the bar (not blocking)

- `readableFile` (`cmd.go:241`) opens the file to test it; a FIFO would block the run's start. `os.Stat` before `os.Open` avoids that. A crafted config path is outside the threat model, so this is only hygiene.
- K1 asks for a fixture per shape: add the unreadable (mode 000) deny file to `TestRunRefusesAMissingDenyFile`.
- A launch that `run-attempt` refuses still uses up a compiled-prompt number (the first live try wrote `prompt-execute-2.md`; attempt 2 ran from `prompt-execute-3.md`, and its child read itself as attempt 3). Worth knowing for PR 2's rendered prompt, which owns the prompt step.
- The passing live run's park reason had no path in it, so `publicWhy` was proven by the unit test only; PR 2's live run may give a path-bearing reason a real exercise.

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings (F1 open)
- [x] Every document in the definition of done updated and matching the code (`run --help`; F4 is a gap, not a contradiction)
- [ ] Head still green after this commit: <check run link>

**Verdict: FAIL** on F1 alone, which is a PR-body fix needing no new commit; the code meets done-when items 1-3.

## Changelog

| Date | Change |
|---|---|
| 2026-12-21 | Review attempt 1 of PR #216 against #215 (planned PR 1 of 2). |
