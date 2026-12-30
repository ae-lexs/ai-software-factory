---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#295
created: 2026-12-30
attempt: 2
verdict: fail
safety: []
findings:
  - {id: F1, severity: important, kind: fail-open, status: fixed}
  - {id: F2, severity: important, kind: fail-open, status: fixed}
  - {id: F3, severity: important, kind: fail-open, status: fixed}
  - {id: F4, severity: important, kind: claim-without-proof, status: fixed}
  - {id: F5, severity: nice-to-have, kind: test-gap, status: fixed}
  - {id: F6, severity: nice-to-have, kind: fail-open, status: fixed}
  - {id: F7, severity: nice-to-have, kind: other, status: open}
  - {id: F8, severity: nice-to-have, kind: other, status: fixed}
  - {id: F9, severity: important, kind: fail-open, status: open}
  - {id: F10, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: F11, severity: nice-to-have, kind: other, status: open}
  - {id: F12, severity: nice-to-have, kind: claim-without-proof, status: open}
  - {id: F13, severity: nice-to-have, kind: test-gap, status: open}
---

# Work item 295: review against the ticket

**Spec source:** issue #295. **Diff:** PR #299, `main...9d0446d4bda61843b2c1a73898b17c086bf98954` (last code commit `82ede3139b8782d909c7d24f5a8bca6993f1d809`).
**Reviewer:** a fresh-context Claude agent, 2026-12-30, given the spec, the diff, the diff since review 1, review 1, the PR body, the check results, the stage's rules, the lenses and a clone at the head. **Attempt:** 2

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present | Problem, decision, done-when, scope, threat class, appetite. No separate test or measurement plan; done-when 1 and 3 say which tests |
| Decision section cited or answered | Yes: orchestrator, 2026-12-27 |
| Definition of done names artifacts; Documents present | Yes: done-when 4 |

**Grade:** usable as is. It names no list of settings, so how far "can't override" goes is a judgement (F10).

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| Scripts and hooks that read git | `.githooks/pre-push`, `hooks/notes-pre-commit`, 10 in `scripts/` | yes |
| The lint | `scripts/git-read-check.sh`, `Makefile` | yes |
| Tests | 7 suites, one new | yes |
| Documents | `CONTRIBUTING.md`, `standards/hooks-and-checks.md` | yes |

## Red-first proof

