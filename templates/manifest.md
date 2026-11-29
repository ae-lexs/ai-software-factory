---
id: <id>                 # the tracker's issue number, used as docs/work/<id>/
title: <title>
stage: context           # one of: context, spec, split, execute, review, verify, done
issue: <link>
pr: <link or null>
branch: <branch or null>
repo: <owner/name>
artifacts:               # links to every artifact this work item has produced
  - <link>
updated: <ISO 8601 UTC>           # when this manifest last changed
external_updated: <ISO 8601 UTC>  # the tracker's last-updated timestamp at that time
---

# Work item <id>: <title>

<!--
Manifest template v0.1. Lives in the target repo at docs/work/<id>/manifest.md.

The work item, not the agent, remembers where it is. An entry skill reads this
frontmatter and factory.yaml, then loads the contract for `stage`. A stage ends
only when its gate passes; the agent writes the output, runs the gate, then
advances `stage` and `updated`.

The tracker is the source of truth. Sync before acting: if the tracker's
updated time is newer than `external_updated`, pull it first. Writes go to the
tracker first, then back into this file.
-->

## Log

| Date | Stage | Change |
|---|---|---|
| | | |
