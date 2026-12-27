# Artifacts: types, schemas, /factory-new and the validator

**Rule** (Alexis, 2026-11-29, factory#21). Each artifact type has a schema and a template. The schema covers the frontmatter fields, their types and allowed values, and `type` and `schema_version`. Agents create artifact files only through `/factory-new`. A validator runs before every commit of the notes repo and at every gate.

**Why.** Agents wrote artifacts by hand, and nothing checked their shape. A stray key was written into a manifest and only noticed by eye. Before this standard, 35 of 39 manifests failed a schema built from the template: 29 had keys the template lacked, 16 had no `claimed_at`, and 6 were not valid YAML. The 41 other artifacts had no frontmatter at all.

## Types

| `type` | Schema | Template | File | Identity |
|---|---|---|---|---|
| `manifest` | [`schemas/manifest.schema.yaml`](../schemas/manifest.schema.yaml) | [`templates/manifest.md`](../templates/manifest.md) | `<work dir>/manifest.md` | `id`, `repo` |
| `context-packet` | [`schemas/context-packet.schema.yaml`](../schemas/context-packet.schema.yaml) | [`templates/context-packet.md`](../templates/context-packet.md) | `<work dir>/context.md` | `work_item` |
| `spec` | [`schemas/spec.schema.yaml`](../schemas/spec.schema.yaml) | [`templates/spec.md`](../templates/spec.md) | `<work dir>/spec.md` | `work_item` |
| `compiled-prompt` | [`schemas/compiled-prompt.schema.yaml`](../schemas/compiled-prompt.schema.yaml) | [`templates/compiled-prompt.md`](../templates/compiled-prompt.md) | `<work dir>/prompt-<stage>-<n>.md`, or a phase prompt | `work_item` or `phase` (one, never both) |
| `review` | [`schemas/review.schema.yaml`](../schemas/review.schema.yaml) | [`templates/review.md`](../templates/review.md) | `<work dir>/review.md`, or `review-N.md` for each review attempt | `work_item` |
| `verify-report` | [`schemas/verify-report.schema.yaml`](../schemas/verify-report.schema.yaml) | [`templates/verify-report.md`](../templates/verify-report.md) | `<work dir>/verify.md` | `work_item` |
| `report` | [`schemas/report.schema.yaml`](../schemas/report.schema.yaml) | [`templates/report.md`](../templates/report.md) | a phase report | `phase` |
| `escalation` | [`schemas/escalation.schema.yaml`](../schemas/escalation.schema.yaml) | none yet | `<work dir>/gate-decision*.md` | `work_item`. A placeholder: factory#23 defines its fields |
| `environment` | [`schemas/environment.schema.yaml`](../schemas/environment.schema.yaml) | [`templates/environment.md`](../templates/environment.md) | `<work root>/../env/<environment>.md` | `project`, `environment` |
| `baseline` | [`schemas/baseline.schema.yaml`](../schemas/baseline.schema.yaml) | [`templates/baseline.md`](../templates/baseline.md) | `<work root>/../baselines/` | `project`, `measured` |

**Not file artifacts.** `templates/ticket.md` (the issue body) and `templates/pr.md` (the PR description) are tracker text, so they carry no frontmatter. They pass `scripts/public-artifact-check.sh` instead ([public-artifacts.md](public-artifacts.md)).

## Schemas

- JSON Schema 2020-12, written as YAML, one file per type in `schemas/`.
- Every type has `type` (a const naming the type) and `schema_version` (the integer `1` today).
- **Unknown keys fail** (`additionalProperties: false`), for every type.
- **Manifest.** The required fields are `id`, `title`, `stage`, `issue`, `pr`, `branch`, `repo`, `artifacts`, `stages` (each with `name`, `entered`, `left`, `gate_evidence`), `updated` and `external_updated`. `owner` (a string, or null) and `claimed_at` (an ISO 8601 UTC timestamp, or null) are optional. So are the backlog fields: `backlog_order` (an integer), `appetite` (`half day` \| `1 day` \| `2 days`) and `blocked_by` (a list of `OWNER/REPO#N`). `repairs` (`OWNER/REPO#PR`, optional) names the merged pull request of the same repo that didn't work, or broke something, once on `main`, and that this item puts right; `factory metrics` counts it as a change failure (#12). A gap that the pull request's own review found and left open isn't one. How an item ended (#64): `closed_as` (`completed` \| `duplicate` \| `merged` \| `wont-do`) is required when `stage` is `done` and refused before; `superseded_by` (`OWNER/REPO#N`) only with `duplicate` or `merged`. A closed stage entry has `left` with `gate_evidence`, or `left` with `reopened` (the reason it was sent back by `manifest.sh reopen`, never gate evidence), never both. `stage` takes `factory.yaml`'s stages plus `done`, and a test keeps the two lists equal. Timestamps are ISO 8601 UTC to the second.
- **Prose types.** These have a small block: `type`, `schema_version`, `work_item` (`OWNER/REPO#N`) or `phase`, and `created` (`YYYY-MM-DD`). The body stays free Markdown.
- **Changing a schema.** Bump `schema_version` when an existing valid file would stop validating, and migrate the files in the same change.

## A paid environment

One environment manifest per environment (#24 D6). Its frontmatter is the present: `window` (null, or the open one: id, owner, commit, start, deadline, a digest of the settings, riders with their test data, and every resource its teardown may destroy), `next_window` (a date, or null: not scheduled) and `events`. Its body is the history, one section per window, appended and never rewritten.

`events` names the deploy events file: CSV, one row per deploy attempt, a failed one too, with exactly this first line:

```
id,repo,environment,commit,previous_commit,started,finished,outcome,items,window
```

`outcome` is `success`, `failed` or `stopped`; `commit` is the full id; the times are ISO 8601 UTC. A row that breaks this refuses the whole file, since it could be the last deploy.

`factory train pending OWNER/REPO` (`scripts/train.sh`) reads all three.

`factory train open`, `join`, `record`, `close` and its timer write them (#267, [ADR-002](../docs/adr/ADR-002.md)). Nobody edits an open `window` by hand, except to [repair a damaged one](../docs/ADOPTING.md#repairing-a-damaged-window-file-by-hand): the teardown compares it with its own copy and refuses one that differs. It destroys what the window lists and the window's deploy labelled, nothing else.

## /factory-new

`scripts/factory-new.sh TYPE OWNER/REPO#N [key=value...]`, with the skill [`skills/factory-new`](../skills/factory-new/SKILL.md) as the agent's entry to it.

- It renders the type's template into the item's `work_dir`, found from the local config. It fills in the frontmatter and the common placeholders (`<id>`, `<title>`, `<OWNER/REPO#N>`, the dates).
- It validates the result before writing it. An invalid render writes nothing (exit 1). A check that cannot run (a missing schema, Docker down) writes nothing either (exit 2).
- It never overwrites a file (exit 1).
- `report` names a phase, not a work item, so it is written from `templates/report.md` by hand. `environment` and `baseline` belong to a repo, and are written from their templates the same way. `FACTORY_REPORTS` is a validator root, so the notes-repo hook refuses a report there without frontmatter and a `type`. `escalation` has no template until factory#23.
- `/factory-run` creates artifact files only this way.
- `scripts/manifest.sh set` refuses a key that `schemas/manifest.schema.yaml` doesn't define.

## The validator

`scripts/artifact-check.sh [--require-type] PATH...` takes files or directories. It reads each Markdown file's `type` and checks the frontmatter against that type's schema. Its roots are the work roots (`scripts/factory-config.sh roots`) and the `FACTORY_PROMPTS` and `FACTORY_REPORTS` directories (`scripts/factory-config.sh env`). A Markdown file under a root must carry frontmatter with a `type`; elsewhere a file without one is not an artifact and is skipped. The rules run in the pinned uv container (`scripts/artifact_check.py`, PEP 723: `jsonschema`, `pyyaml`). Timestamps stay strings, as written.

| Exit | Means |
|---|---|
| 0 | every artifact valid |
| 1 | a violation, printed as `<file>: <field>: <rule>`. Also: a Markdown file under a root (or any file, with `--require-type`) with no frontmatter or no `type`, or frontmatter that is not valid YAML |
| 2 | usage, an unknown `type`, a missing or broken schema, or the container failed |

## Where it runs

| Where | How |
|---|---|
| At every gate | `scripts/manifest.sh advance` refuses a next stage that is not one of the schema's `stage` values (exit 2, nothing written). It runs `artifact-check.sh --require-type <work dir>` before it sets `left`; a violation blocks the advance (exit 1, nothing written). After writing, it checks the manifest itself; a violation restores the previous content (exit 1) |
| Before every commit of the notes repo | `hooks/notes-pre-commit` checks the staged Markdown files, with the roots above: a staged file under a work root, `FACTORY_PROMPTS` or `FACTORY_REPORTS` needs frontmatter with a `type`. It refuses a staged file that also has unstaged changes, because it checks the working copy. Install it with `make install-notes-hook`: a local, uncommitted link into `FACTORY_NOTES_REPO`'s hooks, the same model as `make install-skill`. `resume.sh` warns (`check.notes_hook=WARN`) while it isn't installed. The install refuses to replace another pre-commit hook |
| By hand | `scripts/artifact-check.sh <path>` |
| Writing a value | `manifest.sh advance` double-quotes gate evidence that would not be a plain YAML scalar (a `: ` or ` #` inside it, for example) |

## Migration (once)

`scripts/artifact-migrate.sh` gives the existing artifacts in the local config's locations (the work roots, `FACTORY_PROMPTS` and `FACTORY_REPORTS`) the frontmatter their schemas need:

- **Manifests** get `type`, `schema_version`, a missing `claimed_at: null`, `blocked_by` rewritten as `OWNER/REPO#N`, and, when `done` with no `closed_as`, `closed_as: completed` (#64). A value whose line is not valid YAML is double-quoted.
- **Prose** gets its block, with the type taken from the file name. A name that maps to no type stops the run before anything is written.
- It is idempotent. Run it once, then commit the notes repo on its own.

## References

- JSON Schema. *Draft 2020-12* (Core and Validation). https://json-schema.org/draft/2020-12
- python-jsonschema documentation. https://python-jsonschema.readthedocs.io/
- PyYAML documentation. https://pyyaml.org/wiki/PyYAMLDocumentation
- PEP 723, *Inline script metadata*. https://peps.python.org/pep-0723/
- uv. *Running scripts*. https://docs.astral.sh/uv/guides/scripts/
- Git. *githooks*. https://git-scm.com/docs/githooks
- factory#21. https://github.com/ae-lexs/ai-software-factory/issues/21

## Changelog

| Date | Change |
|---|---|
| 2026-11-29 | v0.1. Created (factory#21): eight types, schemas, `/factory-new`, the validator, the gate and the notes-repo hook, the one-off migration. |
| 2026-11-29 | v0.2. Review fixes (factory#21): `FACTORY_PROMPTS` and `FACTORY_REPORTS` are validator roots; `advance` refuses an unknown stage and checks the manifest it writes; `/factory-new` passes the check's exit 2 through; `claimed_at` is a timestamp or null. |
| 2026-12-05 | v0.3. The manifest's `closed_as`, `superseded_by` and an entry's `reopened`; the migration adds `closed_as: completed` (#64). |
| 2026-12-26 | v0.4. Two types, `environment` and `baseline`; the deploy events file; the manifest's `live_check` (#266). |
| 2026-12-26 | v0.5. An open `window` holds a digest of the settings and every resource its teardown may destroy; `factory train` writes it (#267, ADR-002). |
| 2026-12-27 | v0.6. The manifest's `repairs` (#12). |