| Red commit | Failing output | Precedes the implementation commit? |
|---|---|---|
| `ed4577a` | `docs/work/295/red-1.log` | yes: `555e8db` follows |
| `d5a5c6d` (review 1's findings) | `docs/work/295/red-2.log`: the lint, the gate, the secret scan and the macOS status each fail | yes: `ccac079` follows |

## Review 1's findings, each run again on this head

| # | Status | Evidence |
|---|---|---|
| F1 | fixed | `gate-check.sh` sets `core.excludesFile` and `--ignore-submodules=none`. With either taken out, its suite fails on the matching case. Its status text is the same under 11 further status, diff, colour and column settings |
| F2 | fixed | Every line review 1 listed is refused, except a later `--show-signature`, now a stated limit. The rewrite that fixed it opened F9 |
| F3 | fixed | `NF == 3 && $3 == ""`. With `NF == 3 &&` taken out, the suite fails on the name that starts with a tab |
| F4 | fixed | The three scripts are named or tested, and the ADR check's failed read has a test that fails without its `exit 2`. The new list is wrong the other way: F12 |
| F5 | fixed | Seven of those rules broken again, in the lint and the scan: a suite fails each time |
| F6 | fixed | A damaged index: exit 2 |
| F7 | open, smaller | `ls-tree -rz`, `-M90%`, `--find-renames`, `-uno`, options after an argument, and a plain end comment now pass. See Findings for the rest |
| F8 | fixed | `Makefile`, `help` |

## Claims checked against the diff

| Ticket claim | Where it holds | Result |
|---|---|---|
| 1. The two checks read every file, whatever its name; tests fail first | `scripts/adr-amendment-check.sh`, `scripts/shellcheck-baseline.sh` | holds; suites pass (20 and 26) |
| 2. Names use `-z`, and reads have options a setting can't override | the scripts and hooks changed | holds for what the scripts here read |
| 3. Lint refuses a new unsafe read, no baseline | `scripts/git-read-check.sh` | partly: F9 |
| 3. Its test shows each pattern refused and the safe forms passing | `scripts/tests/git-read-check.test.sh` (172 pass) | holds for the patterns it names; F13 |
| 4. Documents | both changed | holds, with F9 and F10 against "its header lists what else isn't" |

Tried and found sound:

- **The lint's awk:** 40,000 random lines of quotes, brackets, redirects and git words give the same output in BSD awk, mawk 1.3.4, gawk 5.2.1 and `gawk --posix`, with no hang. 5,000 nested `$(` crash BSD awk and mawk; an awk failure stops the script under `set -e`, so it isn't read as clean.
- **mawk on Linux:** the lint's and the secret scan's suites pass (172 and 34).
- **`shellcheck-baseline.sh`:** no temp folder, a folder that isn't a repo, and an unreadable list each exit 2.
- **`macos-native-status.sh`:** a failure log that a merge commit adds is still found under five values of `log.diffMerges`, on `main` too.
- **`build-commit.sh`:** a status that can't be read still gives `unknown`, through the new pipe.
- **PR body:** every `blob` link names a file that exists at its commit; the first lint run names 21 lines; 19 guards are in the log; `main`'s secret scan fails one of the new cases, as said.

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | The two checks read every file | suites, red log | yes |
| 2 | `-z`, and options no setting overrides | the table above | yes |
| 3 | The lint | F9 | partly |
| D | Documents: `standards/hooks-and-checks.md`, `CONTRIBUTING.md` | both in the diff | updated; F9 and F10 |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no Go in the diff |
| L2 A PR claim without a link to its source | no | each claim has a link or a reason; one reason is untrue (F12) |
| L3 Reading outside the handed set | no | see Read scope |
| L4 Go skill | no | no Go in the diff |
| L5 Terraform skill | no | no Terraform in the diff |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F9 | important | fail-open | **The lint skips reads that the version review 1 read refused, and its header doesn't list them.** (a) The new test for a comment at the end of a line takes ` #` inside a string as a comment, when no quote stands between it and `git`. It then drops the rest of the line. A message with an issue or PR number is everyday text in this repo: `die "PR #${pr} changed $(git diff --name-only "${b}" "${h}")"`. An unquoted ` #` in a pattern does the same: `echo ${x/ #/}; git ls-files`. (b) A redirect with no space joins the command's word: `git ls-files>"${f}"`, `git status>/dev/null`. (c) A quote right after the command that has a partner later on the line: `bash -c 'git ls-files' _ 'x'`, `sh -c 'git status' && echo 'ok'`, `eval "git ls-files" "x"`. (b) and (c) are less likely here. No line in the repo has any of the three today | Each line alone in a fixture repo: `git-read-check: clean`, exit 0. `2c27a0d`'s lint gives exit 1 on the five of them run there: two of (a), `ls-files>`, `bash -c` and `sh -c`. The read in (a) is unsafe: with a file `é.md` it prints `PR #5: "\303\251.md"` | open. For (a), take ` #` as a comment only outside quotes, by the reader that already knows them; end a word at `<` or `>` for (b). Or list them as limits |
| F7 | nice-to-have | other | **Safe reads still refused:** `ls-files --error-unmatch` read for its exit code, `diff --exit-code >/dev/null`, `show -q`, `--no-prefix` and `--default-prefix`, `--format %H` and `--date short` as two words, `status -zuall`, `--untracked-files="${u}"`, options after `&>file`, and an end comment that holds a quote (`# don't run git ls-files`) | Each alone in a fixture: exit 1 | open. A rewording passes each; the header says so only for messages |
| F10 | nice-to-have | docs-code-mismatch | **The header isn't "the whole list" the PR body says it is.** Neither names: a wrapper function (`g() { git "$@"; }`, then `g ls-files`), or `git` itself in quotes; `--pretty=oneline`, `--format=medium` and `--oneline` after `--format` (`log.decorate`, `log.abbrevCommit`, `log.date`); `%h` (`core.abbrev`) and `%C(auto)` (`color.ui`); a patch asked for by `-c`, `--binary`, `-L` or `--patch-with-stat`; `--stat` with no `--no-color`; `diff.suppressBlankEmpty`; `log.showRoot`; `git grep` without `-l`, which prints names too; a commit named by text with a colon, `show ":/fix"` | Each passes the lint. For each setting named, git's output changes between unset and set with the lint's options given | open. Add the likely ones (the patch options, the named formats, a wrapper function) and drop "whole" |
| F11 | nice-to-have | other | **The secret scan refuses a repo whose `.gitmodules` says `ignore = all`,** which `main` passes. `--ignore-submodules=none` is on the host's count but not in `LOG_OPTS`, so gitleaks's git skips a submodule bump that the host counts. The header's "Both sides read history with the same explicit options" is no longer so. It fails closed, and this repo has no submodule | gitleaks v8.28.0 on a fixture with one bump. `history`: "3 of 3 commits … but gitleaks scanned 2"; `staged` with a bump alone: "1 staged lines added, but gitleaks scanned 0 bytes". `main`: no failure on either. Without `ignore = all`, both versions pass `history` | open. Put the option in `LOG_OPTS`, or leave it off both sides |
| F12 | nice-to-have | claim-without-proof | **"Not tested for an odd name or a setting … no such case exists" is untrue for three of the seven scripts.** `build-commit.test.sh` has `showUntrackedFiles=no`, `pin-bump-check.test.sh` has five odd names and `diff.relative`, and `shared-drift-check.test.sh` has a non-ASCII path. It understates the tests, so it hides no gap | The three suites, all on `main` | open. The body can be fixed with no commit |
| F13 | nice-to-have | test-gap | **Parts of the new word reader that no test holds:** a quote opened before `git`; nested `(` and a single quote inside `$( … )`; `<( … )` after `git`; a redirect before `show`'s first argument; `--cc`; `--files-with-matches`; the values of `--work-tree`, `--namespace` and `--config-env` | Each taken out in turn: the lint's suite has no failure | open |

## Read scope

| Source | Why read | Relied on (finding or verdict) |
|---|---|---|
| PR #299 on GitHub (head, state and checks) | the state of the late checks | no |

The clone's `main` (`26c72fc`) and `2c27a0d` were read for comparison. On GitHub the PR's head was still `82ede31`: the two documents commits after it were not pushed yet. There `test-linux` had passed and `test-macos` was queued.

**Against `main`:** nothing found that `main` refuses and this head lets through. `main` has no such lint, so F9 is a gap in the new check, not a weaker old one. F11 is the other way round: a pass on `main` that is now refused.

## Raise the bar (not blocking)

- One helper in `scripts/lib/` that runs git with fixed settings would leave the lint one thing to ask for: that a script calls it. Each review so far has found new shell forms the reader misses.

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings
- [ ] Every document in the definition of done updated and matching the code
- [ ] Head still green after this commit

## Changelog

| Date | Change |
|---|---|
| 2026-12-30 | Review attempt 2 of PR #299 against #295. |
