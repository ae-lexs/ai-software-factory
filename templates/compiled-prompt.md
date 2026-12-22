---
type: compiled-prompt
schema_version: 1
work_item: <OWNER/REPO#N>
created: <YYYY-MM-DD>
---

# Compiled prompt <prompt-id>: <work item id>, <stage>

<!--
Compiled prompt template v0.13 (v0.13: Inputs lists the repo's skills, #149; v0.12: inside factory run the coordinator keeps this file's frontmatter, Prompt id and Stage entered, and renders the rest self-contained, internal/prompt, #215; stages/execute.md, DESIGN.md §4 point 4; v0.5: the Known failure classes standing rule, #96; v0.6: Ran in session read as the first backticked id after the label, and the per-attempt check, #41; v0.7: Stage entered ties the prompt to its execute entry, #41 review attempt 2; v0.8: a field ends at the next **Label:** on its line, #102; v0.9: two execute attempts, then merge or park, #177; v0.10: execute attempt 2 continues in the same session, #188; v0.11: Continues, a factory run continuation, #141 D4).
Frontmatter: checked against schemas/compiled-prompt.schema.yaml (standards/artifacts.md).
Create the file with /factory-new (scripts/factory-new.sh compiled-prompt OWNER/REPO#N),
never by hand. A phase prompt (not a work item's) names `phase:` in place
of `work_item:`.
An execute prompt is an artifact with its own id, built from this template plus
the ticket and spec. The executor works from it alone and writes back the run
report it names. Store it at docs/work/<id>/prompt-<n>.md, or link it from the
manifest's artifacts if it lives elsewhere.

Shape taken from the phase briefs Alexis carried from voice Claude to Claude
Code in phases 5 to 7 (goal, standing rules, numbered steps, final report).
Those briefs were pasted into the session, not stored with an id; this template
is the step that makes them artifacts.

Id: <work item id>-<stage>-<n>, e.g. 40-execute-1. A re-issued prompt gets a new n.

Ran in session: filled when the prompt is stored, with the id of the session
that runs it. The check reads the first backticked id after the label, so prose
before or after it is allowed (#41). The field ends at the next **Label:** on
its line (#102 D2 a): an id written without backticks before another field is
no id, and the check refuses it. The manifest's owner holds a session id
only while a stage is claimed; this field keeps it. Before step 1, the run
checks it is not the session that ran the previous prompt (except an execute
retry after a failed review), and stops if it is:
  scripts/session-check.sh <previous prompt>|none
and, in execute, that this attempt has its own prompt (#41); a previous
prompt from this same session passes, as a continuation (rule 7, #188):
  scripts/session-check.sh --attempt <manifest>
factory-new refuses to write a prompt in the session that ran the newest one,
except an execute prompt (#188).
Stage entered: on its own line, so it is never read as the Ran in session id
(#41 review attempt 3 Q1). Filled by factory-new with the `entered` time of the manifest's
current entry when it is this prompt's stage; --attempt refuses a newest prompt
whose value is not the current execute entry's, so each attempt has its own
prompt (#41 review attempt 2 N2).
Continues: on its own line. Left as the placeholder, or none, except in a
factory run continuation, where the coordinator writes the previous prompt's
name (prompt-execute-<n>, no .md): session-check --attempt then passes the
same session only on the coordinator's record (stages/execute.md rules 6 and
7 b, #141 D4). A hand session leaves it as it is.
-->

**Prompt id:** `<prompt-id>` · **Work item:** `docs/work/<id>/manifest.md` · **Stage:** <stage>
**Issued by:** <who>, <YYYY-MM-DD> · **Run report:** `<path where the run report must be written>`
**Previous:** `<previous prompt, or none>` · **Ran in session:** `<session id>`
**Stage entered:** `<stage entered>`
**Continues:** `<continued prompt, or none>`

## Goal

<One paragraph: the outcome, and where the run stops (for example "stop before merge").>

## Inputs

- Ticket: #<id> (spec, decisions, definition of done)
- Context packet: `docs/work/<id>/context.md`
- Contracts: `stages/<stage>.md`, and the next stage's contract if the run crosses into it
- Skills: `skills/<name>/SKILL.md`, one for each name `scripts/repo-standards.sh OWNER/REPO skills` prints; loaded before step 1, the repo's own rules winning where they differ

## Standing rules

- Fresh session (except an execute retry after a failed review, rule 7): `scripts/session-check.sh <previous prompt>` passes before step 1; if it fails, stop and report.
- Execute: once this prompt is written and its Ran in session filled, `scripts/session-check.sh --attempt <manifest>` passes before step 1; if it fails, stop and report. Attempt 2 continues in this session; its review runs in a fresh context (`stages/execute.md` rule 7).
- Before writing code, read the Known failure classes (`standards/hooks-and-checks.md`, K1-K5) and follow each row (`stages/execute.md` limit 8).
- The limits from the stage contract (execute: never weaken a check; stay within the spec; two execute attempts, then merge or park; one recorded re-run for infrastructure failures).
- Where commits go (direct to `main`, or a PR branch from `main`).
- Report format: <status view on screen; full report to the named path>.
- Decisions for Alexis use the table: Question · Options · Evidence for each · Recommendation · What changes if yes.

## Steps

<!-- Numbered. Each step names its output and the manifest log row it closes with. -->

1. 
2. 

## Run report

<!--
The executor writes this at <run report path>, assembled from the manifest log.
Required sections, in order:
-->

1. Table: item · link or path · state
2. Gate evidence per stage closed (manifest timestamps)
3. Checks and red-to-green attempts
4. Findings, if a review ran
5. Decisions for Alexis, in the table format
6. Corrections received: one row per correction this run received (from Alexis, a reviewer, or a check that caught the agent). Columns: correction · what it became (a check, with its failing case; or a review rubric item, with the reason a check is not possible) · link
7. Anything failed or skipped, and why

Short, factual, "unknown" rather than guess.
