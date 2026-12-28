---
name: factory-run
description: Run one AI Software Factory work item through its stages, from its manifest, stopping only at a human gate. Use when the user types /factory-run OWNER/REPO#N or asks to run a factory work item.
argument-hint: OWNER/REPO#N
---

# /factory-run OWNER/REPO#N

Take one work item through the factory's stages by following the stage contracts, and stop only at a gate that needs Alexis. The work item, not this session, remembers where it is: everything you need is in its manifest, `factory.yaml` and the contract for its current stage. **One work item held at a time** (Alexis, 2026-11-29): a session may run several items one after another, releasing each claim before claiming the next (`scripts/claim.sh` enforces this).

**Hand sessions and `factory run`** (factory#141). This skill is a session started by hand: execute rule 7 (a) applies, unchanged. The queue loop is `scripts/run.sh --phase N --minutes M` (`factory run`), which Alexis starts; inside it, rule 7 (b) applies, and its children are not this skill.

`FACTORY` below is the factory repo: the directory two levels above this file (this skill is installed as a symlink, so resolve it: `FACTORY="$(cd "$(dirname "$(readlink -f <this file>)")/../.." && pwd)"`), or `FACTORY_HOME` from the local config. Every script named here is `"$FACTORY/scripts/<name>"`. No operator path is written in this repo: locations come from the local config (`scripts/factory-config.sh`, [ADOPTING §9](../../docs/ADOPTING.md#9-running-work-items-local-config-and-factory-run)).

## Steps

Run them in order. Any step that fails: stop, print the status view (end of this file) with what failed, and don't work around it.

0. **Preflight.** `scripts/preflight.sh` (#178): the gh account is the config's `FACTORY_AGENT_ACCOUNT`, the config's `FACTORY_HOME` is this clone, the clone's `main` is clean and level with `origin/main`, `bin/factory` matches the clone's pin and isn't older than `main`'s last change to the Go code (#263), the deny file is readable, this session holds no claim, and in an agent profile the sandbox's status is ok (#285). Not ready (exit 3): **refuse to start**; print its one-line reason in the status view (for a stale binary it says `run make install in <clone>`; the user runs it, `! make -C <clone> install`). `resume.sh` runs it again in step 3.
1. **Locate.** `scripts/factory-config.sh locate "$ARGUMENTS"` gives `manifest`, `work_dir`, `clone`. `scripts/factory-config.sh env` gives `PUBLIC_ARTIFACT_DENY_FILE`; export it for the whole run. Then `scripts/queue.sh --leaf "$ARGUMENTS"` (factory#141; orchestrator, 2026-12-11): a parent (an issue with sub-issues) is refused, naming its children, and so is a sub-issue read that fails (exit 3; exit 4 is deferred). **Refused: stop and report** its message; only leaf items run. No manifest yet: the item is new, so start at context and create it with `/factory-new manifest OWNER/REPO#N title=...` ([skills/factory-new](../factory-new/SKILL.md)).
2. **Session check.** `CLAUDE_CODE_SESSION_ID` must be set; export it as `FACTORY_SESSION_ID`. If the manifest's `artifacts` list a compiled prompt, run `scripts/session-check.sh <that prompt>`; else `scripts/session-check.sh none`. Except an execute retry after a failed review: it continues in the same session (`stages/execute.md` rule 7, #188), and the per-attempt check in step 7 is its check. **At every execute attempt** (#41), not only the first, the per-attempt check also runs, in step 7, once the attempt's prompt exists.
3. **Resume.** `scripts/resume.sh "$manifest"`. It prints the stage, owner, the current stage's entry time, the last checkpoint in this stage visit, and checks `gh`, the git remote and Docker. It also warns (`check.vault=WARN`) when the repo holding the work items is ahead of its remote or has none. An agent session commits the notes locally and never pushes the notes repo: it has no access to it, and Alexis pushes the notes (Alexis, 2026-12-05, #105). Despite the warning's "push the notes" text, report it in the status view and go on. It warns (`check.notes_hook=WARN`) while the notes repo's artifact hook isn't installed; say so in the status view. Then check the MCP servers the stage needs (none of today's contracts needs one; if one does, load its tools with ToolSearch and make one read call). If `last_checkpoint` is not `none`, continue the stage **from that checkpoint**: don't redo work it records as done; verify it (the commit exists, the file is there) and go on.
4. **Sync.** `scripts/sync-check.sh "$manifest"`. On a mismatch, read the tracker's changes (`gh issue view N --repo R --json updatedAt,state,body,comments`): the tracker owns body, comments and answered decisions, so take those in; the manifest owns stage, so reset the mirror from the manifest and log it. A stale stage you can't resolve from the contracts: stop and report.
5. **Claim.** `scripts/claim.sh claim "$manifest"`. **Refused: stop and report** who holds it and since when. Never take a claim over; only Alexis clears one.
6. **Load the stage.** Read `factory.yaml`: the stage's `contract`, `next`, `permission`, budgets, and the repo's `merge` mode under `repos`. Read the contract in full, and the standards it names. Work only within its permission.
7. **Do the stage** (execute: read the Known failure classes in `standards/hooks-and-checks.md` before writing code, limit 8). **Execute starts with its prompt** (#41): write the attempt's compiled prompt with `/factory-new compiled-prompt` (an execute prompt may be written in the session that ran the previous one, #188), fill its `Ran in session` with this session, then run `scripts/session-check.sh --attempt "$manifest"`, and start the prompt's step 1 only when it passes. It refuses when the newest `prompt-execute-<n>.md` records no session or another session, when its `Stage entered` (filled by factory-new) is not the current execute entry's, or when the prompt before it records no session (a prompt before it from this session passes, as a continuation); a stray `prompt-execute-*.md` name refuses with a message in both scripts. So write the prompt after the execute entry opens (after `manifest.sh reopen` on a retry). Then do the stage, writing its outputs to `work_dir` (work artifacts) and to the tracker (public artifacts). **Checkpoint** at each milestone with `scripts/checkpoint.sh "$manifest" "<done>; next: <next step>"`, at least:
   - context: evidence gathered; packet written;
   - spec: spec written; issue body updated;
   - execute: compiled prompt stored; red committed; green committed; checks read;
   - review: diff read; `review.md` written.
   Every text bound for the tracker or a PR passes `scripts/public-artifact-check.sh` first: post a comment with `scripts/tracker-gh.sh comment R N FILE` and replace an issue body with `scripts/tracker-gh.sh edit-body R N FILE`, which run that check and the owner check and send nothing unless both pass (#55). Every artifact file (packet, spec, compiled prompt, review, verify report) is created with `/factory-new`, never written from scratch ([standards/artifacts.md](../../standards/artifacts.md)); `manifest.sh set` refuses a key the manifest schema doesn't define.
8. **Run the gate** exactly as the contract writes it. Gate evidence is a link or a commit, never "looks fine". For execute in a direct-push repo, or in one that lists `gate` targets in `factory.yaml` (the factory, #123), it is `gate-<sha>.log` from `scripts/gate-check.sh --out <work_dir> <head sha>`, for the head of the manifest's `branch` (#71): `advance` refuses anything else.
   - **Passes, and the next step needs no person:** close the stage with `scripts/manifest.sh advance "$manifest" <evidence> <next> "<log text>"` (it first runs `scripts/artifact-check.sh` on `work_dir` and refuses on a violation; then it sets `left` and `gate_evidence` together, appends the next entry, sets `stage`, and writes the log row). Only after that write succeeds does it mirror the stage itself: `tracker-gh.sh set-stage`, and at `done` `tracker-gh.sh close` and then the closing comment (#11), each only if the step before succeeded (#55). A comment that is owed is in the log: post it with `scripts/appetite.sh post "$manifest" issue` and `… pr` once the issue is closed. Don't run those steps by hand after it. Then read the issue's `updatedAt` back into `external_updated`. Exit 3 from `advance` means the manifest moved but the mirror failed (its log says which step); fix the cause and run the failed step with `tracker-gh.sh`. **Exit 4 from any tracker call** (`advance`'s mirror and sync-check included) means deferred: the session's GraphQL budget is spent, or a rate limit couldn't be waited out. `advance` logs "mirror deferred" itself; for any other call, log it with the time it gives. Then go on with work that needs no tracker call, and retry at the next stop. Never retry in a loop (#26). Release the claim (`scripts/claim.sh release`), claim again, and go to step 6 for the next stage.
   - **Fails:** log the failure and go where the contract's *On fail* says, within its retry budget (execute: `retry_budget` under `stages.execute` in `factory.yaml`, 2 attempts per item; `scripts/manifest.sh` refuses a later attempt without Alexis's override line, #177). Going back a stage is `scripts/manifest.sh reopen "$manifest" <stage> "<reason>"`, never `advance` (it moves forward only): the entry it leaves records `reopened`, not gate evidence. Reopen mirrors the stage itself after its write (#55); add a label the contract names after it.
   - **Closed without finishing** (a duplicate, merged into another item, or won't-do, on Alexis's call): `scripts/manifest.sh close-unfinished "$manifest" duplicate|merged OWNER/REPO#N "<text>"`, or `wont-do <https link to Alexis's decision> "<text>"`. It mirrors itself: `set-stage done`, then `close` with the reason mapped from `closed_as` (adapters/github-issues.md), each only if the step before succeeded (#55).
   - **Needs Alexis** (an open `needs-human-approval`, a new design concern, the merge after review, a paid action): stop at the gate. Post the decision table on the issue (public check first) and write it in the manifest log: **Question · Options · Evidence (links) · Recommendation · What changes if yes**, each question opening with two sentences of context. Then release the claim and print the status view.

## Gates that stop for Alexis

| Gate | Stops when | Passes without stopping when |
|---|---|---|
| context | an item is marked `needs-human-approval` | the checks pass |
| spec | the spec raises a decision nobody has made | every decision is cited: to an ADR, the plan, or an answer Alexis recorded on the issue (attributed and dated) |
| execute | a fix would weaken a check, change scope, or attempt 2's review found an in-class safety finding (park the item; `stages/review.md`, Standing rules) | the checks are green on the head, except the late checks (`stages.execute.late_checks`), which may still be pending but not failed; the merge waits for them (#207) |
| review | **always**: Alexis merges, unless Alexis's prompt for the run allows an agent merge (`stages/review.md`, Agent merge; #125) | never |
| verify | a paid or live action is needed, a check failed, or a flaky check needs accepting (`scripts/merge-checks.sh` exit 1 with `FAILED-THEN-PASSED`: Alexis names the issue that tracks it) | the verify report needs no deploy and `scripts/merge-checks.sh <repo> <merge sha> --wait` exits 0 (a job cancelled in the runner queue whose re-run passed exits 0 with a `capacity:` note, recorded in the verify report, #200) |

**Worktrees, always.** Execute never works in the clone's own checkout: it runs `git worktree add --no-track -b <branch> <dir> origin/main` from the clone, with `<branch>` from `scripts/repo-standards.sh branch-name OWNER/REPO N TYPE TITLE` (the repo's `standards:` block, #76; never typed by hand), recorded in the manifest's `branch`, so two sessions on the same repo never share a checkout or switch each other's branch. Hooks stay on in the worktree.

**Merge modes** (`factory.yaml` `repos`). `pull-request`: execute pushes that branch and opens a PR whose body is the repo's `pr_template` (`scripts/repo-standards.sh OWNER/REPO pr_template`; skill [repo-standards](../repo-standards/SKILL.md)); CI on the PR head is the green check; Alexis merges the PR, or the agent does under the agent-merge policy (`stages/review.md`, #125). A pull-request repo that lists `gate` targets (the factory since #123) also needs `scripts/gate-check.sh --out <work_dir> <head sha>` to pass on the head: its `gate-<sha>.log` is execute's gate evidence, and if `main` moved, gate-check runs again on the updated head. `direct-push` (no repo today): execute commits on that branch in its worktree; the green check is `scripts/gate-check.sh --out <work_dir> <head sha>` (the repo's `gate` targets in a clean detached worktree of the SHA), and its `gate-<sha>.log` is execute's gate evidence (#71); nothing reaches `main` before the review gate; Alexis approves (or the agent proceeds under the agent-merge policy, `stages/review.md`), then the branch is rebased onto `origin/main` if `main` moved (only when the two touch different files; otherwise back to review), `scripts/gate-check.sh` runs on the rebased commit (re-running `make test` alone is not enough; Alexis, 2026-12-05), it is pushed to `main` (the pre-push hook refuses the push unless `scripts/lib/gate-log.sh` accepts that run's PASS log for the pushed SHA, #72), and CI on `main` re-runs.

**Review of your own work** follows the contract: a fresh context given the spec, the diff and the PR body (a fresh session, or a subagent given only those three), never this session's memory.

**Every subagent prompt names its scratch directory** (a folder under this session's scratch), and says to create and delete files only there. The deletion guard (`hooks/claude-delete-guard`, #46) enforces it: a delete outside the allowed roots is denied, in subagents too.

## Status view (print at every stop)

```
/factory-run OWNER/REPO#N  ·  <verdict: stopped at <gate> | failed at <step> | refused (claimed)>
  ✓ <stage>  <entered> → <left>  gate: <evidence>
  → <stage>  waiting for: <Alexis's decision, or what failed>
  manifest: <path>   issue: <url>   owner: <released | session>
```

## Never

- Merge, except under the agent-merge policy (`stages/review.md`, #125), when Alexis's prompt for the run allows it. Push to a protected `main`. Disable a hook or a check, in any copy (`standards/hooks-and-checks.md`).
- Set `left` without `gate_evidence` (or, when sent back by `manifest.sh reopen`, without `reopened`), or close a stage without its log row.
- Cite the vault, a local path or a wiki-link in a public artifact.
- Hold a second item while this session holds one, or work on an item another session holds.

## Changelog

| Date | Change |
|---|---|
| 2026-12-27 | Step 0: in an agent profile, preflight also needs the sandbox's status to be ok (#285). |
| 2026-12-27 | Closing at `done`: the closing comment, and how to post one that is owed (#11). |
| 2026-12-26 | Step 0: preflight also refuses a binary older than `main`'s last Go change (#263). |
| 2026-12-19 | Execute row: green on the head except the late checks (#207). |
| 2026-12-14 | Verify row: a job cancelled in the runner queue whose re-run passed exits 0 with a capacity note (factory#200). |
| 2026-12-13 | Hand sessions keep rule 7 (a); the queue loop is `factory run` (factory#141 D13). |
| 2026-12-12 | Step 1: `scripts/queue.sh --leaf` refuses a parent, naming its children; only leaf items run (factory#141). |
| 2026-12-12 | v0.20. An execute retry after a failed review continues in the same session: step 2 leaves it to step 7's per-attempt check, which passes a same-session previous prompt as a continuation; factory-new writes it (#188). |
| 2026-12-11 | v0.19. Step 0, Preflight: `scripts/preflight.sh` before anything else; not ready refuses to start; `resume.sh` runs it first too (#178). |
| 2026-12-11 | v0.18. Stop conditions: execute stops at attempt 2's review with an in-class safety finding (park the item), not at a spent retry budget; step 8 reads execute's `retry_budget` (2) from `factory.yaml` (#177). |
| 2026-12-06 | v0.17. The factory is a pull-request repo; a repo that lists `gate` targets keeps the gate-check log as execute's evidence (#123). |
| 2026-12-06 | v0.16. Agent merge: Alexis or, when Alexis's prompt for the run allows it, the agent under `stages/review.md`'s policy, as a squash merge; review of your own work gets the spec, the diff and the PR body (#125). |
| 2026-12-05 | v0.15. Resume: an agent session commits the notes locally and never pushes the notes repo; Alexis pushes them (#105). |
| 2026-12-05 | v0.14. The session check runs at every execute attempt (#41): `factory-new compiled-prompt` refuses a same-session prompt; `session-check.sh --attempt` runs in step 7, right after the prompt is written, reads the newest prompt, and requires its `Stage entered` to be the current execute entry's; one prompt listing (`scripts/lib/prompts.sh`) for both scripts (review F1 a, F2; attempt 2 N1, N2). |
| 2026-12-05 | v0.13. `manifest.sh advance`, `reopen` and `close-unfinished` mirror the stage themselves after the manifest write (exit 3: mirror failed; exit 4: deferred); tracker comments and body edits go through `tracker-gh.sh comment` and `edit-body` (public and owner checks) (#55). |
| 2026-12-05 | v0.12. Step 7: execute reads the Known failure classes before writing code (#96). |
| 2026-12-05 | v0.11. The branch name and PR body come from the repo's `standards:` block (`scripts/repo-standards.sh`, skill repo-standards), not a fixed `work/` name (#76). |
| 2026-12-05 | v0.10. The pre-push hook enforces the gate-check of the pushed SHA (#72). |
| 2026-12-05 | v0.9. Going back is `manifest.sh reopen`; `close-unfinished` for duplicate, merged and won't-do items; spec → execute needs a confirmed appetite (#64). |
| 2026-12-05 | v0.8. Direct-push execute evidence is a `gate-check.sh` log (#71). |
| 2026-11-29 | v0.7. Subagent prompts name their scratch directory; the deletion guard enforces it (#46). |
| 2026-11-29 | v0.6. Tracker exit 4 is "deferred", logged and retried at the next stop; `close` after `done` (#26). |
| 2026-11-29 | v0.5. Verify's gate runs `scripts/merge-checks.sh --wait` on the merge commit; a flaky check needs Alexis and a tracking issue (#34). |
| 2026-11-29 | v0.4. Artifact files only through `/factory-new`; `advance` validates `work_dir`; resume's notes-hook warning (factory#21). |
| 2026-11-29 | v0.3. One item held at a time, not one per session (Alexis, 2026-11-29); resume's vault warning. |
| 2026-11-29 | v0.2. Worktrees in every repo, not only direct-push; rebase rule at the direct-push gate; `manifest.sh advance`. |
| 2026-11-29 | v0.1. Created: locate, session check, resume, sync, claim, stage, checkpoints, gate, stop with the decision table; merge modes; status view. |
