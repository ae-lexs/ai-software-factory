---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#248
created: 2026-12-25
attempt: 2
verdict: pass
safety: [F1]
findings:
  - {id: F1, severity: important, kind: fail-open, status: fixed}
  - {id: F2, severity: important, kind: test-gap, status: fixed}
  - {id: F3, severity: nice-to-have, kind: test-gap, status: fixed}
  - {id: F4, severity: nice-to-have, kind: other, status: fixed}
  - {id: F5, severity: nice-to-have, kind: docs-code-mismatch, status: fixed}
  - {id: N1, severity: nice-to-have, kind: test-gap, status: open}
---

# Work item 248: review against the ticket

**Spec source:** issue #248. **Diff:** PR #250, `origin/main...a4dc8107c5aa0921dfa39feb03bbce098edebb17`.
**Reviewer:** a fresh-context Claude subagent, 2026-12-25, given the spec, the PR body, the diff, the head's tree, the check logs and review 1. **Attempt:** 2

**Verdict in short:** pass. All four Done when items hold, and review 1's five findings are fixed on this head. One new finding, N1, is a small gap in a test helper and doesn't block.

**Is anything worse than `main`?** No, in my judgement. Two kinds of diff that `main` stops now pass. Both were stopped by a misread name; see *The two diffs that now pass*.

**Before the merge:** `test-macos` isn't green on this head. GitHub cancelled the job after 15 minutes because no macOS runner took it; no step ran. It needs a re-run, and the merge has to wait for it.

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | Short form: problem, done when, decision, scope and class. The live check and red-then-green stand in for a test plan. No measurement plan; a fix this size needs none |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | Yes, two rows, both decided |
| Definition of done: each item tagged and naming an artifact; Documents row present | Four testable items, not tagged. No Documents row; the PR body says none is needed, and that holds |

**Grade:** usable as is.

## Diff stat

No context packet was handed over, so the comparison is with the spec's scope.

| Area | Files | Inside the predicted set? |
|---|---|---|
| The fix | `internal/run/exec.go` | yes. The spec's "how the D9 check reads git" covers the `factory.yaml` read too |
| How a stop prints names | `internal/run/run.go` (`d9`, two `%v` to `%q`) | yes, for review 1's F4; it follows from reading raw names |
| Tests | `internal/run/names248_test.go`, `scripts/tests/run-parked.test.sh` | yes |
| Tests adapted to the new reader | `internal/run/cmd_test.go`, `internal/run/review1_test.go` | yes; what they expect is the same |
| Pin | `factory.yaml` (0.35.2 to 0.35.3) | yes, a Go change needs it |
| Evidence | `docs/work/248/`: two red logs, two green logs, review 1 | yes; `review-1.md` is the same as the review I was handed |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `e350a88` | `docs/work/248/red-1.log`: 7 of 13 cases of `TestChecksTouchedReadsEveryName` fail; the live suite passes 27 of 33 | yes: it holds tests and the log only, and `4443201` with the fix comes after it |
| `48bea24` | `docs/work/248/red-2.log`: six git settings hide the `gate:` line, the stop takes two lines, and the live suite passes 33 of 36 | yes: tests and the log only, before `a4dc810` |

My own run of the head's live suite on `main`'s code (the diff reversed): 27 of 36. All 9 failures are in the `t/é_test.go` and the `gate:` cases, and both items are reported `merged`.

## Claims checked against the diff

| Ticket claim | Where it holds | Result |
|---|---|---|
| The names are read with `-z`, whatever `core.quotePath` says | `internal/run/exec.go` (`ChecksTouched`) | holds: `core.quotePath=false` changes no answer on the head, and changes 10 of 87 on `main` |
| A record it can't read is an error, and the item is parked | `changes`, then `ChecksTouched`, then `d9` | holds; run live with git's list garbled: parked, no reviewer, no merge. On `main` the same item is merged |
| What counts as check configuration or as a test doesn't change | `checkPaths`, `isTest` and the `gate:` line test are as before | holds |
| PR body: the `gate:` read asks for plain text whatever the settings say | `ChecksTouched`, the second `git diff` | holds for every setting I tried (below) |
| PR body: two diffs that `main` stops now pass | Real git, both versions | holds, and I found no third kind. A new name with a tab, quote or backslash is the same case as a non-ASCII one, since `main` misreads it for the same reason |
| PR body: 36 live checks, 15 of them new | `scripts/tests/run-parked.test.sh`: 21 before, 36 now | holds; 36 of 36 with a `bin/factory` built from the head |
| PR body: the gate and the native macOS run pass on `a4dc810` | Both logs end in PASS for that commit | holds |
| PR body: CI on the PR's head | `gitleaks`, `go`, `lint`, `pin-bump`, `test-linux` pass | `test-macos` was cancelled for lack of a runner; not a code failure, not green either |

