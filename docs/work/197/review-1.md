---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#197
created: 2026-12-13
findings:
  - {id: F1, severity: important, kind: fail-open, status: open}
  - {id: F2, severity: important, kind: other, status: open}
  - {id: F3, severity: important, kind: claim-without-proof, status: open}
  - {id: F4, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: F5, severity: nice-to-have, kind: test-gap, status: open}
---

# Work item 197: review against the ticket

**Spec source:** issue #197 (`spec.md` in the handed set). **Diff:** PR #198, `main...894511187c1dd1e8d0379454dbfe95b021aa084e`.
**Reviewer:** fresh-context Claude reviewer (Opus 5.5), 2026-12-13, context given: the handed set only (spec, approval, PR body, diff, head tree, checks, probe script). Counterexamples were run with the real `ghcr.io/gitleaks/gitleaks:v8.28.0` on fixture repos built under `out/`. **Attempt:** 1

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | Partly. Present: "What happened" (problem), "What gitleaks v8.28.0 counts (measured)" (measurement), "Approval" (decision), "Invariant to keep", "Done when" (definition of done and test plan), threat class. There are no separate context or solution sections, but "Done when" holds the solution. |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | Holds. Alexis's approval and its condition are linked (PR #196 comment) and quoted in `approval.md`. |
| Definition of done: each item tagged and naming an artifact; Documents row present | Holds. The items name `scripts/gitleaks-scan.sh`, `scripts/tests/gitleaks-scan.test.sh`, the script header and the CI workflow comment. Gap: the measurement covers `binary-add` only, not a binary file renamed or chmodded without a content change, and the rule "numstat shows a change, binary included" is ambiguous for them (see F2). |

**Grade:** usable with the gap above.

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| Script | `scripts/gitleaks-scan.sh` (+28 −4) | yes |
| Tests | `scripts/tests/gitleaks-scan.test.sh` (+40 −6) | yes |
| CI comment | `.github/workflows/gitleaks.yaml` (+2 −2) | yes |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `c25407e` | `checks/red-execute-1.log`: main d8eb494's script fails 3 of 13 cases: rename/mode/empty/delete refused; a count above the content commits accepted (plain fixture); a failed `git log` accepted | yes (before `ae7c58a`) |

## Claims checked against the diff

| Ticket claim | Where it holds | Result |
|---|---|---|
| The expected count is the commits that add or change file content | `scripts/gitleaks-scan.sh` (history: `git log ... --numstat` plus awk) | Holds for text files, with the default git config. Does not hold for binary files that are only renamed or chmodded (F2), or under some git configs (F1). |
| Fails when gitleaks's count differs in either direction | the `-ne` test of `scanned` against `expected` | holds |
| A binary-only commit still fails | test "binary-only commit is content, not scanned (3 of 4)"; `out/p0-default.log` (11 expected, 10 scanned, exit 1) | Holds with the default config. Masked in `out/p0-showroot.log` and `out/p0-norenames.log` (F1). |
| Invariant: every content commit is scanned, and the check fails if one is missing | as above | **Does not hold** under a repo-local `log.showRoot=false`: a fake token in the root commit is never scanned, and the check passes (F1, `out/f4-showroot-scan.log`). |
| A failed `git log` exits 2 with its own message (K1) | `if ! numstat="$(git log ...)"` | holds (test case `the content count can't be read`) |
| Header and CI comment state the new rule | `scripts/gitleaks-scan.sh` lines 13-31, `.github/workflows/gitleaks.yaml` lines 1-5 | Holds, with an inaccurate "same log options" sentence (F4). |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | Expected = non-deleted files with a numstat change, binary included, `--all --full-history -m` | `scripts/gitleaks-scan.sh` history branch | Partly. A binary file's `- -` numstat line is counted even when its blob did not change (F2). |
| 2 | Fails on a difference in either direction | `-ne` test; cases "4 of 3" in both fixtures | yes |
| 3 | A binary-only commit still fails | test case; `out/p0-default.log` | yes, with the default config (F1) |
| 4 | Tests: rename-only, mode-only and empty pass; a skipped content commit fails; a count above fails | `bash head/scripts/tests/gitleaks-scan.test.sh`: 13 passed, 0 failed | Yes for text files. The binary rename and mode cases are not tested and would fail (F2, F5). |
| D | Documents: script header, CI workflow comment | `scripts/gitleaks-scan.sh` header, `.github/workflows/gitleaks.yaml` header | Updated. The header's "same log options" claim does not match the code (F4). |

