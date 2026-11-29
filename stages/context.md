# Stage: context

**Purpose.** Describe the world as it is ("grow the elephant") for a ticket or an idea, so that spec starts from evidence, not memory. Source: [DESIGN.md](../docs/design/DESIGN.md) §5.1.

## Inputs
- A tracker issue at `Stage` = `context` on the Project, or an idea written as one.

## Outputs
- A **context packet** in `docs/work/<id>/context.md`, from [`templates/context-packet.md`](../templates/context-packet.md).
- **Evidence records** for every data access: question, exact query, raw output (redacted), meaning.
- The **manifest** `docs/work/<id>/manifest.md`, created from [`templates/manifest.md`](../templates/manifest.md).
- A **findings** artifact when evidence contradicts the ticket.
- **Documentation gaps as findings:** a feature document, ADR, runbook or plan entry that is missing, outdated or contradicted by the code. Each gap is listed in the packet with its evidence, so spec can name the fix in the definition of done (row D).

## Context loaded
- The target repo on latest `main`: code genealogy, ADRs, execution plan, feature documents.
- Live data and observability through the read-only identity, or committed evidence when nothing is deployed.

## Skills
- None yet.

## Permissions
- **Read-only.** Data and observability reads go through a dedicated viewer identity by impersonation (read-only by credential, not by promise).
- Writes only this stage's own artifacts (`docs/work/<id>/`, tracker comments).
- Query budgets: statement timeout, row limits, `EXPLAIN` before large scans.

## Gate
- Checkable predictions that hold against `main` and live data.
- Every claim cites code, a query or a trace.
- Unknowns are listed.
- Redaction passes.
- Approver: the gate's checks, then Alexis for anything marked `needs-human-approval`.

## On fail
- Stay in context.
- A findings artifact goes back to the tracker when the ticket's premise is wrong.

## Next stage
spec

## Open questions
- When a feature warrants a dossier update.
