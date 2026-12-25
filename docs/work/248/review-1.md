---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#248
created: 2026-12-25
attempt: 1
verdict: fail
safety: [F1]
findings:
  - {id: F1, severity: important, kind: fail-open, status: deferred}
  - {id: F2, severity: important, kind: test-gap, status: open}
  - {id: F3, severity: nice-to-have, kind: test-gap, status: open}
  - {id: F4, severity: nice-to-have, kind: other, status: open}
  - {id: F5, severity: nice-to-have, kind: docs-code-mismatch, status: open}
---

# Work item 248: review against the ticket

**Spec source:** issue #248. **Diff:** the pull request's `origin/main...5bd6c368d838a3235f722e482e9ee32afc11bed1`.
**Reviewer:** a fresh-context Claude subagent, 2026-12-25, given the spec, the PR body, the diff, the head's tree and the check logs. **Attempt:** 1

**Verdict in short:** the fix works, and all four Done when items hold. The verdict is `fail` because of F2 alone: the new test depends on the user's git configuration, and lens L4 grades a broken Go invariant as important. That is a small fix in the test. F1 is a gap `main` already has in the other half of the same check. It isn't caused by this pull request, but by the spec's own words it is a safety finding, so `scripts/merge-eligible.sh` refuses the merge while it isn't fixed.

**Is anything worse than `main`?** No, in my judgement. There are two kinds of diff that `main` stops and this head lets through, and in both `main` stopped by misreading the name (F5).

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
| The fix | `internal/run/exec.go` | yes |
| New tests | `internal/run/names248_test.go`, `scripts/tests/run-parked.test.sh` | yes |
| Tests adapted to the new reader | `internal/run/cmd_test.go`, `internal/run/review1_test.go` | yes; the inputs and what they expect are the same |
| Pin | `factory.yaml` (0.35.2 to 0.35.3) | yes, a Go change needs it |
| Evidence | `docs/work/248/red-1.log`, `docs/work/248/green-1.log` | yes |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `e350a88` | `docs/work/248/red-1.log`: 7 of the 13 cases of `TestChecksTouchedReadsEveryName` fail; the live suite passes 27 of 33 | not confirmed: the handed set has no git history, and the commit wasn't on GitHub when I looked (see Read scope) |

I reproduced both results on `main`'s code (the diff reversed): the same count of 7 Go cases fails, and the live suite passes 27 of 33, with all 6 failures in the `t/é_test.go` case, reported `merged`.

## Claims checked against the diff

| Ticket claim | Where it holds | Result |
|---|---|---|
| The names are read with `-z`, whatever `core.quotePath` says | `internal/run/exec.go` (`ChecksTouched`). The same results with `core.quotePath` at its default and at `false` | holds |
| A record it can't read is an error, and the item is parked | `changes`, then `ChecksTouched`, then `d9`. Run live with git's output garbled: parked, no reviewer, no merge. No committed test holds the link between them (F3) | holds |
| `main` misses the quoted names | On `main`'s code, live: a changed `.github/workflows/é.yaml`, a renamed-away `t/é_test.go` and a deleted test with a newline in its name were each merged. On the head each stops the line | holds |
| What counts as check configuration or as a test doesn't change | `checkPaths` and `isTest` are the same as before | holds; see F5 for two results that do change |
| PR body: 33 live checks, 12 of them new | `scripts/tests/run-parked.test.sh`: 21 before, 33 now | holds |
| PR body: the `gate:` read "names one fixed ASCII path and looks at the lines" | `ChecksTouched`, the second `git diff` | true, but that read has its own gap (F1) |
| PR body: the gate and native macOS runs pass on `5bd6c36` | Both logs in the handed set end in PASS for that commit | holds |
| PR body: CI on this PR's head | No check run existed for the head when I looked | not checked |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | Names read with `-z`; an unreadable record is an error, and parks the item | Above. In `changes`, removing the end check, the status check or the empty-path check each makes a test fail, and so does dropping `-z` | yes |
| 2 | A deleted `t/é_test.go` and `t/a_test.go` stop the line; the same for a renamed-away test and a changed workflow with such a name | `TestChecksTouchedReadsEveryName`; my live runs of the rename and workflow cases | yes |
| 3 | A live check in the gate for both deleted tests; the ordinary diff still merges | `scripts/tests/run-parked.test.sh`: 33 of 33 with a `bin/factory` I built from the head, and in the gate log | yes |
| 4 | Red, then green | The two logs, and my own runs on the old and the new code. The commit order is not confirmed | yes, but for the order |
| D | Documents: none named | `factory run --help` says a diff that touches check configuration or deletes a test stops the line, and one that can't be read parks its item. Both match the code | yes |

**How I compared the two versions.** I ran `ChecksTouched` from `main` and from the head on real git repos: 55 changes (deletes, edits, renames, a copy, mode and type changes, with names holding accents, Japanese, a newline, a backslash, and leading or trailing spaces), each under 7 git configurations. No case gave an error on the head. Under git's defaults, 15 changes `main` missed are now caught, and 2 that `main` stopped now pass (F5).

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | No key values in the diff |
| L2 A PR claim without a link to its source | no | Claims have a link, or a stated "no link" with its reason; the `--help` claim names a command a reader can run. The links to `e350a88`, `4443201` and `5bd6c36` can't resolve until those commits are on GitHub |
| L3 Reading outside the handed set | listed, no hit | See Read scope; no finding or verdict rests on it |
| L4 Go that breaks a rule of the Go skill | yes | `internal/run/names248_test.go` (`TestChecksTouchedReadsEveryName`): G-TEST-4 (F2). Also walked, no hit: G-PHIL-1, G-DATA-2, G-DATA-3 (`change` stays inside the package, and its paths are never appended to), G-ERR-1, G-ERR-3, G-ERR-4, G-TEST-1 |

