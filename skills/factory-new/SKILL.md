---
name: factory-new
description: Create an AI Software Factory artifact file (manifest, context packet, spec, compiled prompt, review, verify report) for a work item from its template, with schema-valid frontmatter. Use whenever a factory stage needs a new artifact file, or when the user types /factory-new TYPE OWNER/REPO#N.
---

# /factory-new TYPE OWNER/REPO#N [key=value...]

Agents create a work item's artifact files only this way, never by writing the file by hand ([standards/artifacts.md](../../standards/artifacts.md), Alexis, 2026-11-29).

`FACTORY` is the factory repo: the directory two levels above this file. Resolve the symlink: `FACTORY="$(cd "$(dirname "$(readlink -f <this file>)")/../.." && pwd)"`.

## Steps

1. **Run** `"$FACTORY/scripts/factory-new.sh" TYPE OWNER/REPO#N [key=value...]`.
   - `TYPE` is one of `manifest`, `context-packet`, `spec`, `review`, `verify-report`, `compiled-prompt`.
   - A manifest needs `title=...`. A compiled prompt takes `stage=<stage>` (default `execute`) and gets the next free `prompt-<stage>-<n>.md`.
   - It prints the path it wrote.
2. **Exit 1, the file exists:** don't overwrite or delete it. Edit the existing file, or stop and report.
3. **Exit 1, the render is invalid:** it names the field (an unknown key, or a bad value). Fix the arguments. Never widen the schema to pass.
3a. **Exit 2, a compiled prompt refused (#102):** the item's manifest is missing, unreadable or empty; it is not in an entry of the prompt's stage; or that entry's `entered` is missing or not a bare time (`YYYY-MM-DDThh:mm:ssZ`, unquoted). Nothing is written. Fix the manifest (open the stage entry with `scripts/manifest.sh`), never the check. A refused fresh-session check passes its own exit code through (1: same session).
4. **Fill the body** in the file written: the template's sections and its HTML comments. The frontmatter keys come from the schema `schemas/<type>.schema.yaml`. Change them only with `scripts/manifest.sh set`, which refuses an unknown key, or by an edit that `scripts/artifact-check.sh <file>` then passes.
5. **Check** with `"$FACTORY/scripts/artifact-check.sh" <file>` before the stage's gate. `manifest.sh advance` runs it again on the whole work directory.

**Not through this command.** An `environment` manifest and a `baseline` belong to a repo's environment, not to a work item: copy `templates/environment.md` or `templates/baseline.md`, fill it in, and run the validator on it (#266). A phase `report` names a phase, not a work item: copy `templates/report.md`, fill it in, and run the validator on it. `escalation` has no template until factory#23.

## Changelog

| Date | Change |
|---|---|
| 2026-12-26 | v0.3. `environment` and `baseline` are not made by this command (#266). |
| 2026-12-11 | v0.2. Step 3a: the compiled-prompt refusals (#102 Q2, Q3, review I3). |
| 2026-11-29 | v0.1. Created (factory#21). |