**How I compared the two versions.** I ran `ChecksTouched` from `main` and from the head on a real git repo with 87 branches: deletes, edits, renames, a copy, mode changes, and files turned into symlinks. The names hold accents, Japanese, a newline, a backslash and spaces. Ten of the branches touch `factory.yaml`: changed, deleted, renamed, a symlink, CRLF, a NUL byte, a committed `.gitattributes`. Each ran under git's defaults, 35 other configurations and 7 environment variables.

- The head gave no error on any branch.
- Under git's defaults, 12 branches `main` misses are now caught. One is a `gate:` change in a `factory.yaml` that also holds a NUL byte: git calls such a file binary, and `--text` fixes that.
- `color.ui`, `color.diff`, `diff.external`, `GIT_EXTERNAL_DIFF`, `GIT_PAGER_IN_USE`, `core.bigFileThreshold` and the attributes `-diff`, `binary`, `textconv` and a driver's `command` each change 7 of `main`'s answers, and none of the head's.
- The one setting that still changes the head's answers is `diff.renames=false`. A renamed test then stops the line, which is the safe side, and `main` does the same.

## The two diffs that now pass

| Diff | `main` | Head | Worse? |
|---|---|---|---|
| A test renamed to a test with a non-ASCII name, `t/a_test.go` to `t/ä_test.go` | stops; run live | merges; run live | No. By the check's rule a test renamed to a test isn't gone, and `main` passes the same rename between ASCII names. `main` passes this one too with `core.quotePath=false`, so its stop was the quoting, not the rule. Go still runs a test in `ä_test.go` (I ran one) |
| A deleted file whose name ends in `_test.go` and a space, when it is the last record | stops | passes | No. Go doesn't run such a file as a test. `main` trimmed the whole list, so it stops only when that file comes last, and passes the same deletion anywhere else |

The **Never worse than `main`** rule names "a case `main` refuses that it lets through". Read by the letter, these are such cases. I read them as `main` answering wrongly by its own rule: no test is lost in either. The PR body states both, so whoever merges can judge.

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | Names read with `-z`; an unreadable record is an error, and parks the item | Above | yes |
| 2 | A deleted `t/é_test.go` and `t/a_test.go` stop the line; the same for a renamed-away test and a changed workflow with such a name | `TestChecksTouchedReadsEveryName`; my live runs of `t/é_test.go` renamed away and `.github/workflows/é.yaml` added: both stop on the head, both are merged on `main` | yes |
| 3 | A live check in the gate for both deleted tests; the ordinary diff still merges | `scripts/tests/run-parked.test.sh`, 36 of 36 in the gate log and in my run | yes |
| 4 | Red, then green | The two red commits above | yes |
| D | Documents: none named | `factory run --help` says a diff that touches check configuration or deletes a test stops the line. That matches the code | yes |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | No key values in the diff |
| L2 A PR claim without a link to its source | no | Claims have a link or a commit, or a stated "no link" with its reason. The four red and green commits resolve on GitHub |
| L3 Reading outside the handed set | listed | See Read scope. The verdict doesn't rest on it |
| L4 Go that breaks a rule of the Go skill | no broken invariant | G-TEST-4 walked again: F2 is fixed, and what is left is N1. Also walked, no hit: G-PHIL-1, G-DATA-2, G-DATA-3 (`change` stays in the package, and its paths are never appended to), G-ERR-1, G-ERR-3, G-ERR-4, G-TEST-1, G-TEST-5 |