**Public artifacts:** `PUBLIC_ARTIFACT_DENY_FILE=deny.txt bash head/scripts/public-artifact-check.sh pr-body.md` gives `public-artifact-check: clean (1 input(s), 17 patterns)`.
**ADR amendments:** the diff touches no ADR.
**Checks:** gate `checks/gate-894511187c1dd1e8d0379454dbfe95b021aa084e.log` PASS; CI 6/6 SUCCESS (`checks/ci.txt`).

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | shell only |
| L2 A PR claim without a link to its source | yes | `pr-body.md`, Verification, the three "Live, with the real gitleaks v8.28.0" bullets (F3) |
| L3 Reading outside the handed set | no | Only the handed set, plus fixtures built under `out/` |
| K1 Fail closed on unreadable input | no | `git log` failure exits 2. `total="$(git rev-list ...)"` fails without its own message, as on main. |
| K2-K5 | no | no make, no multi-step writes, no `$()` passed to make |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important | fail-open | **The expected count now depends on git config, and with some configs a content commit's absence is masked, or content is never scanned and the check passes.** `main`'s `git rev-list --count --all` did not depend on config. The new count is computed by host git under the host's global, system and repo config. It also adds `-M`, which gitleaks does not pass: the debug log shows gitleaks runs `git log -p -U0 --all --full-history -m`. gitleaks's container git reads only the repo config. Each instance: **(a)** Repo-local `log.showRoot=false`. Both gits drop the root commit's diff, so gitleaks never scans it and the expected count drops it too. A fake GitHub token in the root commit: the PR's script exits 0 ("2 commits scanned", "no leaks found"), while main's script exits 1 ("3 commits in history, but gitleaks scanned 2"). This is the only instance where text content goes unscanned. **(b)** Repo-local `diff.renames=false`. The host's `-M` overrides it, but the container shows a rename-only commit as delete plus add and counts it. That extra count cancels a binary-only commit's absence: exit 0, 11 of 11. **(c)** Global `log.showRoot=false` (a user's global gitconfig). Only the host drops the root, the container counts it, and the same cancellation hides the binary-only commit: exit 0. Other host configs push the count in the safe direction: `log.diffMerges=remerge` gives 9 expected against 10 scanned, and `diff.relative=true` from a subdirectory gives 1 against 15. The PR body's "every commit gitleaks counts ... is in the expected set" is therefore false under (b) and (c). | `out/f4-showroot-scan.log` (PR script, rc 0) vs `out/f4-showroot-mainscript.log` (main's script, rc 1, rebuilt in `out/main-tree/` by reverse-applying the diff); `out/f4-plain-scan.log` (default config: leak found); `out/p0-norenames.log` (rc 0); `out/p0-showroot.log` with `GIT_CONFIG_GLOBAL=out/gc-showroot` (rc 0); `out/p0-default.log` (rc 1). Builders: `out/bin/f4.sh`, `out/bin/expected.sh`, `probe-script/probe.sh`. | open. **Safety:** this is safety-relevant (a secret goes unscanned in a check that passes), but not an in-class safety finding. Every trigger is a non-default git config, set by a deliberate local write (out of scope under the threat model). The commit shapes are ordinary: a root commit, a rename, a binary add. CI's required `gitleaks` job runs on a fresh checkout with no such config, so it still catches the commit. It is a weakened check compared with `main`. Fix: pin every rendering option on both sides, e.g. pass `--root -M --diff-merges=separate` in gitleaks's `--log-opts` and use the same options on the host. Verified: `--root` makes gitleaks scan the root and find the token in `f4-showroot`. Also run the host `git log` with `GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1`, so it sees the config the container sees. |
| F2 | important | other | **A binary file renamed or chmodded without a content change still fails the check**: the #196 incident shape, for binary files. `git log --numstat` prints `-	-	b.bin => c.bin` for a 100% binary rename, and `- -` for a mode-only change on a binary. The awk counts any `$1 == "-"` line as content, but gitleaks counts neither commit. Each instance: binary rename-only (`f1` `bc4a80f`, `f3` `17148b6`) and binary mode-only (`f3` `58e0e7f`). In `f3` (an image added with a README, then `git mv logo.png docs/`, then `chmod +x`) the script fails "4 of 4 commits add or change file content, but gitleaks scanned 2". The factory repo has no binary files today, but this is a shared script, and consuming repos can hold binaries. There, one ordinary `git mv` of an image turns the required check red on every branch, as 6e92681 did. The DoD says rename-only and mode-only commits pass. | `out/f3-scan.log` (rc 1); `bash out/bin/percommit.sh out/f1` and `out/f3` (MISMATCH rows); `git log -1 -M --numstat bc4a80f` in `out/f1` | open. Fails closed, so not safety. Fix: decide content from blob ids, not numstat. With `--raw --no-abbrev -M`, count a non-deleted entry whose new blob differs from the old one, and an add whose blob is not the empty blob. The spec should state the binary rename and mode rule, since its measurement did not cover them. |
| F3 | important | claim-without-proof | Lens L2: the three Verification bullets "Live, with the real gitleaks v8.28.0" (6e92681 clone "430 of 431", fresh clone "246 of 246", binary probe "10 scanned against 11 expected") carry no link and no `(no link: reason)`. The Gate bullet next to them does carry one. | `pr-body.md`, Verification | open. Fixable in the PR body with no commit: add a link or a `(no link: local run, ...)` reason. |
| F4 | nice-to-have | docs-code-mismatch | The header says the expected count is "read with the same log options", and the code comment says "renames detected (-M) as gitleaks's git log detects them". gitleaks passes no `-M`, no `--diff-filter` and no `--no-textconv`; it relies on the repo config and git's defaults (debug log: `log -p -U0 --all --full-history -m`). The completeness argument rests on that sentence, and F1 is where it breaks. | `head/scripts/gitleaks-scan.sh` header ("the same log options") and the history branch comment; gitleaks `--log-level trace` on `out/p0` | open (fix with F1) |
| F5 | nice-to-have | test-gap | No test covers a binary rename-only or binary mode-only commit (F2), and none pins the count against a git config that changes the diff output (F1). | `head/scripts/tests/gitleaks-scan.test.sh` fixtures `mixed`, `binary` | open |

