<!--
PR template v0.4 (stages/execute.md). Shape taken from RMP PRs #32 and #41.

The factory's own repo's template, and the default only for a repo whose
`standards:` block names it (`pr_template: templates/pr.md`). A target repo's
own template wins (#76): read it with scripts/repo-standards.sh OWNER/REPO
pr_template and follow skills/repo-standards/SKILL.md.

The PR body is a public artifact (standards/public-artifacts.md): it cites only
resources its readers can open (issues, commits, repo files, published ADRs,
dashboards), never vault paths, [[wiki-links]], local paths or internal notes.
Run scripts/public-artifact-check.sh on it before posting; review runs it too.
Keep it short. Detail lives in the issue and the work-item files.

Title: Conventional Commits, the outcome in one line, with the governing
document in parentheses when there is one.
  e.g.  feat(chatmgmt): M1.4 Idempotency-Key for CreateChat and AddMember (ADR-006 §10)

The PR description must match the ticket (execute gate). Claims link to the
ticket's decisions by number rather than restating them.

Each list item, table row and paragraph needs an evidence link outside
backticks (a full URL, #N or a commit SHA) or, in its place, a reason, as in
"revert, then make install (no link: an instruction)". Run
scripts/pr-body-check.sh on the body: no review starts until it passes (#294).
-->

> **Tracked in #<id>.** Problem, decisions and status are in the issue; the spec is `docs/work/<id>/spec.md`.

## Summary

<!-- What changed, at the level a reviewer can check against the diff. Cite decisions as (#<id>, D<n>). -->

- 

<!-- Or the exception, e.g. more than one concern, with Alexis's decision and its link. -->

**Recorded exceptions:** none (no link: nothing departs from the spec)

## Red first

<!-- The failing-test commits and their logs, recorded in the manifest before the first implementation commit. -->

- <sha>, [`red-1.log`](<link to it at the head>): <what failed, and why that proves the prediction>

## Documents

<!-- The ticket's Documents row, item by item. "None" needs the ticket's reason. -->

| Document | Change |
|---|---|
| [`docs/...`](<link to the file at the head>) | <created / updated: what> |

## Verification

- **CI:** <n>/<n> required checks green on <sha, outside backticks>.
- **Tests:** <the named tests from the ticket's test plan>, in [<the file>](<link to it at the head>)
- **Live gate:** <met, with evidence / not run here, runs <when>> (#<id>, D<n>). <state whether the work item stays not Done until then>
