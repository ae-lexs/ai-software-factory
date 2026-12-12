# Stage: execute

**Purpose.** Implement one ticket, test-first, and open a pull request. Source: [DESIGN.md](../docs/design/DESIGN.md) §5.4.

## Inputs
- One ticket at the execute stage, plus its spec.

## Outputs
- A **compiled execution prompt**: an artifact with its own id, built from [`templates/compiled-prompt.md`](../templates/compiled-prompt.md) plus the ticket and spec.
- **TDD proof:** the failing test output, and its commit where the repo's `standards:` block says `red_commit: allowed-on-branch` (`scripts/repo-standards.sh OWNER/REPO red_commit`, #76): the red commit sits on the work branch only and never reaches `main` (Q3). Any other value: the red output is recorded in the work item's folder and the branch commits only green.
- A **pull request** whose body is the repo's own template (`pr_template` from the same block; skill [`repo-standards`](../skills/repo-standards/SKILL.md)), linking the ticket. The factory's evidence (spec link, gate log, review) goes under **How Tested**; the definition of done, measurement plan, flag and rollback criteria go under **Rollout and verification**, each linked to the spec. Every claim links its source (Q4). [`templates/pr.md`](../templates/pr.md) is the factory's own repo's template.
- A **run report** linked to the prompt.

## Context loaded
- The compiled prompt only. The handoff is the artifact, never a conversation. The one exception is the same-session threshold below, for items of one day or less.

## Skills
- Smell review (Refactoring Guru). Skill: to be written.

## Permissions
- **Write**, and only on the execution runner: a branch from up-to-date `main` in the target repo.
- No direct pushes to a protected `main`.

