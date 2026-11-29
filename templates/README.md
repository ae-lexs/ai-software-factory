# templates/

Templates for the artifacts a stage produces. The artifact is the handoff between stages, so its shape lives here. Each template is based on what a real work item produced (RMP #34 and #40); where a template has no instance yet, it says so.

| Template | Stage | Lives at (target repo) |
|---|---|---|
| [manifest.md](manifest.md) | all | `docs/work/<id>/manifest.md` |
| [context-packet.md](context-packet.md) | context | `docs/work/<id>/context.md` |
| [ticket.md](ticket.md) | spec | the tracker issue body (short, public) and `docs/work/<id>/spec.md` (the full spec) |
| [compiled-prompt.md](compiled-prompt.md) | execute | `docs/work/<id>/prompt-<n>.md` |
| [pr.md](pr.md) | execute | the pull request title and description |
| [review.md](review.md) | review | `docs/work/<id>/review.md`, on the PR head |
| [verify-report.md](verify-report.md) | verify | `docs/work/<id>/verify.md` (no instance yet) |

Not written yet: an ADR template (projects keep their own, MADR-style) and a standalone evidence record (evidence rows live in the context packet and the ticket).

Every template that has a decision section carries the ownership rule: **Alexis owns essential design decisions.** An agent may present options, evidence and trade-offs, and may flag a missing decision, but may never choose an option or write "we decided". A decision already recorded in an ADR or the execution plan is cited and passes the gate. A new design concern is marked **needs human approval** and blocks the gate until Alexis answers. (v0.1.)
