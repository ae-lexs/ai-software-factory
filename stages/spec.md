# Stage: spec

**Purpose.** Describe the world as it should be: what changes, how we test it, how we measure it, and what "done" means. Source: [DESIGN.md](../docs/design/DESIGN.md) §5.2.

## Inputs
- The context packet and its evidence records.

## Outputs
- The **ticket**, from [`templates/ticket.md`](../templates/ticket.md), in two parts:
  - the **issue body**, in the short public shape (problem, decision, status, links), written through the tracker adapter and checked with `scripts/public-artifact-check.sh`;
  - the **spec**, from [`templates/spec.md`](../templates/spec.md), with every section (problem, context, proposed solution, decision, test plan, measurement plan, definition of done), kept with the work item (today `docs/work/<id>/spec.md`) and created with `/factory-new spec` ([standards/artifacts.md](../standards/artifacts.md)).
- An **ADR** (MADR format) when the change crosses the threshold: new components, schema changes, cross-team contracts.

## Context loaded
- The context packet, the governing ADRs and execution-plan items, and the standards in `standards/`.

## Skills
- None yet. The goldfish reviewer is planned here.

## Permissions
- **Read-only** toward code and infrastructure.
- Writes the tracker issue, the manifest and the ADR draft.

## Gate
- Every section is present, or says "none" with a reason.
- Every measurement item has a query, baseline, expected value, observation window and environment.
- An item with a check on a deployed environment has `live_check: owed` in its manifest (`scripts/manifest.sh set <manifest> live_check owed`), so `factory train pending` lists it until it is done (#24 D4).
- An item that puts right a merged pull request, one that didn't work or broke something once on `main`, names it: `scripts/manifest.sh set <manifest> repairs OWNER/REPO#PR`. `factory metrics dora` counts change failures from it, and only from it (#12).
- Every definition-of-done item is tagged (pre-merge, test env or production) and names an artifact.
- **The threat class is recorded** in the manifest: `threat_class: mistakes` or `adversarial` (Alexis, 2026-12-11, #177). It decides which safety findings stop the item (`stages/review.md`, Standing rules). `scripts/manifest.sh advance` refuses to close spec without it, and `advance` and `reopen` refuse to enter execute from any stage without it.
- **Decision rule:** a decision already in an ADR or the plan is cited. A new design concern is marked `needs-human-approval` and **blocks the gate until Alexis answers**. An agent never chooses.
- **Pass without stopping:** the spec gate passes without stopping when every decision is cited to an ADR, the plan or Alexis's recorded answer (Alexis, 2026-11-29).
- Approver: Alexis.

## On fail
- Back to context when evidence is missing: `scripts/manifest.sh reopen MANIFEST <stage> "<reason>"` (the reason is recorded, never gate evidence). No `needs-human-approval` label.
- Stay in spec when sections are incomplete.

## Next stage
split, or execute when the ticket is already one to two days of work. The size check is the item's `appetite` (`half day`, `1 day` or `2 days`): a budget, not an estimate (Alexis, 2026-11-29, #64 D3). **An appetite of up to 2 days needs no approval:** the agent records it; anything bigger is split (Alexis, 2026-12-05, #125). `scripts/manifest.sh advance` refuses spec → execute without one: record the appetite, or go to split.

## Open questions
- The ADR threshold, written precisely (DESIGN.md §11).
- Goldfish triage severities.

## Changelog

| Date | Change |
|---|---|
| 2026-12-27 | `repairs`: the merged pull request an item puts right (#12). |
| 2026-12-26 | `live_check: owed` for a change that needs a check in a paid environment (#266). |
| 2026-12-11 | Gate: the threat class is recorded in the manifest; `advance` refuses to close spec without it (Alexis, 2026-12-11, #177). |
