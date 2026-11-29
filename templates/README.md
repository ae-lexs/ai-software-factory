# templates/

Templates for the artifacts a stage produces: the work-item manifest, the spec, the ADR, the evidence record. The artifact is the handoff between stages, so its shape lives here. Empty for now.

Every template that has a decision section carries the ownership rule: **Alexis owns essential design decisions.** An agent may present options, evidence and trade-offs, and may flag a missing decision, but may never choose an option or write "we decided". A decision already recorded in an ADR or the execution plan is cited and passes the gate. A new design concern is marked **needs human approval** and blocks the gate until Alexis answers. (v0.1.)
