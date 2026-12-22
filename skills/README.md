# skills/

Markdown skills that agents load to do one kind of work.

| Skill | Does |
|---|---|
| [`factory-new`](factory-new/SKILL.md) | `/factory-new TYPE OWNER/REPO#N`: creates a work item's artifact file from its template with schema-valid frontmatter; agents create artifact files only this way ([standards/artifacts.md](../standards/artifacts.md)). Installed with `make install-skill` |
| [`factory-run`](factory-run/SKILL.md) | The entry command, `/factory-run OWNER/REPO#N`: takes one work item through its stages from its manifest, stopping only at a human gate. Install with `make install-skill` ([ADOPTING §9](../docs/ADOPTING.md#9-running-work-items-local-config-and-factory-run)) |
| [`go`](go/SKILL.md) | Write and review Go by 40 rules from the Go Senior-Level Handbook, each with its source at a pinned commit; the target repo's own Go rules win. Loaded for a repo that lists it in its `standards:` block, `skills: [go]` (#149) |
| [`repo-standards`](repo-standards/SKILL.md) | Produce a work item's branch name, commit messages, PR body and issue body from the target repo's own standards, read through `scripts/repo-standards.sh` |

A repo's work loads the skills its `standards:` block lists (`skills`, read with `scripts/repo-standards.sh OWNER/REPO skills`); how to add one: [ADOPTING §3](../docs/ADOPTING.md#declare-the-repos-standards). Inside `factory run` the prompt carries them, with those an item's `skill:<name>` labels and its spec add (#222; [`stages/execute.md`](../stages/execute.md)).

Planned: the communication skill (factory#14).