## Gate
- The pre-merge items of the definition of done are met.
- The red-then-green commits exist.
- **A repo that lists `gate` targets in `factory.yaml`, or is direct-push: the evidence is a `scripts/gate-check.sh <sha>` log** (#71; Alexis, 2026-12-05; #123). The factory is such a repo: pull-request since #105, with `gate` targets. The script runs the repo's `gate` targets in a clean detached worktree of the head SHA, never in the working folder. `manifest.sh advance` refuses any other evidence for execute, accepting only `gate-<sha>.log` in the work item's folder ending in `gate-check: PASS <sha>`. It also refuses when it can't read whether the repo lists `gate` targets: `factory.yaml` unreadable, or a line of the repo's entry not in its canonical form (a comment line inside the entry, a tagged, anchored, quoted or explicit key, an alias or anchored value), which it names as `factory.yaml:<n>`. The reader is a line scanner, not a YAML parser: a line it wrongly takes as the entry's end (a CR-only blank line, a multi-line quoted value) is not refused, and a `gate` after it reads as none (#136). A pull-request repo with no `gate` targets (RMP) keeps CI on the PR head as the evidence.
- **Required checks are green on the PR head.** This gate owns green checks; review starts only on a green head (Alexis, 2026-11-29).
- **Waiting for the required checks is part of this gate, not watching CI** (Alexis, 2026-11-29). Poll the head's checks with backoff (30 s, then 30 s longer each time, at most 120 s between polls) for at most **10 minutes**, about twice the typical CI time. All green: the gate passes. A failure: *On fail*. Still pending at 10 minutes: stop, checkpoint the names of the pending checks, and report. Never wait past the cap, and never retry in a loop. Outside a gate, a session doesn't watch CI.
- The PR description matches the ticket.
- Approver: the checks.

**Red → green is the execute agent's job** (Alexis, 2026-11-29), within these limits:
1. **Never weaken the check.** No skipping or deleting tests, loosening lint, editing CI config to pass, or adding gitleaks allowlist entries. Any of those needs `needs-human-approval`.
2. **Stay within the spec.** A fix that changes scope or design sends the work back to spec, marked `needs-human-approval`.
3. **Two execute attempts per item** (Alexis, 2026-12-11, #177; was three): `retry_budget: 2` under `stages.execute` in `factory.yaml`. After attempt 2's review, the item merges under the landing condition or is parked (`stages/review.md`, Standing rules); report each attempt: what failed, what was tried, what is suspected. `scripts/manifest.sh advance` and `reopen` refuse to enter execute without `threat_class`, and to open an attempt past the budget unless the manifest body holds Alexis's line `Override: execute attempt <n>, Alexis <YYYY-MM-DD>, <https link>`.
4. **Flaky versus broken.** An infrastructure failure gets one re-run, recorded in the manifest. Never patch code to work around infrastructure.
5. **Never disable a hook or a check, in any copy.** Not in the working clone, a worktree, or a throwaway repo made for testing: no `core.hooksPath=/dev/null`, `--no-verify`, `SKIP=`, or a stubbed check or hook (a test may stub the tool a check calls). To test a hook or a check, run it against a fixture that it should pass or fail. Standard: [`standards/hooks-and-checks.md`](../standards/hooks-and-checks.md).
6. **Fresh session.** The run starts only if `scripts/session-check.sh` passes against the previous prompt ([`templates/compiled-prompt.md`](../templates/compiled-prompt.md), `Ran in session`). It runs where each attempt starts (#41): `scripts/factory-new.sh compiled-prompt` refuses to write a new prompt of any stage but execute in the session that ran the previous one, and `scripts/session-check.sh --attempt MANIFEST`, run right after the attempt's prompt is written, refuses when the newest `prompt-execute-<n>.md` records no session or another session, when its `Stage entered` is not the current execute entry's `entered` (so a retry needs a new prompt, written after the execute entry opens), or when the prompt before it records no session or is not text. A prompt before it that ran in this session passes, as a continuation (rule 7, #188). Both list the prompts the same way (`scripts/lib/prompts.sh` in factory-new, its Go port in `factory session-check`): a `prompt-execute-*.md` with no number, one that is not a regular file, or a duplicate number refuses with its own message in both (#41 review attempt 2). No prompt at all refuses only in `--attempt`; factory-new then writes `prompt-execute-1.md` (#102 Q4). factory-new also refuses, writing nothing, when the item's manifest is missing, unreadable, empty, not in an entry of the prompt's stage, or that entry has no `entered` (#102 Q2).
7. **Same-session threshold** (Alexis, 2026-11-29; subagent route removed 2026-12-05, #40; "fresh" defined 2026-12-05, #76). An item this session didn't spec, or with an appetite over one day, executes in a fresh session. Otherwise it executes in the same session that ran its spec. **Fresh** means a session that hasn't run this item's previous compiled prompt. **A retry after a failed review continues in the same session** (Alexis, 2026-12-11; #188, replacing the 2026-12-05 fresh-session retry): it gets a new compiled prompt, and `scripts/session-check.sh --attempt` passes before it starts (rule 6 applies at every attempt; a same-session attempt 2 passes as a continuation). The attempt cap is unchanged: two execute attempts per item (limit 3, `retry_budget: 2`). Either way, **review always runs in a fresh context**: a fresh session, or a subagent given only the spec, the diff and the PR body. **Exception** (Alexis, 2026-12-05, #125): a review finding that can be fixed with no new commit (the PR description only) may be fixed in the same session. The re-check stays fresh (a new context given the spec, the diff and the PR body) and checks the PR body against the code. A finding that needs a commit goes back to execute, in the same session, as the next attempt.
8. **Known failure classes first** (Alexis, 2026-12-05, #96). Before writing code, read [Known failure classes](../standards/hooks-and-checks.md#known-failure-classes) (K1-K5) and write the code and tests the way each row says. A diff that repeats a class is an important review finding.

## On fail
- Back to spec, with `needs-human-approval`, when the ticket is wrong or a fix would change scope or design: `scripts/manifest.sh reopen MANIFEST <stage> "<reason>"`, which mirrors the stage to the tracker itself after its write (#55), then add the label.
- Stay in execute for test or check failures, within the attempt.
- After attempt 2's review, merge or park (`stages/review.md`, Standing rules). Stop and report to Alexis when a fix would weaken a check.
- Stop before step 1 when the session check fails.

## Next stage
review, only on a green head. **Never merge from execute.**

## Changelog

| Date | Change |
|---|---|
| 2026-12-11 | Limit 3: two execute attempts per item (`factory.yaml` `retry_budget: 2`), then merge or park; attempt 3+ needs Alexis's override line and entering execute needs `threat_class`, both checked by `manifest.sh` (Alexis, 2026-12-11, #177). |
| 2026-12-11 | Rule 6: "no prompt" refuses only in `--attempt`; factory-new refuses a manifest it can't tie a prompt to; `session-check.sh` is `factory session-check` behind a wrapper (#102 Q2, Q4, D1 b). |
| 2026-12-09 | Gate: the reader's known gap stated, a line taken as the entry's end is not refused (#123 review attempt 3 F1'', #136). |
| 2026-12-06 | Gate: `advance` reads the repo entry only in its canonical form and names any other line (#123 review attempt 2 F1'). |
| 2026-12-12 | Rules 6, 7: a retry after a failed review continues in the same session, with a new prompt; review stays fresh (Alexis, 2026-12-11; #188). `session-check.sh --attempt` passes a same-session previous prompt as a continuation; factory-new no longer refuses an execute prompt in the session that wrote the previous one. |
| 2026-12-06 | Gate: the gate-check log is the evidence in a repo that lists `gate` targets, whatever its merge mode; the factory is pull-request with `gate` targets (#123). |
| 2026-12-06 | Rule 7: exception for findings fixable with no new commit (the PR description only): fixed in the same session, re-checked fresh against the code (Alexis, 2026-12-05, #125). |
| 2026-12-05 | Rule 6: the newest prompt is tied to the current execute entry (`Stage entered`); one prompt listing for both scripts (#41 review attempt 2 N1, N2). |
| 2026-12-05 | Rule 6: where the check runs at each attempt (`factory-new compiled-prompt`, `session-check.sh --attempt`) (#41). |
| 2026-12-05 | On fail: `reopen` mirrors the stage itself; the label is added after it (#55). |
| 2026-12-05 | Limit 8: read the Known failure classes before writing code (#96). |
| 2026-12-05 | Rule 7: an item this session didn't spec, or over one day, runs in a fresh session; the subagent route removed (#40). |
| 2026-12-05 | Rule 7: "fresh" is a session that hasn't run the item's previous prompt; a retry after a failed review gets a new compiled prompt and a fresh session (Alexis, #76 review gate). |
| 2026-12-05 | Outputs: the red commit only where the repo's `standards:` block allows it; the PR body is the repo's own template, with the factory's evidence under its headings (#76). |
