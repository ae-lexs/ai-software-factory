# Stage: execute

**Purpose.** Implement one ticket, test-first, and open a pull request. Source: [DESIGN.md](../docs/design/DESIGN.md) §5.4.

## Inputs
- One ticket at the execute stage, plus its spec.

## Outputs
- A **compiled execution prompt**: an artifact with its own id, built from a template plus the ticket and spec. Template: to be written.
- **TDD proof:** the failing test output and its commit, recorded before the green commit.
- A **pull request**, from a template (to be written), linking the ticket.
- A **run report** linked to the prompt.

## Context loaded
- The compiled prompt only. The handoff is the artifact, never a conversation.

## Skills
- Smell review (Refactoring Guru). Skill: to be written.

## Permissions
- **Write**, and only on the execution runner: a branch from up-to-date `main` in the target repo.
- No direct pushes to a protected `main`.

## Gate
- The pre-merge items of the definition of done are met.
- The red-then-green commits exist.
- Required checks are green.
- The PR description matches the ticket.
- Approver: the checks.

## On fail
- Back to spec when the ticket turns out to be wrong.
- Stay in execute for test or check failures.

## Next stage
review. **Never merge from execute.**

## Open questions
- Whether "required checks green" belongs to this gate or to review's.
