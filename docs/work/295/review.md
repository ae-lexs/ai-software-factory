---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#295
created: 2026-12-29
attempt: 1
verdict: fail
safety: []
findings:
  - {id: F1, severity: important, kind: fail-open, status: open}
  - {id: F2, severity: important, kind: fail-open, status: open}
  - {id: F3, severity: important, kind: fail-open, status: open}
  - {id: F4, severity: important, kind: claim-without-proof, status: open}
  - {id: F5, severity: nice-to-have, kind: test-gap, status: open}
  - {id: F6, severity: nice-to-have, kind: fail-open, status: open}
  - {id: F7, severity: nice-to-have, kind: other, status: open}
  - {id: F8, severity: nice-to-have, kind: other, status: open}
---

# Work item 295: review against the ticket

**Spec source:** issue #295. **Diff:** PR #299, `main...a1d257e5fdb94d88a415652f7e7cf2cba152c07a` (last code commit `2c27a0dd2e9a691f5da235ee49aabcfd7923e794`).
**Reviewer:** a fresh-context Claude agent, 2026-12-29, given the spec, the diff, the PR body, the check results, the stage's rules, the lenses and a clone at the head. **Attempt:** 1

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present | Problem, decision, done-when, scope, threat class, appetite. No separate test or measurement plan; done-when 1 and 3 say which tests |
| Decision section cited or answered | Yes: orchestrator, 2026-12-27 |
| Definition of done names artifacts; Documents present | Yes: done-when 4 |

**Grade:** usable as is. "Options that a setting can't override" (done-when 2) names no list of settings, which is where F1 and part of F2 sit.

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| Scripts and hooks that read git | `.githooks/pre-push`, `hooks/notes-pre-commit`, 8 in `scripts/` | yes |
| The lint | `scripts/git-read-check.sh`, `Makefile` | yes |
| Tests | 4 suites, one new | yes |
| Documents | `CONTRIBUTING.md`, `standards/hooks-and-checks.md` | yes |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `ed4577a` | `docs/work/295/red-1.log`: 3 ADR cases, 1 ShellCheck case, 1 gate case, and the lint's suite (no script yet) | yes: it changes only tests and the log; `555e8db` follows |

## Claims checked against the diff

| Ticket claim | Where it holds | Result |
|---|---|---|
| 1. The two checks read every file, whatever its name; tests fail first | `scripts/adr-amendment-check.sh`, `scripts/shellcheck-baseline.sh` | holds; both suites pass here (19 and 25) |
| 2. Names use `-z` | every read the lint covers, and `shared-drift-check.sh`'s `git grep -z` | holds |
| 2. Every `diff`, `log`, `show`, `status` read has options a setting can't override | `scripts/gate-check.sh` | does not hold: F1 |
| 3. Lint refuses a new unsafe read, no baseline | `scripts/git-read-check.sh` | partly: F2 |
| 3. Its test shows each pattern refused and the safe forms passing | `scripts/tests/git-read-check.test.sh` (64 pass) | mostly: F5 |
| 4. Documents | both changed | holds, but the standard repeats the claim of F1 and F2 |

Tried and found sound:

- **`gitleaks-scan.sh history`:** the old and new counts, and the number of commits with a patch hunk, agree on this repo (855 each) and on a fixture (10 each) with a merge that adds its own file, a rename with and without a change, an empty commit, and names with an accent, a quote, a tab, a leading line break, `commit abc` and `:100644 100644 a b M`.
- **`macos-native-status.sh`:** the `-z` log prints `commit <sha>`, a line break before the first name, then names; the reader handles that for merges read per parent too.
- **`notes-pre-commit`:** with `--no-renames` a renamed file is an add, so dropping `R` loses nothing (same list as `main` on a rename to an odd name).
- **awk:** the lint's and the secret scan's suites pass with BSD awk, mawk, gawk and `gawk --posix`.

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | The two checks read every file | suites, red log | yes |
| 2 | `-z`, and options no setting overrides | F1 | no |
| 3 | The lint | F2 | partly |
| D | Documents: `standards/hooks-and-checks.md`, `CONTRIBUTING.md` | both in the diff | updated; the standard's "in a form nothing else can change" is wider than the code (F1, F2) |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no Go in the diff |
| L2 A PR claim without a link to its source | yes | F4 |
| L3 Reading outside the handed set | no | see Read scope |
| L4 Go skill | no | no Go in the diff |
| L5 Terraform skill | no | no Terraform in the diff |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important | fail-open | **A person's git settings still hide a file from the gate.** `git status --porcelain -z --untracked-files=all` honours `core.excludesFile`, so a global ignore file hides what a target left, and `gate-check.sh` gives PASS. The code comment says "whatever the person's git settings", and the PR says "a person's git settings no longer change a result". `diff.ignoreSubmodules=all` also hides a changed submodule from `status`, `diff --name-only` and `diff --quiet`. `main` has the same gap; the item's done-when 2 promises it closed. Same options in `build-commit.sh` (its header does say ignored files aren't seen), and the lint calls this form safe | The PR's own new gate case, with its setting changed from `status.showUntrackedFiles=no` to `core.excludesFile` naming a file that holds `*`: rc 0, "FAIL dirty" (32 passed, 1 failed). Submodule: with the setting, `status`, `diff -z --name-only --no-renames --no-relative` and `diff --quiet --no-ext-diff` report no change | open. For example `-c core.excludesFile=/dev/null` and `--ignore-submodules=none`, in the scripts, the lint and the test; or say what isn't covered |
| F2 | important | fail-open | **The lint passes unsafe reads a script here could hold, and its text says it sees them.** The header, the standard and the PR name only variables and Go code as unseen. Missed: (a) a nested quote in `-C`: `git -C "$(dirname "$x")" ls-files`, `git -C "$(cd "$x" && pwd)" status --porcelain`; (b) `git show "${1:-HEAD}"`, and the same with `--name-only` after it: the colon in `:-` reads as `<commit>:<path>`; (c) other commands that print quoted names: `diff-tree`, `diff-index`, `diff-files`, `stash show`, `whatchanged` with `--name-only`, and `grep -l`; (d) patches from `log -p`, `log --stat` and `show --format=`, which need none of the options `diff` needs; (e) `git -P log`, `git --git-dir "$d" log`, `git -c user.name='A B' log`, `/usr/bin/git ls-files`, `git "ls-files"`; (f) `-z` after `--`, a later `--show-signature`, and `--format=%ad`, which `log.date` changes. And the options asked for a patch leave `diff.noprefix`, `diff.mnemonicPrefix` and `diff.context` free | Each line in a one-script fixture repo: `git-read-check: clean`, exit 0. With all five patch options and `diff.noprefix=true`, the header is `--- a` / `+++ a` instead of `--- a/a` / `+++ b/a` | open. Fix (a) to (d), which are ordinary shell; state the rest as limits |
| F3 | important | fail-open | **The staged secret scan's guard lets through a case `main` refuses.** The new awk takes an empty third field as a rename and skips two records. A name that starts with a tab gives the same empty field, so the next two files' added lines aren't counted. Unlikely in practice, but it is worse than `main` on a guard this PR rewrites, which `stages/review.md` (Never worse than `main`) says never lands. Not listed as safety: it also needs a scan that read 0 bytes, and nothing the factory makes has such a name | Staged: delete a file whose name starts with a tab, add a line to `zz`; a stub gitleaks that reports 0 bytes. `main`: "FAILED (1 staged lines added, but gitleaks scanned 0 bytes)", exit 1. Head: exit 0 | open. `NF == 3 && $3 == ""`, or `--no-renames` and no skip at all |
| F4 | important | claim-without-proof | **The PR body's list of what has no test is short by three scripts.** "Not tested on their own" names `hook-check.sh`, `artifact-migrate.sh`, `notes-pre-commit` and `pre-push`. `gitleaks-scan.sh`, `macos-native-status.sh` and `build-commit.sh` have no case for an odd name or a setting either, and the first two have rewritten parsers (F3 is in one). "A failed read stops the ADR check" links the script, and no test shows it. "A person's git settings no longer change a result" is not so (F1) | `main`'s version of each of the three under this PR's suite: 29, 34 and 18 passed, 0 failed. The ADR check with its new `exit 2` put back to `\|\| true`: 19 passed, 0 failed | open. The body can be fixed with no commit; tests are better for the two parsers |
| F5 | nice-to-have | test-gap | **Rules and branches no test holds.** In the lint: `--no-textconv`; `--no-color`; `--no-relative` and `--no-renames` for a patch; `--raw`; a continued last line. In `gitleaks-scan.sh`: the skip of two names for a rename, in both modes | Each removed or changed in turn: the lint's suite 64 passed, 0 failed; the scan's 29 passed, 0 failed | open |
| F6 | nice-to-have | fail-open | **The lint says "clean" when its own list fails.** `git ls-files -z` runs in a process substitution, so its exit is lost. `shellcheck-baseline.sh` reads its list the same way, as on `main` | A fixture with a damaged index: git prints "index file smaller than expected", then `git-read-check: clean`, exit 0 | open. Write the list to a temp file and check, as `adr-amendment-check.sh` now does |
| F7 | nice-to-have | other | **Safe reads the lint refuses,** some with a reason that is wrong: options after a `$( … )` argument; `git show "$(git rev-parse HEAD):x"`; `ls-tree -rz`; `-M90%` and `--find-renames`; `-uno` for `--untracked-files=no`; `ls-files --error-unmatch` read for its exit code; a comment at the end of a line | Each line in a fixture: exit 1 | open. The header could list them; a rewording passes each |
| F8 | nice-to-have | other | `make help`'s `lint` line lacks a comma: "`scripts/lib/tmp.sh) heredoc-check`" | `Makefile`, `help` | open |

## Read scope

| Source | Why read | Relied on (finding or verdict) |
|---|---|---|
| PR #299 on GitHub (head and commit list) | the head and the order of the commits | no |

The clone's `main` (`26c72fc`) was read for comparison; the PR body names it as the base.

## Raise the bar (not blocking)

- One helper in `scripts/lib/` that runs git with fixed settings would leave the lint one thing to ask for: that a script calls it.
- `shared-drift-check.sh` fails closed under `color.ui=always`, since `git grep -l` colours the name; `main` does too. `--no-color` fixes it.

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings
- [ ] Every document in the definition of done updated and matching the code
- [ ] Head still green after this commit

## Changelog

| Date | Change |
|---|---|
| 2026-12-29 | Review attempt 1 of PR #299 against #295. |