Also tried; the host and gitleaks agreed on each, per commit (`out/bin/percommit.sh` on `out/f1`, `out/f2`, `out/p0`):
- Adding an empty file: neither counts it.
- Counted by both: filling an empty file, truncating a file to empty, symlink add or retarget, typechange in both directions, paths with spaces, tabs and `=>`, CRLF changes, newline-at-EOF changes, an exact copy, submodule add and bump.
- Merges: a clean merge, a merge whose conflict resolution adds new content, an evil merge, an octopus merge, an identical-change merge, a `-s ours` merge.
- Notes refs, and stash (index, worktree and untracked) commits.

Repo-local `log.diffMerges=combined` and `dense-combined` hide an evil merge from gitleaks, but the check fails, which is the safe direction (`out/f5-*-scan.log`). No awk or parse collision was found: git quotes newlines in paths, rename lines have NF ≥ 3 with `0 0`, and the format line always has NF == 2.

## Read scope

Only the handed set. Fixture repos, builder scripts and logs are mine, under `out/`. No finding or verdict rests on any other source.

## Raise the bar (not blocking)

- Run one real-gitleaks agreement test (per-commit membership, like `out/bin/percommit.sh`) on a fixture of every commit shape, at each gitleaks pin bump. The stubbed suite can't detect a change in what gitleaks counts.
- `total="$(git rev-list --count --all)"` fails through `set -e` without a message of its own (as on main).

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings (F1, F2, F3 open)
- [x] Every document in the definition of done updated (F4: a sentence does not match the code)
- [ ] Head still green after this commit: pending

## Changelog

| Date | Change |
|---|---|
| 2026-12-13 | Review attempt 1 of PR #198 against #197. |
