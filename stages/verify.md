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
- **Waiting for the checks on the merge commit is part of this gate, not watching CI** (Alexis, 2026-11-29). Poll them with backoff (30 s, then 30 s longer each time, at most 120 s between polls) for at most **10 minutes**, about twice the typical CI time. Verify passes only once every check has finished green (#34). Still pending at 10 minutes: stop, checkpoint the names of the pending checks, and report. Never wait past the cap, and never retry in a loop.
- Approver: the evidence, then Alexis for any deferral.

## On fail
- A fail triggers the rollback criteria and a new ticket.
- Inconclusive stays in verify, with a longer window or more data.

## Next stage
done: set the Project's `Stage` to `done` and close the issue.

## Open questions
- Single-environment projects such as RMP, with no CD: verify runs as the last step of a paid deploy session, so it may lag the merge by days.
