---
name: repo-standards
description: Produce a work item's branch name, commit messages, PR body and issue body from the target repo's own standards (its standards block in factory.yaml), never from the factory's fixed text. Use at execute before creating the branch, before each commit, and before opening a pull request or filing an issue.
---

# repo-standards

## Overview

The target repo's standards win (#76, Q1). Each repo in `factory.yaml` has a `standards:` block: `sources`, `branch`, `commit`, `pr_template`, `issue_template`, `red_commit`, `skills`. `skills` names the other skills the repo's work loads (#149, `stages/execute.md`); this skill turns the rest into the four things execute writes: the branch name, the commit messages, the PR body and the issue body. The block is read only through `scripts/repo-standards.sh`; nothing is typed from memory.

## When to use

- Before `git worktree add -b`: the branch name.
- Before each commit: the commit style, and whether a red commit is allowed.
- Before opening a pull request: the PR body.
- Before filing an issue in the target repo: the issue body.

## Process

1. **Read the block.** `scripts/repo-standards.sh OWNER/REPO <key>` for each key you need. A refusal (exit 1) stops the run: the message names the key and shows how to add the block. Don't fall back to the factory's defaults.
2. **Branch.** `scripts/repo-standards.sh branch-name OWNER/REPO N TYPE TITLE`, with TYPE the commit type of the change (`feat`, `fix`, `docs`, ...) and TITLE the issue title. Record it with `scripts/manifest.sh set MANIFEST branch <name>`.
3. **Commits.** `commit: conventional`: Conventional Commits, types and scopes from the repo's `sources`. Commit the failing test only when `red_commit` is `allowed-on-branch`; otherwise keep the red output in the work item's folder and commit green only.
4. **PR body.** Open the repo's `pr_template` at `origin/main` and keep its headings, in order, word for word. Put the factory's evidence (spec link, gate log or CI run, review) under the testing heading, and the definition of done, measurement plan, flag and rollback criteria under the rollout heading, each linked to the spec. Every claim links its source (review lens L2), or says `(no link: reason)`.
5. **Issue body.** Use the repo's `issue_template`.
6. **Check the text** with `scripts/public-artifact-check.sh` before posting, and a PR body with `scripts/pr-body-check.sh` too (#294).

## Common rationalizations

| Excuse | Reality |
|---|---|
| "The factory's template has more sections; it's better." | The repo's template wins (Q1). Factory evidence goes under the repo's headings. |
| "A fixed `work/` name is quicker to type." | The name comes from `branch-name`; a typed name is the defect #76 fixed. |
| "The block is missing a key, so I'll use the obvious default." | A missing key is a refusal (D1). Add the key; don't guess. |
| "This claim is obvious, it doesn't need a link." | The reader can't check an obvious claim either. Link it, or `(no link: reason)`. |

## Red flags

- A branch name that isn't the output of `branch-name`.
- A PR body whose headings differ from the repo's template, or are reordered.
- A red commit in a repo whose `red_commit` isn't `allowed-on-branch`.
- A PR claim with no link and no `(no link: reason)`.

## Verification

- The repo's own checks pass (for direct-push, or a repo that lists `gate` targets in `factory.yaml`, `scripts/gate-check.sh`; for a pull-request repo, CI on the PR head, including any PR-body check).
- The PR body's headings equal the template's: `diff <(grep '^## ' <template>) <(grep '^## ' <body>)` is empty.
- The branch equals `scripts/repo-standards.sh branch-name ...` for the item.

## Changelog

| Date | Change |
|---|---|
| 2026-12-29 | v0.4. Step 6: `scripts/pr-body-check.sh` on a PR body (#294). |
| 2026-12-22 | v0.3. The block's `skills` key (#149). |
| 2026-12-06 | v0.2. A repo that lists `gate` targets runs `scripts/gate-check.sh` whatever its merge mode (#123). |
| 2026-12-05 | v0.1. Created (#76): branch, commits, PR body and issue body from the repo's `standards:` block. |
