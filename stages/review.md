# Stage: review

**Purpose.** Check the pull request against its ticket before it merges. Source: [DESIGN.md](../docs/design/DESIGN.md) §5.5.

**Order rule.** Review completes, with `docs/work/<id>/review.md` committed to the PR branch, **before the merge**. A merge without a committed review artifact is a process failure; it happened once, in RMP #34.

## Inputs
- The pull request, **on a green head**: review starts only after execute's gate (Alexis, 2026-11-29). The diff, the ticket and the manifest.

## Outputs
- **`docs/work/<id>/review.md`**, committed to the PR branch:
  - step zero: grade the spec source; a missing definition of done is a finding;
  - each ticket claim checked against the diff;
  - **documents:** every document named in the definition of done (row D) is updated in the diff and matches the code; a named document missing from the diff, or one that contradicts the code, is an important finding;
  - **public artifacts:** the PR body and every tracker comment written for the work item pass `scripts/public-artifact-check.sh` ([standard](../standards/public-artifacts.md)); a vault path, `[[` wiki-link, local file path or vault note name in any of them is an important finding;
  - **ADR amendments:** `scripts/adr-amendment-check.sh <base> <head>` passes on the diff ([standard](../standards/adr-amendments.md)); an ADR decision change without a dated, versioned amendment (reason, evidence, security flag, original text kept visible) is an important finding;
  - findings ranked critical, important or nice-to-have; **every instance of each kind of finding is reported in one pass**: when a kind of defect appears in several places, each place is listed, not one example (Alexis, 2026-12-05, #125);
  - "raise the bar" as a separate list.
- Template: [`templates/review.md`](../templates/review.md). First instance: RMP `docs/work/34/review.md`, which ran after the merge; RMP #40's is the first before a merge.

## Context loaded
- The spec and the diff.
- For your own PRs, also a short fresh-session check with the spec, the diff and the PR body (the PR body so the check can test its claims and links, lens L2; #125).
- Review lenses: [`standards/review-lenses.md`](../standards/review-lenses.md). Every lens is applied to the diff; a hit is a finding at the lens's severity.

## Skills
- None yet.

## Permissions
- **Read-only** toward code.
- Writes only `review.md` and the manifest on the PR branch, plus tracker comments.

## Gate
- `review.md` is committed on the PR head.
- Every document in the definition of done is updated and matches the code.
- The public-artifact check passes on the PR body and the work item's tracker comments.
- The ADR amendment check passes on the PR's diff.
- No open critical or important findings.
- The head is still green after `review.md` is committed.
- **Approver: Alexis, who merges**, except under the agent-merge policy below.

**Agent merge** (Alexis, 2026-12-05, #125; replaces the 2026-11-29 "planned change, not active"). Only in a run whose prompt from Alexis allows it, as the agent identity (write access, no admin, no bypass; #105). Otherwise Alexis merges.
- **Every change goes through a PR.** The agent merges its own PR as a **squash merge** (Alexis, 2026-12-06; the repo allows squash merges only), and only when all of these hold:
  - all required checks are green on the head;
  - the branch is up to date with `main`;
  - a fresh-context review passes, with `review.md` committed;
  - the PR description passes the link check: the public-artifact check, and every claim links its source (lens L2);
  - **the red-commit proof lives on the PR**: the squash leaves only the green result on `main`, so the PR body links the red commit and its failing output; the red commit stays reachable through the PR, so the link keeps resolving after the merge deletes the branch.
- **After every merge, verify on the merge commit** (`stages/verify.md`). If `main`'s CI goes red or verify fails, open a revert PR at once, merge it when its checks are green, then stop that run's lane and report.
- **Never** weaken or remove a check, test, guard or protection, and never change repo settings or branch protection. If a fix seems to need that, park the item.

## Standing rules

Set by Alexis in run prompts and recorded here so a fresh session finds them (#176, #177). Each names its date and source.

**Threat model** (Alexis, 2026-12-11). A safety finding is judged against the item's threat class, recorded as `threat_class` in its manifest when spec closes (`mistakes` or `adversarial`; `manifest.sh advance` refuses to close spec without it). For `mistakes`, the factory's default:
- **In scope:** honest-but-mistaken agents, inputs the factory itself produces, and untrusted content that agents read.
- **Out of scope:** states that need deliberate local write access to craft: a symlink into an unreadable folder, a crafted submodule, a crafted config path, a value in the operator's own local config. Such a finding is never sent to an execute attempt. It is listed on the item, and in the PR body as a contract difference or a known limit.

**What a safety finding is** (Alexis, 2026-12-10, #166). The item's own guarantee can be bypassed, input is read wrongly, or input that should be refused for a stated reason is accepted. Input that `main` refused only because of shell argument parsing, and that the Go code provably reads correctly, is a contract difference to list, not a safety finding. First applied: #102 review attempt 4, F1.

**Landing condition** (Alexis, 2026-12-10, #166; standard from review attempt 2 on). An item merges when its fresh review finds nothing critical and no in-class safety finding (nothing accepted that should be refused, no fail-open). Every other finding is listed on the item. A critical or in-class safety finding stops the item.

**Two execute attempts per item** (Alexis, 2026-12-11). After attempt 2's review: no in-class safety finding, merge under the landing condition; otherwise **park** the item (stop it, record why on the issue, release the claim) and move to the next one. Alexis reviews parked items in a batch. Attempt 3 or later opens only with Alexis's override line in the manifest body, which `manifest.sh advance` and `reopen` check (`stages/execute.md` limit 3).

**Follow-ups** (Alexis, 2026-12-11; replaces "every other finding goes into one follow-up issue", 2026-12-10). Nice-to-haves never become issues: they stay listed on the item. An important or critical finding becomes an issue only with a reproduction on real factory-produced input inside the item's threat class. At most one follow-up issue per item.

**ADR versions are taken at merge** (Alexis, 2026-12-11). A PR that amends an ADR drafts the amendment unnumbered or with the next free version, and takes the next free version when it merges; two PRs never hold the same number. The same holds for a document's changelog version. The merge rules above decide what an agent may merge.

**Security bumps** (Alexis, 2026-12-10, recorded on RMP#136 at https://github.com/ae-lexs/realtime-messaging-platform/issues/136#issuecomment-7608095324, #161; extended 2026-12-11). An agent may bump an existing dependency to the published fixed version of an advisory (govulncheck, Dependabot) and merge it under the merge rules; so too a patch-level Go toolchain bump that fixes a published advisory. **Stop and go to Alexis** when the bump pulls in a new dependency, crosses a major version, or needs a minor or major Go toolchain upgrade.

**Stored prompts and reports are never edited** (Alexis, 2026-12-11). A compiled prompt or a run report, once stored, stays as written. A correction is a new prompt (a new `n`) or a new report, or a note that links the old one.

**Finish line** (Alexis, 2026-12-10, #166). Supervised coordinator runs start once S1-S5 land (#137, #138, #139, #140, #141). Unattended runs need only H-1 (#163, split from #158). H-2 (#164) and #156 are the coordinator's first supervised jobs.

## On fail
- Critical or important findings go back to execute: `scripts/manifest.sh reopen MANIFEST <stage> "<reason>"`. No label.
- **A finding fixable with no new commit** (the PR description only) is fixed in the same session instead (`stages/execute.md` rule 7, exception; Alexis, 2026-12-05, #125). The re-check is a fresh context given the spec, the diff and the PR body, and it checks the PR body against the code.
- Spec gaps go back to spec: `scripts/manifest.sh reopen MANIFEST <stage> "<reason>"`. Add `needs-human-approval` only when the gap raises a decision nobody has made.
- **A limited verification** (a narrow re-check after a stop rule ended the review loop, not a new review attempt) **reverts its commits only on a critical or important finding.** Nice-to-haves go to the work item's list (Alexis, 2026-12-05, #71; as clarified on #68). "If it finds anything" in a stop rule means a critical or important finding.
- **A fallback landing of the fixed parts** (the attempts are spent and Alexis allows the fixed parts to land, the rest listed on the item under the follow-up rule above) **is allowed only when the result is no worse than `main`** (Alexis, 2026-12-05). A finding the attempt itself introduced, a way to fail that `main` doesn't have, is fixed before landing, never moved to the follow-up. Case: #41 review attempt 3 Q1, where the attempt's template line opened a way past the same-session check, which `main` did not have.

## Next stage
Merge (by Alexis, or by the agent under the agent-merge policy above), then verify.

## Open questions
- The written PR review standard (DESIGN.md §11).

## Changelog

| Date | Change |
|---|---|
| 2026-12-11 | Standing rules: threat model and `threat_class`, what a safety finding is, landing condition, two execute attempts then merge or park, follow-ups, ADR versions at merge, security bumps, stored prompts and reports never edited, finish line (Alexis, 2026-12-10 and 2026-12-11; #161, #166, #177). Fallback landing: the rest is listed on the item. |
