---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#197
created: 2026-12-13
findings:
  - {id: F1, severity: important, kind: fail-open, status: open}
  - {id: F2, severity: nice-to-have, kind: other, status: open}
  - {id: F3, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: F4, severity: nice-to-have, kind: test-gap, status: open}
---

# Work item 197: review against the ticket

**Spec source:** issue #197 (`spec.md` in the handed set). **Diff:** PR #198, `main...75f19a17bf0455e1c073c74b13434ba971beb7b0`.
**Reviewer:** fresh-context Claude reviewer (Opus 5.5), 2026-12-13. Context given: the handed set only (spec, approval, PR body, diff, head tree, review 1, checks, probe script, deny file). Counterexamples were run with the real `ghcr.io/gitleaks/gitleaks:v8.28.0` (container git 2.43.7) and host git 2.50.1, on fixture repos built under `out/`. **Attempt:** 2

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | Partly, as in review 1: problem, measurement, approval, invariant, "Done when" and the threat class are present. There are no separate context or solution sections; "Done when" carries the solution. |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | Holds. The approval and its condition are linked (PR #196 comment) and quoted in `approval.md`. |
| Definition of done: each item tagged and naming an artifact; Documents row present | Holds. Gap: the measurement covers no typechange whose blob id stays the same (F1), so the rule "a file that isn't deleted whose numstat shows a change" leaves that shape undecided. |

**Grade:** usable with the gap above.

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| Script | `scripts/gitleaks-scan.sh` (+54 −13 across the PR) | yes |
| Tests | `scripts/tests/gitleaks-scan.test.sh` (+71) | yes |
| CI comment | `.github/workflows/gitleaks.yaml` (+2 −2) | yes |
| Review artifact | `docs/work/197/review.md` (review 1, new) | yes (stage output) |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `c25407e` (attempt 1) | review 1: main d8eb494's script fails 3 of 13 cases | yes (before `ae7c58a`) |
| `aac6c46` (attempt 2) | `checks/red-execute-2.log`: attempt 1's script (8945111) fails 10 of 24: binary rename and mode, repo-local and global config cases, and the five `--log-opts` options | yes (before `75f19a1`) |

## Review 1's findings at this head

| Review 1 | Status at `75f19a1` | Evidence |
|---|---|---|
| F1 fail-open (config dependence) | **fixed.** Both sides now read history with one explicit `LOG_OPTS` (`--root -M --diff-merges=separate --no-textconv --no-ext-diff`), and the host count reads no global or system config. A root commit with a fake token under repo-local `log.showRoot=false` is scanned and the leak is found (exit 1). A binary-only commit still fails under repo-local `diff.renames=false` (3 expected, 2 scanned) and under a global config with `log.showRoot=false` and `diff.renames=false` (same). | `out/t3-showroot-scan.log`, `out/t4-norenames-binary.log`, `out/t4-global-binary.log`; gitleaks trace in `out/t9.log` shows it runs `log -p -U0 --all --full-history --diff-merges=separate --root -M --no-textconv --no-ext-diff` |
| F2 other (binary rename or mode-only refused) | **fixed.** The count now comes from blob ids (`--raw --no-abbrev`). Binary rename-only, binary mode-only, an empty-file add and a text rename-only all agree with gitleaks per commit (0 and 0). The scan passes. | `out/t4-percommit.log` (first six commits), `out/t4-scan.log` (rc 0 before the binary-only commit) |
| F3 claim-without-proof | **fixed.** The live bullets now carry `(no link: ...)` reasons. | `pr-body.md`, Verification |
| F4 docs-code-mismatch ("same log options") | **fixed.** The options are now actually the same on both sides. A new, smaller mismatch is F3 below. | `head/scripts/gitleaks-scan.sh` header; `out/t9.log` trace |
| F5 test-gap | **fixed** for what review 1 named (cases `binmove`, `cfg`, the global config, the five options). The new shape is F4 below. | `bash head/scripts/tests/gitleaks-scan.test.sh`: 24 passed, 0 failed |

## Claims checked against the diff

| Ticket claim | Where it holds | Result |
|---|---|---|
| The expected count is the commits that add or change file content | `scripts/gitleaks-scan.sh` history branch (raw diff, awk) | Holds for every shape tried except a typechange that keeps its blob id (F1) and a symlink turned into an empty file (F2). |
| Fails when gitleaks's count differs in either direction | the `-ne` test | holds |
| A binary-only commit still fails, as on `main` | test case "binary-only commit is content, not scanned (3 of 4)"; `out/t4-norenames-binary.log` | Holds alone. **Does not hold** when the history also holds a same-blob typechange: an image-only commit then passes (`out/t8-scan.log`, rc 0; `main`'s script on the same repo, rc 1, `out/t8-mainscript.log`). F1. |
| Invariant: every content commit is scanned, and the check fails if one is missing | as above | **Does not hold** (F1): a fake token in a text file git diffs as binary is never scanned, and the check passes. |
| PR body and header: "every commit gitleaks counts has a text hunk in a file it doesn't delete, so its blob changed and it is in the expected set" | `pr-body.md` Summary; `scripts/gitleaks-scan.sh` header ("Every commit gitleaks counts is in that set") | **Does not hold.** A typechange keeps the blob id when a file's content is exactly the path a symlink names. `git log -p` splits a typechange into a delete and an add, so gitleaks sees a text hunk and counts the commit, while the raw line `T` has old blob = new blob and is not expected (`out/t1-percommit.log`). F1. |
| A failed `git log` or `git hash-object` exits 2 with its own message (K1) | `if ! empty=...`, `if ! raw=...` | holds (test case `the content count can't be read`) |
| Header and CI comment state the new rule | `scripts/gitleaks-scan.sh` header, `.github/workflows/gitleaks.yaml` lines 1-5 | Holds, apart from F1's sentence and F3. |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | Expected = commits that add or change file content (non-deleted file with a change, binary included) | history branch, raw blob ids | Partly: the same-blob typechange is not expected but gitleaks counts it (F1). |
| 2 | Fails on a difference in either direction | `-ne`; cases "4 of 3" | yes |
| 3 | A binary-only commit still fails | test case; `out/t4-*` | Only when no same-blob typechange is in history (F1). |
| 4 | Tests: rename-only, mode-only and empty pass; a skipped content commit fails; a count above fails | 24 passed, 0 failed | yes for the shapes it covers; typechange not covered (F4) |
| D | Documents: script header, CI workflow comment | both in the diff | Updated. The header's completeness sentence is false for F1's shape; "the container's git reads none" is inaccurate (F3). |

**Public artifacts:** `PUBLIC_ARTIFACT_DENY_FILE=deny.txt bash head/scripts/public-artifact-check.sh pr-body.md` gives `public-artifact-check: clean (1 input(s), 17 patterns)`.
**ADR amendments:** the diff touches no ADR.
**Checks:** gate `checks/gate-75f19a17bf0455e1c073c74b13434ba971beb7b0.log` PASS; CI 6/6 SUCCESS (`checks/ci.txt`).

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | shell only |
| L2 A PR claim without a link to its source | no | Every checkable claim links its source or gives a `(no link: reason)`. One linked claim is false (F1), which is a correctness finding, not L2. |
| L3 Reading outside the handed set | no | Only the handed set. `main`'s script was rebuilt in `out/rev/` by reverse-applying the handed `diff.patch` to the head's script. |
| K1 Fail closed on unreadable input | no | Both new reads exit 2 with their own message. `total="$(git rev-list ...)"` still fails through `set -e` with no message, as on `main`. |
| K2-K5 | no | no make, no multi-step writes, no `$()` passed to make |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important | fail-open | **A typechange that keeps its blob id is counted by gitleaks but not expected, and that extra count cancels a skipped content commit, so the check passes with content unscanned.** When a regular file's content is exactly the path a symlink would name (or the reverse), replacing one with the other changes the mode (100644 to 120000) but not the blob id. The raw line is `T` with old blob = new blob, so the awk's `$3 != $4` drops it. `git log -p` shows a typechange as a delete plus an add, so gitleaks sees a text hunk on the add side and counts the commit. Each instance found: **(a)** file to symlink, same blob; **(b)** symlink to file, same blob (both `out/t1-percommit.log`: gitleaks 1, expected 0; alone, the scan fails "2 of 4 ... scanned 4", the safe direction, `out/t1-scan.log`). **(c) Secret not scanned, check passes:** a `.gitattributes` with `*.lock -diff` (a common way to quiet lockfile diffs), a lockfile holding a fake GitHub PAT-shaped token (git shows "Binary files differ", gitleaks skips it), and a same-blob typechange: the PR's script exits 0, "3 commits scanned", "no leaks found" (`out/t2-scan.log`, `out/t2-percommit.log`). `main`'s script on the same repo exits 1, "4 commits in history, but gitleaks scanned 3" (`out/t2-mainscript.log`). Control: without the attribute, the same token is found (`out/t2ctl-scan.log`, rule `github-pat`). **(d) Binary-only commit passes:** an image-only commit plus a same-blob typechange: PR script rc 0, `main`'s rc 1 (`out/t8-scan.log`, `out/t8-mainscript.log`). This also falsifies the header and PR-body sentence "every commit gitleaks counts ... is in the expected set". No git config is involved; host and container agree on every commit except these. | Builders: `out/bin/counterexample.sh` (shapes c and d), `out/bin/lib.sh` (`percommit`); `main`'s script rebuilt from `diff.patch` (`out/rev/`, identical to `out/main-scripts/`). | open. **Safety: yes, in class (`mistakes`), low likelihood.** It leaks a secret past the guard the approval kept ("the check must still fail if one is missing"), with ordinary commits and no deliberate config, and `main` does not have it (a way to fail introduced by this PR). The trigger needs two commits reachable from any ref: a content commit gitleaks can't read (a binary file, or text git diffs as binary through `.gitattributes`), and a typechange whose file content equals the symlink target, for example a symlink committed as a plain placeholder file by an archive extraction or a tool, then fixed to a real symlink. The second is uncommon but an honest agent can make it. Fix, checked on every fixture here (`out/fixed-rule.log`): count `A` and `T` lines when the new blob is not the empty blob, and `M`, `R`, `C` lines when the blob changed: `($5 ~ /^[AT]/ && $4 != empty) \|\| ($5 ~ /^[MRC]/ && $3 != $4)`. With it, `t2` gives 4 expected against 3 scanned (fails, as `main` does), `t4` (binary-only) 3 against 2, and `t1`, `t5`, `t6`, `t7` agree with gitleaks. |
| F2 | nice-to-have | other | A symlink turned into an empty regular file (typechange, new blob = empty blob) is expected but gitleaks does not count it (the add side is an empty file, no hunk): the scan fails "4 of 4 ... scanned 3". Fails closed. | `out/t7-and-fixed-rule.log` (`4d20626`: gitleaks 0, expected 1), `out/t7-scan.log` (rc 1) | open. The F1 rule (`A` or `T` with a non-empty new blob) fixes it too. |
| F3 | nice-to-have | docs-code-mismatch | The header says the host's count reads no global or system config "as the container's git reads none". The gitleaks image runs git as root with a global config holding `safe.directory=*`. It does not change the count, but the sentence is the basis of the config argument. | `docker run --entrypoint sh ghcr.io/gitleaks/gitleaks:v8.28.0 -c 'git config --list --show-origin'` lists one global entry, `safe.directory=*` | open. Reword, e.g. "the container's git has no config that changes a diff". |
| F4 | nice-to-have | test-gap | No test covers a typechange (same blob, or symlink to empty file), the shape F1 and F2 turn on. | `head/scripts/tests/gitleaks-scan.test.sh` fixtures | open (add with the F1 fix) |

Also tried at this head; host and gitleaks agreed per commit, or the check failed in the safe direction:
- **New options against `main`'s `--all --full-history -m`:** no content is lost. `--diff-merges=separate` is what `-m` means unless `log.diffMerges` is set (then `main` scanned less). `--root` adds the root patch. `-M` equals git's default `diff.renames=true`. `--no-textconv` and `--no-ext-diff` show raw content in place of a driver's output. The trace shows gitleaks passes the list as given (`out/t9.log`).
- **Merges** (`out/t9.log`): clean, evil, `-s ours`, octopus, a merge of a rename-only branch.
- **Paths gitleaks's default allowlist names** (`package-lock.json`, `go.sum`, `.svg`, `node_modules/`): counted by both, so the allowlist does not drop a commit from the count (`out/t5-percommit.log`). A rename combined with a same-blob typechange at a new path is a delete plus an add, counted by both.
- **SHA-256 repo** (`out/t6-*`): the empty blob is the SHA-256 one, every commit agrees, and the fake token is found.
- **Empty-blob exception:** an empty-file add is not counted by either; truncating a file to empty is counted by both. The one gap is F2.
- **Raw parsing:** `--format='commit %H'` prints no message, so no subject can start a `:` line; `$5` is the status for every raw line, including `R` and `T`; a merge's per-parent blocks repeat the commit line and `seen[c]` counts it once.
- **Host and container git versions** (2.50.1, 2.43.7): exact renames pair the same way in both; no disagreement found.
- **`GIT_CONFIG_GLOBAL=/dev/null` and `safe.directory`:** not reproduced (Docker Desktop maps file ownership to the caller, `out/safe-directory-probe.log`). By git's rule that `safe.directory` is read only from protected (system, global, command-line) config, a checkout owned by another user would make the host's `git log` refuse and the script exit 2. That fails closed; GitHub-hosted runners own their checkout, and CI is green.

## Read scope

Only the handed set. Fixture repos, builder scripts and logs are mine, under `out/`. `main`'s script was rebuilt from the handed `diff.patch`. No finding or verdict rests on any other source.

## Raise the bar (not blocking)

- Run one real-gitleaks agreement test (per-commit, like `percommit` in `out/bin/lib.sh`) over a fixture of every commit shape at each gitleaks pin bump; the stubbed suite can't see a change in what gitleaks counts. F1 is the kind of shape it would catch.
- Under `GIT_CONFIG_GLOBAL=/dev/null`, a repo owned by another user makes the host count exit 2 with "git log can't list the commits", which hides the cause. Passing `-c safe.directory=<ROOT>`, or naming the ownership case in the message, would help.
- The per-commit count can't see a commit whose text files are scanned while another file in the same commit is unscanned (binary, or text git diffs as binary). That was true on `main` too.
- `total="$(git rev-list --count --all)"` still fails through `set -e` with no message of its own (as on `main`).

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings (F1 open)
- [ ] Every document in the definition of done updated and matching the code (F1's sentence, F3)
- [ ] Head still green after this commit: pending

## Changelog

| Date | Change |
|---|---|
| 2026-12-13 | Review attempt 2 of PR #198 against #197. |
