# Stage: execute

**Purpose.** Implement one ticket, test-first, and open a pull request. Source: [DESIGN.md](../docs/design/DESIGN.md) §5.4.

## Inputs
- One ticket at the execute stage, plus its spec.

## Outputs
- A **compiled execution prompt**: an artifact with its own id, built from [`templates/compiled-prompt.md`](../templates/compiled-prompt.md) plus the ticket and spec.
- **TDD proof:** the failing test output and its commit, recorded before the green commit.
- A **pull request**, from [`templates/pr.md`](../templates/pr.md), linking the ticket.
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
- **Direct-push repos: the evidence is a `scripts/gate-check.sh <sha>` log** (#71; Alexis, 2026-12-05). The script runs the repo's `gate` targets (`factory.yaml`) in a clean detached worktree of the head SHA, never in the working folder. `manifest.sh advance` refuses any other evidence for execute, accepting only `gate-<sha>.log` in the work item's folder ending in `gate-check: PASS <sha>`. Pull-request repos keep CI on the PR head.
- **Required checks are green on the PR head.** This gate owns green checks; review starts only on a green head (Alexis, 2026-11-29).
- **Waiting for the required checks is part of this gate, not watching CI** (Alexis, 2026-11-29). Poll the head's checks with backoff (30 s, then 30 s longer each time, at most 120 s between polls) for at most **10 minutes**, about twice the typical CI time. All green: the gate passes. A failure: *On fail*. Still pending at 10 minutes: stop, checkpoint the names of the pending checks, and report. Never wait past the cap, and never retry in a loop. Outside a gate, a session doesn't watch CI.
- The PR description matches the ticket.
- Approver: the checks.

**Red → green is the execute agent's job** (Alexis, 2026-11-29), within these limits:
1. **Never weaken the check.** No skipping or deleting tests, loosening lint, editing CI config to pass, or adding gitleaks allowlist entries. Any of those needs `needs-human-approval`.
2. **Stay within the spec.** A fix that changes scope or design sends the work back to spec, marked `needs-human-approval`.
3. **Retry budget: three attempts.** After the third, stop and report each attempt: what failed, what was tried, what is suspected.
4. **Flaky versus broken.** An infrastructure failure gets one re-run, recorded in the manifest. Never patch code to work around infrastructure.
5. **Never disable a hook or a check, in any copy.** Not in the working clone, a worktree, or a throwaway repo made for testing: no `core.hooksPath=/dev/null`, `--no-verify`, `SKIP=`, or a stubbed check or hook (a test may stub the tool a check calls). To test a hook or a check, run it against a fixture that it should pass or fail. Standard: [`standards/hooks-and-checks.md`](../standards/hooks-and-checks.md).
6. **Fresh session.** The run starts only if `scripts/session-check.sh` passes against the previous prompt ([`templates/compiled-prompt.md`](../templates/compiled-prompt.md), `Ran in session`).
7. **Same-session threshold** (Alexis, 2026-11-29; subagent route removed 2026-12-05, #40; "fresh" defined 2026-12-05, #76). An item this session didn't spec, or with an appetite over one day, executes in a fresh session. Otherwise it executes in the same session that ran its spec. **Fresh** means a session that hasn't run this item's previous compiled prompt. A retry after a failed review gets a new compiled prompt and runs in a fresh session, and `scripts/session-check.sh <previous prompt>` passes before it starts (rule 6 applies at every attempt, not only the first). Either way, review always runs in a fresh context.

## On fail
- Back to spec, with `needs-human-approval`, when the ticket is wrong or a fix would change scope or design: `scripts/manifest.sh reopen MANIFEST <stage> "<reason>"`, then add the label (reopen never touches the tracker), then `set-stage`.
- Stay in execute for test or check failures, within the retry budget.
- Stop and report to Alexis after three failed attempts, or when a fix would weaken a check.
- Stop before step 1 when the session check fails.

## Next stage
review, only on a green head. **Never merge from execute.**

## Changelog

| Date | Change |
|---|---|
| 2026-12-05 | Rule 7: an item this session didn't spec, or over one day, runs in a fresh session; the subagent route removed (#40). |
| 2026-12-05 | Rule 7: "fresh" is a session that hasn't run the item's previous prompt; a retry after a failed review gets a new compiled prompt and a fresh session (Alexis, #76 review gate). |
