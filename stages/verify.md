# Stage: verify

**Purpose.** Prove in a running environment that the merged change does what the measurement plan says. Source: [DESIGN.md](../docs/design/DESIGN.md) §5.6.

**Order rule.** Verify happens **after the merge**, triggered by the deploy event, not by memory. Rollback criteria are written before production.

## Inputs
- The merged change, the ticket's measurement plan and definition of done, and the deploy event.

## Outputs
- A **verify report** in `docs/work/<id>/verify.md`: each measurement item's result (pass, fail or inconclusive) with an evidence record, from [`templates/verify-report.md`](../templates/verify-report.md).
- Results posted through the communication layer.

## Context loaded
- The measurement plan, and baselines from the context stage.

## Skills
- None yet.

## Permissions
- **Read-only**, through the viewer identity by impersonation.
- Writes the verify report and tracker comments.

## Gate
- Every test-env and production item of the definition of done is pass, or explicitly deferred by Alexis with a reason and a follow-up issue.
- `live_check: owed` in the manifest becomes `done` once the check ran on a deployed environment; the verify report names the window. An item can close with its check still owed only by a deferral, above, and `factory train pending` keeps listing it (#24 D4).
- **Waiting for the checks on the merge commit is part of this gate, not watching CI** (Alexis, 2026-11-29). Poll them with backoff (30 s, then 30 s longer each time, at most 120 s between polls) for at most **10 minutes**, about twice the typical CI time. Verify passes only once every check has finished green (#34). Still pending at 10 minutes: stop, checkpoint the names of the pending checks, and report. Never wait past the cap, and never retry in a loop.
- **The check behind that rule:** `scripts/merge-checks.sh <owner/repo> <merge sha> --wait` (#34). It polls with exactly that backoff and cap. It reads every check run on the commit, every attempt included, and every commit status, whatever made them; the branch protection list doesn't apply, since some required checks run only on pull requests. A check is its check suite plus its name, so a re-run (same suite) is one check and two workflows' same-named jobs are two. `success`, `skipped` and `neutral` pass. Exit 0: green. Exit 1: a failure. Exit 3: still pending at the cap. Exit 2: an error.
- **A job cancelled in the runner queue is capacity, not a failure** (standing rule, 2026-12-11; in the script since #200). When every earlier failed attempt of a check is a GitHub Actions job cancelled with no runner and 0 steps (read from `actions/jobs/<id>`), and the latest attempt passed, the check reads `passed` with a `capacity:` note naming the job ids, and the summary names the check. **The verify report records each capacity check and its job ids.** A cancel after a runner was assigned or a step ran, a cancelled latest attempt (but for the next rule), and a run from another app keep their verdicts below. A job that can't be read, or isn't a cancelled job with a `runner_name` (string or null) and a `steps` list, is exit 2.
- **A run cancelled before it started doesn't count when a newer run of the same check passed** (Alexis, 2026-12-30, #301). A workflow that reacts to pull request events starts a new run, with its own check suite, for each event, and may cancel the one still waiting. When a suite's latest attempt, and every earlier one that failed, is such a job (GitHub Actions, no runner, 0 steps) and a newer run of the same workflow and job name on the same commit succeeded, it reads `passed` with a `superseded:` note naming the job ids and the newer suite, and the summary names the check. A newer run that hasn't finished makes it pending, which holds the gate even for a late check or one `main` doesn't require: it has never passed. With no newer run, or one that failed or was skipped, it is `FAILED`: a check cancelled and never run again blocks. So does one cancelled after it had a runner or a step.
- **A failure followed by a passing re-run blocks** (`FAILED-THEN-PASSED`), because a re-run can hide a flaky test. It passes only when accepted with `--accept-flaky '<check name>=<owner/repo>#<issue>'`, citing an existing issue that tracks that flake (Alexis, 2026-11-29). **The verify report records each accepted check and its issue link.** Accepting is the owner's call: a session cites the issue Alexis names, or stops and asks.
- **The mutation report** (#83, scope and tool decided by Alexis): for a merge that changes Go code, run `scripts/mutation-report.sh --repo <clone> <merge sha>` and put its section in the verify report as it is. It lists the changes to the merge's Go lines that no test fails on. **It never holds verify:** there is no threshold, and what to do about a survivor is a person's or a later item's call. Exit 3 is a section that isn't complete, stopped at 10 minutes or not run: record it, never describe it as "no survivors". It runs mutants in a container only; never run them on the machine itself.
- Approver: the evidence, then Alexis for any deferral.

## On fail
- A fail triggers the rollback criteria and a new ticket.
- Inconclusive stays in verify, with a longer window or more data.

## Next stage
done: set the Project's `Stage` to `done` (`scripts/tracker-gh.sh set-stage <repo> <n> done`), then close the issue with its own operation (`scripts/tracker-gh.sh close <repo> <n>`). `manifest.sh advance … done` does both, then posts the closing comment, the item's appetite against its actual time, on the issue and on its pull request (`scripts/appetite.sh`, #11). When the mirror is deferred or fails, that comment isn't posted: after the close, run `scripts/appetite.sh post MANIFEST issue` and `… pr`. `set-stage` never closes an issue (#26). An exit 4 from either (budget spent, or a rate limit not waited out) is logged as "deferred" and retried at the next stop.

## Open questions
- Single-environment projects with no CD, such as RMP: verify runs in a deploy window, so it may lag the merge by days. `scripts/train.sh pending` lists what waits; `open` deploys and arms the teardown, `join` adds an item to an open window with the test data it owns, and `close` tears down as soon as the checks are done, never waiting for the three-hour limit ([ADR-002](../docs/adr/ADR-002.md)). The deploy event is the row `open` writes.
