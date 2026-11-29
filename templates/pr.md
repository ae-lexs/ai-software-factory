<!--
PR template v0.1 (stages/execute.md). Shape taken from RMP PRs #32 and #41.

Title: Conventional Commits, the outcome in one line, with the governing
document in parentheses when there is one.
  e.g.  feat(chatmgmt): M1.4 Idempotency-Key for CreateChat and AddMember (ADR-006 §10)

The PR description must match the ticket (execute gate). Claims link to the
ticket's decisions by number rather than restating them.
-->

> **Tracked in #<id>** (AI Software Factory work item; manifest `docs/work/<id>/manifest.md`). The spec, decisions and the definition of done are in the issue.

## Summary

<!-- What changed, at the level a reviewer can check against the diff. Cite decisions as (#<id>, D<n>). -->

- 

**Recorded exceptions:** <none / e.g. more than one concern, with Alexis's decision>

## Red first

<!-- The failing-test commits and their logs, recorded in the manifest before the first implementation commit. -->

- `<sha>`, `docs/work/<id>/red-1.log`: <what failed, and why that proves the prediction>

## Documents

<!-- The ticket's Documents row, item by item. "None" needs the ticket's reason. -->

| Document | Change |
|---|---|
| `docs/...` | <created / updated: what> |

## Verification

- **CI:** <n>/<n> required checks green on `<sha>`.
- **Tests:** <the named tests from the ticket's test plan>
- **Live gate:** <met, with evidence / not run here, runs <when> (#<id>, D<n>)>. <state whether the work item stays not Done until then>
