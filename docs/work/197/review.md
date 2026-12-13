---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#197
created: 2026-12-13
findings:
  - {id: F1, severity: nice-to-have, kind: test-gap, status: open}
---

# Work item 197: review against the ticket

**Spec source:** issue #197 (`spec.md` in the handed set). **Diff:** PR #198, `main...1db7bd1da6ab6218ba1679c93e55e0e062548804`.
**Reviewer:** fresh-context Claude reviewer (Opus 5.5), 2026-12-13. Context given: the handed set only (spec, approval, override, PR body, diff, head tree, reviews 1 and 2, checks, deny file). Counterexamples were run with the real `ghcr.io/gitleaks/gitleaks:v8.28.0` (container git 2.43.7) and host git 2.50.1, on fixture repos built under `out/repos/`. **Attempt:** 3 (under Alexis's override, `override.md`, scoped to review 2 F1).

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | Partly, as in reviews 1 and 2: problem, measurement, approval, invariant, "Done when" and threat class are present; "Done when" carries the solution. |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | Holds: approval (`approval.md`, PR #196 comment) and the attempt-3 override (`override.md`). |
| Definition of done: each item tagged and naming an artifact; Documents row present | Holds. The typechange gap review 2 named is now decided in the script header and tests. |

**Grade:** usable as is for this attempt.

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| Script | `scripts/gitleaks-scan.sh` (+61 −13 across the PR) | yes |
| Tests | `scripts/tests/gitleaks-scan.test.sh` (+102) | yes |
| CI comment | `.github/workflows/gitleaks.yaml` (+2 −2) | yes |
| Review artifacts | `docs/work/197/review-1.md`, `docs/work/197/review.md` (review 2) | yes (stage output) |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `c25407e` (attempt 1) | review 1: main's script fails 3 of 13 | yes (before `ae7c58a`) |
| `aac6c46` (attempt 2) | review 2: attempt 1's script fails 10 of 24 | yes (before `75f19a1`) |
| `de12ae9` (attempt 3) | `checks/red-execute-3.log`: attempt 2's script, 25 passed, 4 failed (the four typechange cases named in `pr-body.md`) | yes (before `1db7bd1`, `commits.txt`) |

## Review 2's findings at this head

| Review 2 | Status at `1db7bd1` | Evidence (real gitleaks) |
|---|---|---|
| F1 (a) file to symlink, same blob | **fixed**: gitleaks 1, expected 1 | `out/R2-repro.log` (R2ab, `ad81a15`) |
| F1 (b) symlink to file, same blob | **fixed**: gitleaks 1, expected 1 | `out/R2-repro.log` (R2ab, `438bc27`) |
| F1 (c) `*.lock -diff` lockfile with a fake PAT plus a same-blob typechange | **fixed**: the PR's script now fails, "3 of 3 commits add or change file content, but gitleaks scanned 2", rc 1, as `main`'s does (rc 1). Control without the attribute: `github-pat` found. | `out/R2-repro.log` (R2c, R2cctl) |
| F1 (d) image-only commit plus a same-blob typechange | **fixed**: PR script rc 1 (3 expected, 2 scanned), `main` rc 1 | `out/R2-repro.log` (R2d) |
| F2 symlink to empty file | **fixed**: gitleaks 0, expected 0, scan passes (`main` refused it) | `out/R2-repro.log` (R2f2) |
| F3 container config sentence | **fixed**: the header now says the container's global config holds only `safe.directory`; confirmed (`file:/root/.gitconfig safe.directory=*`, git 2.43.7) | `out/container-git-config.log` |
| F4 test gap (typechange) | **fixed**: cases `tchange`, `tmask`, `tempty`; real gitleaks on the same fixtures gives the stubbed counts 5, 3 and 2 | `out/T-realcounts.log`, `out/test-suite.log` |

`main`'s script was rebuilt by reverse-applying the handed `diff.patch` to the head's script (`out/main/`).

## Bypass hunt (task 3)

Per-commit agreement: one gitleaks run per commit (`--log-opts` = the script's `LOG_OPTS` minus `--all`, plus `-1 <sha>`) against the script's awk rule on the same commit (`out/bin/lib.sh`, `percommit`). Whole-repo scans with the head script follow each table.

**Result: no shape found in which gitleaks counts a commit that is not expected.** Every disagreement is a binary (or diffed-as-binary) content commit, where gitleaks is lower and the check fails closed.

| Shape | gitleaks | expected | Log |
|---|---|---|---|
| Gitlink (mode 160000) add only, as `git add` of an embedded repo; gitlink bump only; gitlink delete only | 1 / 1 / 0 | 1 / 1 / 0 | `out/A-percommit.log` |
| Typechange gitlink to file, file to gitlink, gitlink to empty file | 1 / 1 / 0 | 1 / 1 / 0 | `out/A-percommit.log` |
| Symlink add, symlink retarget, symlink to file and file to symlink (different blob) | 1 each | 1 each | `out/A-percommit.log` |
| File containing only `\n`, only a space, only CR; CRLF-only change; EOL-only change (`abc` to `abc\n`) | 1 each | 1 each | `out/A-percommit.log` |
| chmod plus content; exact copy of a file (with `-M`, an `A`) | 1 / 1 | 1 / 1 | `out/A-percommit.log` |
| Paths: newline, unicode, leading dash, `commit <40 zeros>`, `:100644 100644 x y M`, `x b/y`, `p b/q b`, quote, backslash, trailing space, CR, 250-char name, 40-level deep | 1 each | 1 each | `out/A-percommit.log`, `out/E-percommit.log` |
| Content that looks like a diff header; a commit message holding a full diff (on a content commit, an empty commit, a rename-only commit, a mode-only commit) | 1 / 1 / 0 / 0 / 0 | same | `out/A-percommit.log`, `out/B-percommit.log` |
| 2 MB single-line text; 30 MB text | 1 / 1 | 1 / 1 | `out/A-percommit.log` |
| Rename-only, mode-only, empty-file add, delete-only, empty commit, rename-only of a ` b/` path | 0 each | 0 each | `out/A-percommit.log`, `out/E-percommit.log` |
| Merge whose side branch holds a same-blob typechange; conflict merge resolved by a symlink; octopus with a same-blob typechange; `-s ours` merge | 1 / 1 / 1 / 0 | 1 / 1 / 1 / 0 | `out/A-percommit.log`, `out/B-percommit.log` |
| Orphan roots: symlink only, gitlink only, empty file only | 1 / 1 / 0 | 1 / 1 / 0 | `out/A-percommit.log` |
| Cross-type exact renames: regular file to symlink (same blob), symlink to regular file (same blob); a same-blob typechange beside a new file with that blob; a symlink replaced by `git mv` of a same-blob file onto its path (raw `T` + `D`); 3 identical files deleted, 2 added plus a symlink | 1 each | 1 each | `out/E-percommit.log`, raw in `out/E-raw.log` |
| `git notes` commit; `git stash -u` (3 parents: HEAD, index, untracked root); stash of a staged same-blob typechange | 1; 1/0/1; 1/1 | same | `out/B-percommit.log`, `out/C-percommit.log`, `out/D-percommit.log` |
| Stash of a staged binary-only add (`refs/stash` index and WIP commits) | 0 / 0 | 1 / 1 | `out/B-percommit.log`: binary, fails closed (scan rc 1), as on `main` |

Whole-repo scans: A 36 of 36 (rc 0, `out/A-scan.log`), C 3, D 3, E 16 (rc 0); B fails closed on the binary stash (`out/B-percommit.log`).

Raw status set: `A`, `D`, `M`, `R`, `T` were produced above. `C` can't appear (`-M` without `-C`; a repo's `diff.renames=copies` is overridden by `-M`, and is a config write anyway). `U` and `X` occur only in index or worktree diffs, never in `git log` output.

Why nothing else turned up: the only place `git log -p` pairs files differently from `git log --raw` is the typechange split, which the `T` rule now covers both ways, and a typechange's new side is empty only when it is an empty regular file (a symlink target or a gitlink is never the empty blob). Otherwise a pair has an add-side hunk exactly when its blob changed and the file isn't binary, so gitleaks's set is the expected set minus binary commits, and binary only moves gitleaks lower (fails closed).

Fail-closed probes, also new: a `--shared` clone (objects in alternates outside the mount) and a blob-less partial clone both make gitleaks log `ERR`, and the scan fails (`out/FG-scan.log`).

## Claims checked against the diff

| Claim | Where it holds | Result |
|---|---|---|
| Expected = commits with an `A`/`T` line whose new blob isn't empty, or an `M`/`R`/`C` line whose blob changed; binary counts | `scripts/gitleaks-scan.sh` history awk | holds (code); agrees with gitleaks on every shape above |
| A same-blob typechange counts; a typechange to an empty file counts on neither side | same | holds (`out/R2-repro.log`) |
| Rename-only, mode-only (binary too), empty, empty-file add, delete-only not expected | same | holds (`out/A-percommit.log`, `out/E-percommit.log`) |
| One `LOG_OPTS` on both sides; host count reads no global or system config | `LOG_OPTS`, `args`, `export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1` | holds |
| Every commit gitleaks counts is in the expected set, so equal counts mean none was skipped | header, `pr-body.md` Summary | holds on every shape tried (bypass hunt above) |
| Fewer fails; more fails; a binary-only commit still fails | `-ne` | holds (`out/R2-repro.log` R2d; test cases) |
| A failed `git log` or `git hash-object` exits 2 with its own message (K1) | `if ! empty=...`, `if ! raw=...` | holds in code; only the `git log` path is tested (F1) |
| Container git has no diff-changing config, only `safe.directory` | header | holds (`out/container-git-config.log`) |
| Tests: 29 cases; real gitleaks gives the stubbed 5, 3 and 2 | `scripts/tests/gitleaks-scan.test.sh` | holds: 29 passed, 0 failed (`out/test-suite.log`); 5, 3, 2 on rebuilt fixtures (`out/T-realcounts.log`) |
| Red attempt 3: 25 passed, 4 failed | `checks/red-execute-3.log` | holds |
| Gate PASS on `1db7bd1`, 440 commits scanned | `checks/gate-1db7bd1....log` (lines 1698, final line) | holds |
| CI comment states the new rule | `.github/workflows/gitleaks.yaml` lines 1-5 | holds |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | Expected = commits that add or change file content (binary included) | history awk; bypass hunt | yes |
| 2 | Fails on a difference in either direction | `-ne`; cases "4 of 3" | yes |
| 3 | A binary-only commit still fails | `out/R2-repro.log` (R2d), test case | yes, now also beside a same-blob typechange |
| 4 | Tests: rename/mode/empty pass; skipped content fails; count above fails | `out/test-suite.log` 29/29 | yes |
| D | Documents: script header, CI workflow comment | both in the diff | updated and matching the code |

**Public artifacts:** `PUBLIC_ARTIFACT_DENY_FILE=deny.txt bash head/scripts/public-artifact-check.sh pr-body.md` gives `public-artifact-check: clean (1 input(s), 17 patterns)` (`out/public-artifact.log`).
**ADR amendments:** none touched.
**Checks:** gate PASS (`checks/gate-1db7bd1da6ab6218ba1679c93e55e0e062548804.log`); merge checks 6 passed, 0 failed (`checks/merge-checks-1db7bd1.log`).

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | shell only |
| L2 A PR claim without a link to its source | no | Every checkable claim links its source or carries `(no link: reason)` (gate log, local fixtures, live clones). |
| L3 Reading outside the handed set | no | Only the handed set; `main`'s script rebuilt from `diff.patch` in `out/main/`. |
| K1 Fail closed on unreadable input | no | Both new reads exit 2 with a message; `total` still fails through `set -e` only, as on `main`. |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | nice-to-have | test-gap | The `git hash-object` failure branch (exit 2, "git can't name the empty blob") has no test. The PR body's Summary claims both reads fail closed (K1); the suite's `badgit` stub fails only `log`. The code is correct by reading. | `head/scripts/tests/gitleaks-scan.test.sh` (`badgit` stub, one K1 case); `head/scripts/gitleaks-scan.sh` (`if ! empty=...`) | open. Not safety. Another bypass shape: no. |

No critical or important findings. **Another bypass shape: no** (none found across the shapes above; in-class `mistakes` shapes were the target).

## Read scope

Only the handed set.

## Raise the bar (not blocking)

- A commit with both a scanned text file and an unscanned one (binary, or `-diff` text) is counted on both sides, so a secret in the unscanned file passes the count. Pre-existing on `main` (review 2 named it); the count is per commit, not per file. A per-file count (raw lines vs gitleaks findings input) or a planted-secret canary would close it.
- Promote `out/bin/lib.sh`'s `percommit` (real gitleaks vs the awk rule, per commit) and fixtures A-E into a pin-bump check, so a gitleaks change in what it counts shows up.
- A stash holding a binary file (`refs/stash` is under `--all`) fails the check for the whole repo until it is dropped, as on `main`; the failure message could name stashes.

## Gate

- [ ] `review.md` committed on the PR head
- [x] No open critical or important findings
- [x] Every document in the definition of done updated and matching the code
- [ ] Head still green after this commit: pending

## Changelog

| Date | Change |
|---|---|
| 2026-12-13 | Review attempt 3 of PR #198 against #197. |
