# Stage: review

**Purpose.** Check the pull request against its ticket before it merges. Source: [DESIGN.md](../docs/design/DESIGN.md) §5.5.

**Order rule.** Review completes, with `docs/work/<id>/review.md` committed to the PR branch, **before the merge**. A merge without a committed review artifact is a process failure; it happened once, in RMP #34.

## Inputs
- The pull request, **on a head green except the late checks**: review starts only after execute's gate (Alexis, 2026-11-29), whose wait lets the late checks (`test-macos`) finish later; the merge waits for the checks `main` requires (#207, #289). The diff, the ticket and the manifest.
- **A PR body that passes `scripts/pr-body-check.sh`** (orchestrator, 2026-12-27, #294): each list item, table row and paragraph has an evidence link or `(no link: the reason)`. Review 1 doesn't start on one that fails. `factory review-folder` refuses it, so `factory run` parks the item with the lines named; a session by hand runs the script before it starts the reviewer. Fixing the body needs no commit and uses no attempt.

## Outputs
- **`docs/work/<id>/review.md`**, committed to the PR branch:
  - step zero: grade the spec source; a missing definition of done is a finding;
  - each ticket claim checked against the diff;
  - **documents:** every document named in the definition of done (row D) is updated in the diff and matches the code; a named document missing from the diff, or one that contradicts the code, is an important finding;
  - **public artifacts:** the PR body and every tracker comment written for the work item pass `scripts/public-artifact-check.sh` ([standard](../standards/public-artifacts.md)); a vault path, `[[` wiki-link, local file path or vault note name in any of them is an important finding;
  - **ADR amendments:** `scripts/adr-amendment-check.sh <base> <head>` passes on the diff ([standard](../standards/adr-amendments.md)); an ADR decision change without a dated, versioned amendment (reason, evidence, security flag, original text kept visible) is an important finding;
  - findings ranked critical, important or nice-to-have; **every instance of each kind of finding is reported in one pass**: when a kind of defect appears in several places, each place is listed, not one example (Alexis, 2026-12-05, #125);
  - "raise the bar" as a separate list;
  - **attempt, verdict and safety** in the frontmatter (template v0.6, #231): the attempt's number; `pass` when no critical or important finding is open, else `fail`; and the ids of the findings that are safety findings in the item's threat class (Standing rules), fixed ones too, `[]` for none. `scripts/merge-eligible.sh` reads them;
  - **the findings list** in the frontmatter (template v0.4; Alexis, 2026-12-10, factory#139 D1): one entry `{id, severity, kind, status}` per finding in the table, `findings: []` when there are none. It is the record a program reads; the Markdown table stays for people. `status` is `open`, `fixed` (on this head) or `deferred` (under a written rule: a follow-up, the landing condition); a critical finding is never `deferred`, because it stops the item for Alexis (the schema and `factory iteration` refuse it). `kind` is one value from the list below.
- **Finding kinds** (Alexis, 2026-12-10, factory#139 D8; extended only by a PR): `fail-open`, `injection`, `claim-without-proof`, `docs-code-mismatch`, `test-gap`, `scope-drift`, `other`. `schemas/review.schema.yaml` holds the same values as an enum, so `artifact-check` refuses any other, and a test keeps this line, the enum and `internal/iteration` equal. Two reviews of one item compare kinds by value: an open critical or important finding of a kind an earlier review reported means the attempt did not move.
- Template: [`templates/review.md`](../templates/review.md). First instance: RMP `docs/work/34/review.md`, which ran after the merge; RMP #40's is the first before a merge.

## Context loaded
- The spec and the diff.
- A reviewer child gets only the **handed set** (factory#140, #82 D7): `factory review-folder` builds `<root>/review-<id>-<attempt>/` with the parts `stages.review.scope` names: `spec.md`, `pr-body.md`, `diff.patch`, `head/` (the head's tree, no `.git`), `earlier/` (this item's earlier reviews), `checks/` (the gate log and the check results the coordinator ran before launch: the reviewer runs neither Docker nor `gh`), plus `deny.txt` and an empty `out/`. A source read outside it goes in `review.md`'s **Read scope** (lens L3).
- For your own PRs, also a short fresh-session check with the spec, the diff and the PR body (the PR body so the check can test its claims and links, lens L2; #125).
- Review lenses: [`standards/review-lenses.md`](../standards/review-lenses.md). Every lens is applied to the diff; a hit is a finding at the lens's severity.

## Skills
- **The repo's skills** (#149): each name `scripts/repo-standards.sh OWNER/REPO skills` prints; load `skills/<name>/SKILL.md` and follow its review process. For [`go`](../skills/go/SKILL.md) that is lens L4 ([`standards/review-lenses.md`](../standards/review-lenses.md)): a broken invariant is an important finding, a departure from guidance nice-to-have. For [`terraform`](../skills/terraform/SKILL.md) it is lens L5: a broken *must* rule is important, a departure from a *recommended* one nice-to-have. A reviewer child reads them in its handed set, under `head/`, so only when the repo under review holds them; the factory's own does. `factory run` puts them in the reviewer's prompt (#222): by path when the head's copy is the factory's own, else the factory's text; a skill the factory doesn't have is the repo's own, as its `main` has it. So a change to a skill isn't judged by its own new text. A skill the spec names that neither has stops the render.

## Permissions
- **Read-only** toward code.
- A reviewer child runs with the folder's `overlay.json`: Read and Edit denied on the notes repo, the coordinator scratch and the factory clone, Edit and Write allowed only in `out/`; launched with `run-attempt --overlay <folder>/overlay.json --workdir <folder>/out --sandbox reviewer --deny-file <folder>/deny.txt`, so its Bash is held to the same roots by the OS sandbox (#51) and its public check reads `deny.txt`. User settings are never written.
- Writes only `review.md` on the PR branch, in a commit that holds nothing but the item's review files (`scripts/merge-eligible.sh` refuses any other head, #104), and the manifest where the item keeps it, plus tracker comments.
- **Inside `factory run`** (factory#141 D13) the reviewer is always a new child, launched with `--no-session-persistence`; it writes only `out/review.md`, and the coordinator commits it to the PR branch as `docs/work/<id>/review.md` (an earlier one kept as `review-<k>.md`, in the same content commit) before it runs `factory iteration`. The commit sits **on the reviewed head** and is pushed without force: a branch that moved while the reviewer ran is refused, nothing committed, and the item parks. An agent merge in a run refuses unless origin's branch is that review commit, its one parent is the reviewed head, and it changes only the item's review files (factory#201).

## Gate
- `review.md` is committed on the PR head.
- Every document in the definition of done is updated and matches the code.
- The public-artifact check passes on the PR body and the work item's tracker comments.
- The ADR amendment check passes on the PR's diff.
- No open critical or important findings.
- **The exit predicate** is `stages.review.exit` in `factory.yaml` (`review-on-head`, `no-open-blocking`), evaluated by `factory iteration` from the review's findings list on the head, never from the reviewer's or executor's report (factory#139 D2). After each failed iteration it records whether the attempt moved, and stops the item after two in a row that did not (N = 2), inside the attempt cap (`--help` gives the rule).
- The head is still green after `review.md` is committed.
- **Approver: Alexis, who merges**, except under the agent-merge policy below.

**Agent merge** (Alexis, 2026-12-05, #125; replaces the 2026-11-29 "planned change, not active"). Only in a run whose prompt from Alexis allows it, as the agent identity (write access, no admin, no bypass; #105). Otherwise Alexis merges.
- **Every change goes through a PR.** The agent merges its own PR as a **squash merge** (Alexis, 2026-12-06; the repo allows squash merges only), and only when all of these hold. **`scripts/merge-eligible.sh --manifest <manifest> OWNER/REPO#<id> <pr> <head>` exits 0** right before the merge (#104): the one required check for the parts a program can read, which are the pull request itself, the required checks, the branch current with `main`, `review.md` written by the head commit, what that review found, by the landing condition below (#231), and the review rounds within the attempt cap or each round past it under Alexis's override line in the manifest (#253). The rounds are the higher of two independent records: the manifest's execute entries, and the rounds on every pull request linked to the item on GitHub, open, closed, merged or reverted, added up from each one's commits and the attempt its review states (#256). For an item that isn't split, the review files in the head's tree and the review's attempt count too, when higher. So the cap holds when a session working by hand never reopened execute, and after a revert or an overwrite of `review.md`. The pull request has to be linked to its item (its description, or a comment on it, names the issue), or it refuses. A hand session numbers its review by the attempt on its own pull request, 1 for the first. A split item counts its current planned PR's rounds only. A missing or unreadable input refuses. `factory run --agent-merge` runs it and can't merge without it; a session that merges by hand runs it too. The conditions:
  - every check `main` requires is green on the head, and no other check there has failed. **The merge waits for the required checks only** (orchestrator, 2026-12-28, #289): a check `main` doesn't require may still be pending, unless an earlier attempt of it failed, a late one (`stages.execute.late_checks`, `test-macos`) included once it isn't required. `merge-eligible.sh` reads them (`merge-checks.sh --required-only`), and with `--wait` polls for the required ones for at most 10 minutes; branch protection holds them on GitHub's side too. In the factory's own repo, `macos-native` is a status the agent account posts from the gate's log (`stages/execute.md`, Gate);
  - every commit of the branch is the agent account's, author and committer (`merge-checks.sh`, #222);
  - the branch is up to date with `main`;
  - a fresh-context review is committed as `review.md`, and its findings meet the landing condition below (Standing rules): it passes at attempt 1; from review attempt 2 on, nothing critical and no in-class safety finding; at any attempt, the pull request doesn't make `main` worse (Standing rules, **Never worse than `main`**; no program checks this one);
  - the PR description passes the link check: the public-artifact check, and every claim links its source or says why not (lens L2; `scripts/pr-body-check.sh` checked the body before review 1, and `factory run` doesn't repeat it at the merge);
  - **the red-commit proof lives on the PR**: the squash leaves only the green result on `main`, so the PR body links the red commit and its failing output; the red commit stays reachable through the PR, so the link keeps resolving after the merge deletes the branch.
- **After every merge, verify on the merge commit** (`stages/verify.md`). If `main`'s CI goes red or verify fails, open a revert PR at once, merge it when its checks are green, then stop that run's lane and report.
- **Never** weaken or remove a check, test, guard or protection, and never change repo settings or branch protection. If a fix seems to need that, park the item.

## Standing rules

Set by Alexis in run prompts and recorded here so a fresh session finds them (#176, #177). Each names its date and source.

**Threat model** (Alexis, 2026-12-11). Safety is judged against honest-but-mistaken agents, inputs the factory itself produces, and untrusted content agents read. States that need deliberate local write access to craft (symlinks into unreadable folders, crafted submodules, crafted config paths) are out of scope; those findings go to the follow-up. Each item records its threat class as `threat_class` in its manifest (`mistakes` or `adversarial`); a safety finding counts only if it is in the item's class. `scripts/manifest.sh advance` refuses to close spec, and `advance` and `reopen` refuse to enter execute, without it (#177).

**What a safety finding is** (Alexis, 2026-12-12, #188; the 2026-12-10 wording below is read within it). A finding is safety only if it can lose data, leak a secret or credential, change repos or infrastructure destructively, or get around a protective guard (the deletion guard, branch protection, the sandbox, the attempt cap). Cost and quality gaps are important or critical, never safety. A safety finding blocks a merge only if it is also in the item's threat class. First applied: #51 review 2, F1 ([decision](https://github.com/ae-lexs/ai-software-factory/issues/51#issuecomment-7656476149)).

Within that definition (Alexis, 2026-12-10, #166): a safety finding means the item's own guarantee can be bypassed, input is read wrongly, or input that should be refused for a stated reason is accepted. Input that `main` refused only because of shell argument parsing, and that the Go code provably reads correctly, is a contract difference to list, not a safety finding. First applied: #102 review attempt 4, F1.

**Landing condition** (Alexis, 2026-12-10, #166; standard from review attempt 2 on). An item merges if its fresh review finds nothing critical and no safety finding in the item's threat class (safety as defined above: a refusal or fail-open counts only when it can lose data, leak a secret, change repos or infrastructure destructively, or get around a guard). A critical or safety finding stops the item for Alexis. The rule below comes first.

**Never worse than `main`** (Alexis, 2026-12-22, [#228](https://github.com/ae-lexs/ai-software-factory/issues/228#issuecomment-7975974820)). A pull request never lands if it makes `main` worse on what it touches: a case `main` refuses that it lets through, or a weakened check. This holds even when the landing condition allows the merge. A gap already on `main` goes to the item's one follow-up and doesn't block. Case: #229 review 2 N1, a source that `main` refuses and the pull request let through, important but not a safety finding.

**Two execute attempts per item** (Alexis, 2026-12-11). After attempt 2's review: no in-class safety finding, and nothing worse than `main`, means merge under the landing condition; otherwise park the item and move on (Alexis reviews parked items in a batch). The budget is `retry_budget: 2` under `stages.execute` in `factory.yaml`; a later attempt opens only with Alexis's override line in the manifest body, which `manifest.sh advance` and `reopen` check (`stages/execute.md` limit 3, #177).

**Follow-ups** (Alexis, 2026-12-11). Nice-to-haves never become issues. An important or critical finding becomes an issue only with a reproduction on real factory-produced input inside the item's threat class. At most one follow-up issue per item.

**ADR versions are taken at merge** (Alexis, 2026-12-11). The merge rules decide what an agent may merge.

**Security bumps** (Alexis, 2026-12-10, recorded on RMP#136 at https://github.com/ae-lexs/realtime-messaging-platform/issues/136#issuecomment-7608095324, #161; extended 2026-12-11). When govulncheck flags an existing dependency with a published fixed version, an agent may bump it to that version and merge under the merge rules. Existing dependencies, and patch-level Go toolchain bumps, that fix a published advisory may be merged by agents. **Stop, these go to Alexis:** new dependencies, major versions, and minor or major toolchain upgrades.

**Stored prompts and reports are never edited** (Alexis, 2026-12-11). One exception, for a prompt no child has run (#215 PR 2, review 1 F9): inside `factory run`, a stored prompt whose `Ran in session` is still the placeholder is not yet a record. `run-attempt` puts it back as it was when a check refuses its launch after the fill, and the run removes the newest such prompt it issued and writes the attempt's prompt under the same number, so the prompt numbers count launches.

**Finish line** (Alexis, 2026-12-10, #166). Supervised coordinator runs start once S1-S5 (#137, #138, #139, #140, #141) land. Unattended runs need only H-1 (#163, split from #158). The coordinator's first supervised job is #149 (updated on #166, 2026-12-11, Q2: #164 and #156 are closed).

## On fail
- Critical or important findings go back to execute: `scripts/manifest.sh reopen MANIFEST <stage> "<reason>"`. No label.
- **A finding fixable with no new commit** (the PR description only) is fixed in the same session instead (`stages/execute.md` rule 7, exception; Alexis, 2026-12-05, #125). The re-check is a fresh context given the spec, the diff and the PR body, and it checks the PR body against the code.
- Spec gaps go back to spec: `scripts/manifest.sh reopen MANIFEST <stage> "<reason>"`. Add `needs-human-approval` only when the gap raises a decision nobody has made.
- **The stop rule in a coordinator run** is `factory iteration`'s `next=stop` (N = 2, or the attempt cap; factory#139); the rules below apply after it.
- **A limited verification** (a narrow re-check after a stop rule ended the review loop, not a new review attempt) **reverts its commits only on a critical or important finding.** Nice-to-haves go to the work item's list (Alexis, 2026-12-05, #71; as clarified on #68). "If it finds anything" in a stop rule means a critical or important finding.
- **A fallback landing of the fixed parts** (the retry budget is spent and Alexis allows the fixed parts to land, the rest going to a follow-up issue) **is allowed only when the result is no worse than `main`** (Alexis, 2026-12-05). A finding the attempt itself introduced, a way to fail that `main` doesn't have, is fixed before landing, never moved to the follow-up. Case: #41 review attempt 3 Q1, where the attempt's template line opened a way past the same-session check, which `main` did not have.

## Next stage
Merge (by Alexis, or by the agent under the agent-merge policy above), then verify.

## Open questions
- The written PR review standard (DESIGN.md §11).

## Changelog

| Date | Change |
|---|---|
| 2026-12-29 | Inputs, Agent merge: the PR body passes `scripts/pr-body-check.sh` before review 1 (orchestrator, 2026-12-27, #294). |
| 2026-12-28 | Agent merge: the merge waits for the checks `main` requires, not for every check; a failed one still refuses (orchestrator, 2026-12-28, #289; replaces the 2026-12-14 row). |
| 2026-12-26 | Agent merge: the rounds count across every pull request linked to the item (#256). |
| 2026-12-26 | Agent merge: `merge-eligible.sh` takes the manifest and refuses a review round past the attempt cap without Alexis's override line (#253). |
| 2026-12-26 | The repo's skills: lens L5 for the `terraform` skill (#80). |
| 2026-12-22 | Standing rules: a pull request never lands if it makes `main` worse on what it touches, even when the landing condition allows it (Alexis, #228; #233). |
| 2026-12-22 | Outputs: attempt, verdict and safety in the review's frontmatter; Agent merge: `merge-eligible.sh` refuses when the review on the head doesn't pass (#231). |
| 2026-12-22 | Agent merge: `scripts/merge-eligible.sh` is the one required check before the merge (#104). |
| 2026-12-22 | Skills: `factory run`'s reviewer prompt carries them (#222). |
| 2026-12-22 | Agent merge: every commit of the branch is the agent account's (#222). |
| 2026-12-22 | Skills: load each skill the repo's `standards:` block lists; the Go skill is lens L4 (#149). |
| 2026-12-19 | Inputs: the pull request on a head green except the late checks (#207 review 1 F2). |
| 2026-12-14 | Agent merge: every check green, the late checks included; execute's wait may pass with `test-macos` still pending, the merge waits for it (orchestrator, 2026-12-14, #207). |
| 2026-12-14 | Permissions: inside `factory run` the review commit sits on the reviewed head, and the agent merge refuses a head that moved after the review (factory#201, #141 review 2 N1). |
| 2026-12-13 | Permissions: inside `factory run` the reviewer is a new child with no session persistence, and the coordinator commits its review.md (factory#141 D13). |
| 2026-12-12 | Context loaded: the handed set (`factory review-folder`, `stages.review.scope`); Permissions: the review overlay and the sandboxed launch (factory#140, #82 D7). |
| 2026-12-21 | Standing rules: a stored prompt no child has run may be put back or replaced (#215 PR 2, review 1 F9). |
| 2026-12-12 | Outputs: the findings list in the review frontmatter and the fixed **Finding kinds** list (Alexis, 2026-12-10, factory#139 D1, D8); Gate: the exit predicate in `factory.yaml`, evaluated by `factory iteration`, with N = 2 (factory#139). |
| 2026-12-12 | What a safety finding is: lose data, leak a secret, destructive change, or a guard got around; cost and quality gaps never safety (Alexis, 2026-12-12). Agent merge: the review condition points to the landing condition (#188). |
| 2026-12-11 | Standing rules: threat model and `threat_class`, what a safety finding is, landing condition, two execute attempts then merge or park, follow-ups, ADR versions at merge, security bumps, stored prompts and reports never edited, finish line with #149 as the first supervised job (Alexis, 2026-12-10 and 2026-12-11; #161, #166, #177). |
