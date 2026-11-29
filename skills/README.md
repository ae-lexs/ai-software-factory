# skills/

Markdown skills that agents load to do one kind of work.

| Skill | Does |
|---|---|
| [`factory-new`](factory-new/SKILL.md) | `/factory-new TYPE OWNER/REPO#N`: creates a work item's artifact file from its template with schema-valid frontmatter; agents create artifact files only this way ([standards/artifacts.md](../standards/artifacts.md)). Installed with `make install-skill` |
| [`factory-run`](factory-run/SKILL.md) | The entry command, `/factory-run OWNER/REPO#N`: takes one work item through its stages from its manifest, stopping only at a human gate. Install with `make install-skill` ([ADOPTING §9](../docs/ADOPTING.md#9-running-work-items-local-config-and-factory-run)) |

Planned: the communication skill (factory#14).