ADR amendments: the diff touches no ADR.

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important, safety | fail-open | **`main` has this gap too. The check's other read, of `factory.yaml`'s `gate:` line, still depends on git's configuration.** It runs `git diff -U0` and looks for lines that start with `+` or `-`. With `color.ui=always`, each line starts with a colour code. With `diff.external` set (how some diff viewers are installed), the output is another program's. In both cases a changed `gate:` line reads as clean, and the item goes on to the merge | `internal/run/exec.go` (`ChecksTouched`, the second `must`). Run live with `--agent-merge`: a branch that changes the `gate:` line stops the line by default, and is reviewed and merged under each of the two settings. The result is the same on `main` | Deferred: a gap already on `main` doesn't block (`stages/review.md`, **Never worse than `main`**). The fix is small and in the function this item changes: `--no-color --no-ext-diff --no-textconv` on that read, as `internal/mutationreport` does for two of the three |
| F2 | important | test-gap | **The new test depends on the user's git configuration (L4, G-TEST-4: no reliance on global state).** Its own git calls clear that configuration, but `ChecksTouched` runs git with the caller's. With `diff.renames=false` in the user's configuration, the case "a non-ASCII test renamed to a test" fails. The test unsets `GIT_DIR` and two others for this reason, but not the configuration. No `go-skill:` line records a departure | `internal/run/names248_test.go`. Reproduced; it is the only test in `./internal/run` that fails with that setting | Open. Set `GIT_CONFIG_GLOBAL=/dev/null` and `GIT_CONFIG_NOSYSTEM=1` with `t.Setenv` in the test. It can only fail wrongly, never pass wrongly |
| F3 | nice-to-have | test-gap | **No test holds two parts of the new reader.** (1) The step from "`changes` gives an error" to "the item is parked": with the error dropped in `ChecksTouched`, so that an unreadable record is a clean diff, all of `./internal/run` still passes. The live suite makes git fail, never print something odd. (2) A copy (`C`) and a type change (`T`): taking either out of the reader passes the package's tests of this check. For those two the result would be a parked item, not a merge | `internal/run/exec.go` (`ChecksTouched`, `changes`, `statusRE`), changed one at a time | Open, not blocking. A live case whose git wrapper garbles the list is a few lines; I ran one, and the item is parked |
| F4 | nice-to-have | other | **A stop now prints the file name raw.** Git's quoting used to hide a newline or a control character in a name. Now a newline in a deleted test's name splits the run's `Stopped` line, on the screen and in the report, and the rest of the name can read as a line of its own. The line still stops | `internal/run/run.go` (`d9`, both `%v` of the paths), `internal/run/report.go` (the `Stopped` line, which isn't passed through `cell`). Reproduced live | Open, not blocking. `%q` in `d9` fixes both places |
| F5 | nice-to-have | docs-code-mismatch | **Two kinds of diff that `main` stops now pass, and the PR body doesn't say so.** (1) A test renamed to a test with a non-ASCII name (`t/r_test.go` to `t/ré_test.go`): `main` didn't see the new name as a test. (2) A deleted file whose name ends in `_test.go` and a space, when it is the last record: `main` trimmed the space. By the check's own rule neither is a test gone: the same rename between ASCII names passes on `main`, and a name ending in a space isn't a Go test | `internal/run/exec.go` (`touched`, `changes`). Both reproduced with real git, the first also live: stopped on `main`, merged on the head | Open. A line in the PR body, no commit needed. A test case for the ASCII to non-ASCII rename would hold the choice |

**Why F1 is in the safety list.** The spec says a finding that lets an unchecked diff merge is a safety finding, and a guard is got around. No one has to mean harm: both are ordinary git settings. Against that: it needs one of them on the machine that runs the factory, I don't know of a machine that has one, and my reproduction is a fixture.

**Why F2 is important.** The severity is the lens's, not my own weighing: a broken invariant of the Go skill is important. In practice the harm is small.

No critical findings.

## Read scope

| Source | Why read | Relied on (finding or verdict) |
|---|---|---|
| The repo's pull requests, branches, latest commits and issue #248's title, on GitHub (read only) | To resolve the PR body's links and see the commit order. There was no pull request or branch for #248 yet, and the three linked commits weren't found | no; it is why the red-first order and CI are marked not confirmed |

`main`'s code was made from the handed set: the head's tree with `diff.patch` reversed.

## Raise the bar (not blocking)

- `ChecksTouched` could ask for rename detection itself (`--find-renames`), so that its answer doesn't change with `diff.renames`. Today, with renames off, a renamed test stops the line, which is the safe side.
- `isTest` looks for `/tests/`, so a file deleted from a `tests/` folder at the repo's root isn't counted. A test replaced by a symlink isn't either. `main` does the same, and the spec leaves the rule alone.
- `reviewCommitOnly` in the same file reads `--name-status -z` with its own loop. It could use `changes`.

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings
- [x] Every document in the definition of done updated and matching the code
- [ ] Head still green after this commit

## Changelog

| Date | Change |
|---|---|
| 2026-12-25 | Review attempt 1 of the pull request for #248. |
