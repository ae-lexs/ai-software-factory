---
type: spec
schema_version: 1
work_item: ae-lexs/ai-software-factory#265
created: 2026-12-26
---

# Spec: test the stale-binary refusal (factory#265)

The issue body, as it is.

The one follow-up of #263 (Alexis, 2026-12-26). [Review 1](https://github.com/ae-lexs/ai-software-factory/blob/58244bea2b0630861f3d511f8a18fcb11fa8c073/docs/work/263/review.md) passed it with five nice-to-have findings. This item takes only what can happen in the clones and worktrees the factory makes.

## Problem

#263 refuses a stale `bin/factory`. Seven of the behaviours it added have no test (F2): each can be removed and every suite stays green. Two would fail without a sign, and the guard would be off:

- `factory run` without its fetch compares with an old `origin/main`, so a stale binary starts.
- The push job comparing the wrong commits always says "no Go change", so a pin collision isn't reported.

## Done when

1. A test fails when any one of these is removed:
   1. `factory run`'s fetch;
   2. `preflight` getting the binary's commit;
   3. `cmd`, 4. `go.sum` and 5. the any-case match in `scripts/build-commit.sh`;
   6. the push's old tip (`github.event.before`) as the base in the `pin-bump` job;
   7. `continue-on-error` on that job's install step.
2. A test holds the refusal in a worktree made as `/factory-run` makes one (`git worktree add -b BRANCH DIR origin/main`), as well as in a clone.
3. Red, then green: each test is shown failing with its behaviour removed.

## Decision

| Concern | Decided in | Status |
|---|---|---|
| Cover only the findings that happen in setups we use: clones and worktrees made by the factory. The rest is recorded, not fixed | Alexis, 2026-12-26 (this issue) | decided |
| Add tests for the new behaviour that has none | Alexis, 2026-12-26 (this issue) | decided |
| Threat class: guard bypass | Alexis, 2026-12-26 (this issue) | decided |

## Scope and class

Not covered, because the factory's clones and worktrees don't produce the state, or because the guard isn't bypassed:

- **F1:** git's pathspec variables in the caller's environment; a tag named `main` on origin; a clone whose fetch leaves `main` out. Nothing in the factory sets or makes any of them.
- **F3:** an untracked `go.work` or `vendor/`. The repo has neither.
- **F4:** parallel starts right after `main` moved. It refuses a good binary, never accepts a stale one, and clears by itself.
- **F5:** a file name that holds a newline.

`threat_class`: `mistakes` (a guard bypassed by an honest mistake). Appetite: half a day.

## Changelog

| Date | Change |
|---|---|
| 2026-12-26 | Created from the issue. |
