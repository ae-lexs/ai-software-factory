---
id: <id>                 # the tracker's issue number, used as docs/work/<id>/
title: <title>
stage: context           # current stage: context, spec, split, execute, review, verify, done
issue: <link>
pr: <link or null>
branch: <branch or null>
repo: <owner/name>
artifacts:               # links to every artifact this work item has produced
  - <link>
stages:                  # one entry per stage entered, in order
  - name: context
    entered: <ISO 8601 UTC>
    left: null           # set only together with gate_evidence
    gate_evidence: null  # link to the artifact or check that proves the gate passed
updated: <ISO 8601 UTC>           # when this manifest last changed
external_updated: <ISO 8601 UTC>  # the tracker's last-updated timestamp at that time
---

# Work item <id>: <title>

<!--
Manifest template v0.2. Lives in the target repo at docs/work/<id>/manifest.md.

The work item, not the agent, remembers where it is. An entry skill reads this
frontmatter and factory.yaml, then loads the contract for `stage`.

Leaving a stage:
- A stage ends only when its gate passes. The agent does the gate's work
  inside the stage, writes the output, runs the gate, then sets `left` and
  `gate_evidence` together, appends the next stage's entry, and advances `stage`.
- `left` is never set without `gate_evidence`. The evidence is a link to the
  artifact or check that proves the gate passed: for review, the committed
  review.md on the PR head; for execute, the green check run; for verify, the
  verify report. A timestamp means something only if the gate's work happened
  between `entered` and `left`.
- A deferred gate item is not evidence. Link the deferral (Alexis's note and its
  follow-up issue) and say so in the log.

The tracker is the source of truth. Sync before acting: if the tracker's
updated time is newer than `external_updated`, pull it first. Writes go to the
tracker first, then back into this file. Keep the tracker's `stage:<name>`
label in step with `stage`; closed work is `stage:done`.
-->

## Log

| When (UTC) | Stage | Change |
|---|---|---|
| | | |
