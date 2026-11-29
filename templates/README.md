# templates/

Templates for the artifacts a stage produces. The artifact is the handoff between stages, so its shape lives here. Each template is based on what a real work item produced (RMP #34 and #40); where a template has no instance yet, it says so.

Each file artifact's template starts with frontmatter naming its `type`, checked against `schemas/<type>.schema.yaml` ([standards/artifacts.md](../standards/artifacts.md)). Create the files with `/factory-new` (`scripts/factory-new.sh TYPE OWNER/REPO#N`), never by hand.

| Template | `type` (schema) | Stage | Lives at (target repo) |
|---|---|---|---|
| [manifest.md](manifest.md) | `manifest` ([schema](../schemas/manifest.schema.yaml)) | all | `docs/work/<id>/manifest.md` |
| [context-packet.md](context-packet.md) | `context-packet` ([schema](../schemas/context-packet.schema.yaml)) | context | `docs/work/<id>/context.md` |
| [spec.md](spec.md) | `spec` ([schema](../schemas/spec.schema.yaml)) | spec | `docs/work/<id>/spec.md` (the full spec) |
| [ticket.md](ticket.md) | none: tracker text | spec | the tracker issue body (short, public) |
| [compiled-prompt.md](compiled-prompt.md) | `compiled-prompt` ([schema](../schemas/compiled-prompt.schema.yaml)) | execute | `docs/work/<id>/prompt-<stage>-<n>.md`; a phase prompt names `phase:` |
| [pr.md](pr.md) | none: tracker text | execute | the pull request title and description |
| [review.md](review.md) | `review` ([schema](../schemas/review.schema.yaml)) | review | `docs/work/<id>/review.md`, on the PR head |
| [verify-report.md](verify-report.md) | `verify-report` ([schema](../schemas/verify-report.schema.yaml)) | verify | `docs/work/<id>/verify.md` |
| [report.md](report.md) | `report` ([schema](../schemas/report.schema.yaml)) | a phase | the phase's run report (written by hand from the template, then checked) |
| none yet | `escalation` ([schema](../schemas/escalation.schema.yaml)) | any gate | `docs/work/<id>/gate-decision*.md`; factory#23 defines it |

Not written yet: an ADR template (projects keep their own, MADR-style) and a standalone evidence record (evidence rows live in the context packet and the ticket).

Every template that has a decision section carries the ownership rule: **Alexis owns essential design decisions.** An agent may present options, evidence and trade-offs, and may flag a missing decision, but may never choose an option or write "we decided". A decision already recorded in an ADR or the execution plan is cited and passes the gate. A new design concern is marked **needs human approval** and blocks the gate until Alexis answers. (v0.1.)
