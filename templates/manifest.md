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
    left: null           # set with gate_evidence, or with reopened (manifest.sh reopen)
    gate_evidence: null  # link to the artifact or check that proves the gate passed
updated: <ISO 8601 UTC>           # when this manifest last changed
external_updated: <ISO 8601 UTC>  # the tracker's last-updated timestamp at that time
---

# Work item <id>: <title>

<!--
Manifest template v0.11 (#64: closed_as, superseded_by, reopened, reopen; v0.8: the appetite needs no approval up to 2 days, #125; v0.9: threat_class and the attempt override line, #177; v0.10: live_check, #266; v0.11: repairs, #12). Lives in the target repo at docs/work/<id>/manifest.md.
Create it with /factory-new (scripts/factory-new.sh manifest OWNER/REPO#N
title=...). Its frontmatter is checked against schemas/manifest.schema.yaml:
an unknown key fails, and manifest.sh set refuses one. Optional keys the
schema admits: backlog_order (integer), appetite (half day | 1 day | 2 days;
the budget recorded at the spec gate, up to 2 days with no approval and
anything bigger split (#125), required to go from spec to execute),
threat_class (mistakes | adversarial; recorded at the spec gate, required to
close spec and to enter execute, #177), live_check (owed | done; the spec
stage sets owed when the change needs a check in a paid environment, verify
changes it to done, #266), repairs (OWNER/REPO#PR: the merged pull request
that did not work, or broke something, once on main, and that this item puts
right; the change failure rate counts it, #12), blocked_by (a list of OWNER/REPO#N), closed_as (completed |
duplicate | merged | wont-do; required on done, refused before it) and
superseded_by (OWNER/REPO#N; required for duplicate and merged, else refused).
A stage entry may carry `reopened: <reason>` instead of gate_evidence. Reopened
for a split item's next planned pull request, the reason starts `planned PR <k>`:
then it isn't counted as sent back (#12).
Execute attempt 3 or later opens only with Alexis's line in this file's body,
exactly `Override: execute attempt <n>, Alexis <YYYY-MM-DD>, <https link>`
(manifest.sh advance and reopen check it, #177).

The work item, not the agent, remembers where it is. An entry skill reads this
frontmatter and factory.yaml, then loads the contract for `stage`.

Leaving a stage:
- A stage ends only when its gate passes. The agent does the gate's work
  inside the stage, writes the output, runs the gate, then sets `left` and
  `gate_evidence` together, appends the next stage's entry, and advances `stage`.
- `left` is never set without `gate_evidence`, except by `manifest.sh reopen`,
  which sets `reopened: <reason>` in its place (see Going back). The evidence is a link to the
  artifact or check that proves the gate passed: for review, the committed
  review.md on the PR head; for execute, the green check run; for verify, the
  verify report. A timestamp means something only if the gate's work happened
  between `entered` and `left`.
- A deferred gate item is not evidence. Link the deferral (Alexis's note and its
  follow-up issue) and say so in the log.

Split items (#141). An item split into PRs that each merge on their own gets
stages.execute.retry_budget execute attempts per planned PR. It declares the
plan on one line of the body, written at the start of the line:
  Split plan: <n> PRs, <YYYY-MM-DD>, <https link to the decision>
and opens each planned PR with a log row:
  manifest.sh log MANIFEST 'split (pr)' 'pr=<k>: <title>'
Its override line names the PR: Override: PR <k> execute attempt <n>, ...
A PR beyond the plan needs Alexis (factory manifest attempt --help).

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
Closed work is `done`, with `closed_as`: `advance … done` writes `completed`;
an item that didn't finish ends with `manifest.sh close-unfinished`.

Going back. `advance` moves forward only. To send work back (an *On fail*
rule), `manifest.sh reopen MANIFEST STAGE REASON`: the entry it leaves gets
`left` and `reopened: REASON` (never gate evidence), a new entry opens for
STAGE, and the log row reads "<cur> ⟲ STAGE".
-->

## Log

<!--
One row per stage close or notable event, appended, never rewritten.
Stage: the stage, or "a → b" for a transition. Change: what was done; the gate
evidence (commit, check run, artifact); anything notable (a re-run, a renamed
test, a caveat on the timing). Short: a reader rebuilds the report from these rows.
Rows only the coordinator writes, never the child: "run (attempt)" (factory
run-attempt, its launch and end, #138) and "run (iteration)" (factory
iteration, after each child: the stage's exit predicate, moved, streak and
next, from the checks' own output and the review's findings list, #139).
-->

| When (UTC) | Stage | Change |
|---|---|---|
| <ISO 8601 UTC> | context | <what was done>. Gate: <evidence>. <anything notable> |
