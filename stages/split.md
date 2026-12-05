# Stage: split

**Purpose.** Cut a spec into tickets of one to two days, each shipping a tangible outcome. Source: [DESIGN.md](../docs/design/DESIGN.md) §5.3.

## Inputs
- The approved spec.

## Outputs
- Child tracker issues, each from [`templates/ticket.md`](../templates/ticket.md), linked from the parent, each with its own manifest.

## Context loaded
- The spec, plus the target repo's branching rules (in RMP: every branch from `main`, never stacked).

## Skills
- None yet.

## Permissions
- **Read-only** toward code and infrastructure.
- Writes tracker issues and manifests.

## Gate
- Each ticket's definition of done names an artifact whose state changes.
- Independently deployable and revertible.
- One kind of change per ticket (structure or behaviour).
- Breaking changes split into expand, migrate, contract.
- A flag wherever behaviour changes.
- Approver: Alexis.

## On fail
- Back to spec when a ticket cannot meet the gate without changing the spec: `scripts/manifest.sh reopen MANIFEST <stage> "<reason>"`, with `needs-human-approval` (changing the spec is Alexis's call).

## Next stage
execute, once per ticket.

## Open questions
- How tickets that depend on each other are ordered without stacked branches (each waits for the previous merge).