ADR amendments: the diff touches no ADR. Public artifacts: `scripts/public-artifact-check.sh` passes on the PR body.

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important, safety | fail-open | Review 1: the `gate:` read depended on git's configuration, so a changed `gate:` line could be merged | The read now has `--no-color --no-ext-diff --no-textconv --text`. Live: with `diff.external`, a `textconv`, or the `-diff` attribute, a changed `gate:` line is merged on `main` and stops on the head; the suite's own case covers colour. Removing any one of the four flags makes a test fail | **Fixed** |
| F2 | important | test-gap | Review 1: the new test depended on the user's git configuration | `cleanGit`. This check's tests pass with a user configuration that sets `diff.renames=false`, `diff.external`, `color.ui=always` and more, and with the same through `GIT_CONFIG_COUNT`, `GIT_EXTERNAL_DIFF` and `GIT_DIR` | **Fixed** (see N1 for a smaller rest) |
| F3 | nice-to-have | test-gap | Review 1: no test held the reader's error, copies or type changes | Dropping the error in `ChecksTouched`, or taking `C` or `T` out of the reader, each makes a test fail now | **Fixed** |
| F4 | nice-to-have | other | Review 1: a stop printed the file name raw, so a newline split the line | `%q` in both places in `d9`. Putting `%v` back in either makes `TestTheStopIsOneLine` fail. `é` still prints as `é` | **Fixed** |
| F5 | nice-to-have | docs-code-mismatch | Review 1: the PR body didn't name the two diffs that now pass | The body names both, correctly, and a test case holds the rename | **Fixed** |
| N1 | nice-to-have | test-gap | **`cleanGit` leaves some of git's variables in place.** Its comment says it keeps the caller's git environment away, but it clears a list of six. With `GIT_OBJECT_DIRECTORY` or `GIT_COMMON_DIR` set, the new real-git tests fail. The live suite clears both | `internal/run/names248_test.go` (`cleanGit`). Reproduced with each. Not graded as a broken G-TEST-4: no user setting sets these, other tests of the package fail the same way on `main`, and it can only fail wrongly | Open, not blocking. Clear every `GIT_*` variable, as `gitRepo` in the same file does |

No critical findings, and no important one is open.

**Do the tests hold the change?** I made 16 changes to `changes`, `touched`, `ChecksTouched` and `d9`, one at a time. Each made at least one of this check's tests fail, and the unchanged code passed.

## Gaps `main` already has, outside this diff

The same two causes (quoted names, and git's settings changing a diff) exist in other readers. This PR doesn't touch them or make them worse, and the spec's scope is the D9 check only, so they aren't in the findings list. They are for Alexis to weigh.

| Where | What happens | Checked how |
|---|---|---|
| `internal/reviewscope/reviewscope.go`, the reviewer's `diff.patch` | It is a plain `git diff`. With `diff.external` set, it can come out empty with no error, and the reviewer gets an empty diff. With colour forced on, it is full of colour codes | The same git command run by hand under each setting, not through `factory review-folder` |
| `scripts/adr-amendment-check.sh` | It reads `git diff --name-only` as text and keeps names that end in `.md`. A changed ADR with a non-ASCII name is quoted, so the check says "no ADR changed" and exits 0 | Reproduced with the script on a fixture |
| `scripts/shellcheck-baseline.sh` | It reads `git ls-files` as text, so a shell script with a non-ASCII name is skipped | Read only, not run |

## Read scope

| Source | Why read | Relied on (finding or verdict) |
|---|---|---|
| PR #250 on GitHub (read only): head, body, commit list, checks, and how far it is from `main` | To see the red-first order and the state of CI | For the red-first order and the `test-macos` note; not for a finding or the verdict |
| The files changed by `e350a88`, `4443201`, `48bea24` and `a4dc810`, and the cancelled `test-macos` job's record, on GitHub (read only) | The same | The same |

`main`'s code was made from the handed set: the head's tree with `diff.patch` reversed. The handed tree has no executable bits, so I set them in my copies before running the scripts.

## Raise the bar (not blocking)

- `ChecksTouched` could ask for `--find-renames` itself, so that its answer doesn't change with `diff.renames`.
- `isTest` looks for `/tests/`, so a file deleted from a `tests/` folder at the repo's root isn't counted, and neither is a test replaced by a symlink. `main` does the same, and the spec leaves the rule alone.
- The review-commit check in `internal/run/exec.go` reads `--name-status -z` with its own loop. It could use `changes`.

## Gate

- [ ] `review.md` committed on the PR head
- [x] No open critical or important findings
- [x] Every document in the definition of done updated and matching the code
- [ ] Head still green after this commit (`test-macos` needs a re-run first)

## Changelog

| Date | Change |
|---|---|
| 2026-12-25 | Review attempt 2 of PR #250 against #248. |
