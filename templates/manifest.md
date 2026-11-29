---
type: manifest          # schemas/manifest.schema.yaml (standards/artifacts.md)
schema_version: 1
id: <id>                 # the tracker's issue number, used as docs/work/<id>/
title: <title>
stage: context           # current stage: context, spec, split, execute, review, verify, done
issue: <issue link>
pr: null                 # link to the pull request, once there is one
branch: null             # the work branch, once there is one
repo: <owner/name>
owner: null              # session id holding the item (scripts/claim.sh); null when free
claimed_at: null         # when that session claimed it (ISO 8601 UTC)
artifacts:               # links to every artifact this work item has produced
  - <issue link>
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
Manifest template v0.6. Lives in the target repo at docs/work/<id>/manifest.md.
Create it with /factory-new (scripts/factory-new.sh manifest OWNER/REPO#N
title=...). Its frontmatter is checked against schemas/manifest.schema.yaml:
an unknown key fails, and manifest.sh set refuses one. Optional keys the
schema admits: backlog_order (integer), appetite (half day | 1 day | 2 days),
blocked_by (a list of OWNER/REPO#N).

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

Owner. A session claims the item before it starts a stage and releases it
when the stage closes: scripts/claim.sh claim|release <this file>. A session
that finds `owner` set to another session stops and reports; it never takes
the claim over. Only Alexis clears a stale claim (release --by-alexis).

Checkpoints. Inside a stage, the owner appends a row with the stage written as
"<stage> (checkpoint)" at each milestone (scripts/checkpoint.sh): what is done,
and what comes next. At session start, scripts/resume.sh reads the last
checkpoint of the current stage visit, and the stage continues from there.

The log is the record that survives an interrupted session:
- Every stage close appends one log row, in the same commit that sets `left`
  and `gate_evidence`. A stage is not closed until its row is written.
- A failed gate is logged too (what failed, where the work went back to), as
  are red runs, re-runs and anything a reviewer would want to know.
- The phase or final report is assembled from this log and the frontmatter,
  not from session memory. If a session stops, the next one resumes from here.

Who owns what (adapters/tracker.md). The tracker owns its own data: the
body, comments, an answered decision. Sync before acting: if the tracker's
updated time is newer than `external_updated`, read its changes first. This
manifest owns `stage`: advance it here, then mirror it to the tracker with the
adapter's `set stage`. A mirror that disagrees is reset from here and logged.
Closed work is `done`.
-->

## Log

<!--
One row per stage close or notable event, appended, never rewritten.
Stage: the stage, or "a → b" for a transition. Change: what was done; the gate
evidence (commit, check run, artifact); anything notable (a re-run, a renamed
test, a caveat on the timing). Short: a reader rebuilds the report from these rows.
-->

| When (UTC) | Stage | Change |
|---|---|---|
| <ISO 8601 UTC> | context | <what was done>. Gate: <evidence>. <anything notable> |
