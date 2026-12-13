---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#141
created: 2026-12-12
findings:
  - {id: F1, severity: important, kind: test-gap, status: open}
  - {id: F2, severity: important, kind: claim-without-proof, status: open}
  - {id: F3, severity: nice-to-have, kind: test-gap, status: open}
  - {id: F4, severity: nice-to-have, kind: other, status: open}
---

# Work item 141: review against the ticket

**Spec source:** issue #141 and its approved spec (gate comment https://github.com/ae-lexs/ai-software-factory/issues/141#issuecomment-7607309394). **Diff:** PR #194, `main...4d999f823d5a793c49a9aaebccdbd16bfdc52f6d`.
**Reviewer:** fresh-context Claude reviewer, 2026-12-12, given the spec, the issue, the PR body, the diff and review 1 (`docs/work/141/review.md` on the branch), with a full clone at the head. **Attempt:** 2

**Scope.** PR 1 of #141's split: the two tracker reads (`tracker-gh.sh queue-fields` and `sub-issues`), their adapter contract rows and their tests. That is spec DoD row 3 and the test-plan row for `queue-fields` (A2 (a) with Alexis's condition). The Go queue, the continuation check, the run loop and the other documents land in later PRs and are not judged here.

**Threat class:** `mistakes` (an honest but mistaken agent; input the factory itself produces).

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | Present |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | A1 and A2 answered by Alexis (gate comment above); D1-D15 decided with evidence |
| Definition of done: each item tagged and naming an artifact; Documents row present | Yes; row 3 names `adapters/tracker.md`, `adapters/github-issues.md`, `scripts/tracker-gh.sh`; row D present |

**Grade:** usable as is (unchanged from review 1). The leaf-only requirement on #141 (https://github.com/ae-lexs/ai-software-factory/issues/141#issuecomment-7642523882) explains the `SUB_ISSUES` column and the `sub-issues` op.

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| Adapter script | `scripts/tracker-gh.sh` (+110) | yes (DoD 3) |
| Contract docs | `adapters/tracker.md`, `adapters/github-issues.md` | yes (DoD 3) |
| Tests | `scripts/tests/tracker-gh-queue.test.sh` (new, 210 lines, 61 rows) | yes (test plan row) |
| Review record | `docs/work/141/review.md` (review 1) | yes (stages/review.md Outputs) |

Attempt 2 (`03c46ed`, `4d999f8`) changes the test suite, one sentence of `adapters/tracker.md` and the script's header exit lines. The code of both ops is unchanged since `e0b7d30`.

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| [`48a9164`](https://github.com/ae-lexs/ai-software-factory/commit/48a9164) | Reproduced in review 1: `tracker-gh-queue: 4 passed, 26 failed`; the ops did not exist | yes: `48a9164`, then `66ee035`, `e0b7d30` |
| Attempt 2 ([`03c46ed`](https://github.com/ae-lexs/ai-software-factory/commit/03c46ed656f73efe6090d1e61a47d1e6a12d935d)) | Test-only: the new rows target review 1's mutants. Re-run by this reviewer: 11 of review 1's 12 mutants now fail the suite; one survives (F2) | n/a (no code change) |

## Review 1 findings on this head

| Review 1 | Fixed? | Evidence |
|---|---|---|
| F1 `sub-issues` refusal branches untested | Partly. (1)-(5) fixed: deleting the `errors` check, treating a null `subIssues` as a leaf, deleting the list-shape check, deleting the node-shape check, or replacing `read_rc` with `refuse` each now fails 2-3 rows. **(6) not fixed**: deleting the `totalCount > 100` check still leaves 61/61 (F1 (4), F2 below) | mutation of `scripts/tracker-gh.sh` at `4d999f8` |
| F2 `queue-fields` refusal branches untested | Yes. Each of the six mutants (node null on page 2, `. == floor`, the cached id read, response not an object, item not an object, issue with no repository) now fails at least one row, the `says` rows naming the message | same |
| F3 PR-body claims without a link | Yes. Gate, live read and the attempt-2 mutant run carry `(no link: reason)`; CI and the secret scan are linked to runs on `4d999f8`; the stale "to be read" CI line is gone | PR #194 body, Verification |
| F4 the parsing check misses keyword prefixes | Yes. The pattern now covers `while`, `until`, `if`, `elif`, `then`, `do`, `else`, `!`, `{` and `IFS=`, and the row requires all six probes to match. Other ways around it remain (F3) | `scripts/tests/tracker-gh-queue.test.sh`, the parsing row |
| F5 Project ids unreadable has no row | Yes. Rows for zero and two open Projects; the `\|\| exit 0` mutant fails 4 rows | same |
| F6 recorded exception and the test changed after red | Yes. "Recorded exceptions: one" names the `jq` vs `gh --jq` difference with its reason; Red first says the green commit rewrote the parsing check and renamed two rows | PR #194 body, Summary and Red first |
| F7 doc gaps | Yes. `adapters/tracker.md` Permissions says the two list reads look at the whole board and change nothing; the header exit list covers the reads' exit 2 | `adapters/tracker.md`, `scripts/tracker-gh.sh` header |

## Claims checked against the diff

| Ticket / PR claim | Where it holds | Result |
|---|---|---|
| One paged GraphQL query, 100 a page, through `call` (budget, ledger, back-off) | `queue_fields`, `Q_QUEUE`; rows "one query per page (2)", "each page in the ledger" | holds |
| `NUMBER<TAB>PHASE<TAB>ORDER<TAB>SUB_ISSUES`; PRs, drafts, other repos' issues skipped; repo match ignores case | `JQ_ROWS`; the good-read row (removing `ascii_downcase` fails it) | holds |
| Rows print only after every page passed | `rows` accumulated, printed after the loop; printing per page fails 3 rows | holds |
| Empty, malformed or failed read is exit 2, `REFUSED`, nothing on stdout; deferred and budget stay exit 4 | `refuse`, `read_rc`; both ops' exit-4 rows | holds |
| `sub-issues`: lines per child, none for a leaf; more than 100 or a disagreeing count refused | `JQ_SUBS` | holds in code; the `> 100` branch has no row that reaches it (F1 (4)) |
| "each of the review's 12 mutants ... Against the new suite, every one fails" | re-run at `4d999f8` | **does not hold**: the `> 100` mutant survives (F2) |
| "The suite has 61 rows"; the parsing check "catches 6 probes" | `tracker-gh-queue: 61 passed, 0 failed`, reproduced on the head | holds |
| Gate PASS and CI 6/6 green on `4d999f8` | CI run https://github.com/ae-lexs/ai-software-factory/actions/runs/49050284235 and secret scan https://github.com/ae-lexs/ai-software-factory/actions/runs/49050284277 (all six checks pass) | holds |

## Definition of done (pre-merge items, this PR's scope)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 3 | `queue-fields` in the contract and `tracker-gh.sh`; parsing only through `gh --json`/`--jq`; empty or malformed output exits 2; its fail-closed test | contract rows in both adapter docs; op and 61 rows in the diff; the `jq`-program difference is a recorded exception in the PR body | Met in substance; some refusal checks pass their rows only by accident (F1) |
| D | Documents for this PR: `adapters/tracker.md`, `adapters/github-issues.md`, the script header | updated and matching the code (review 1 F7 fixed) | yes |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no Go code or key types in the diff |
| L2 A PR claim without a link to its source | no | every checkable claim has a link, an issue or commit reference, or `(no link: reason)`; one claim is linked-by-reproduction but wrong (F2) |
| L3 Reading outside the handed set | no | this review ran with a full clone and the issue, as its brief directed (see Read scope) |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important | test-gap | Refusal checks whose rows pass only because another check refuses the same input, so the check itself can be deleted with every row green. Instances: (1) `queue-fields`, `items.nodes is not a list`: the only row serves `nodes: {}` on page 1, which then refuses as an *empty read*. On page 2 the mutant fails open: a good page 1 followed by a page with `nodes: {}` prints page 1's rows and exits 0, a partial board, the same pattern review 1 rated important (its F2 (1)). The head refuses it (`malformed Project page (... items.nodes is not a list)`). (2) `queue-fields`, `a next page with no endCursor`: the row passes because `jq -r` turns the null cursor into the string `null` and the stub has no `page-null` file, so the next call fails. (3) `sub-issues`, `the response is not an object`: no row; a non-object is refused anyway because `has("errors")` errors on it. (4) `sub-issues`, `more than 100 sub-issues`: the 101 fixture has 0 nodes, so the count check refuses it first (review 1 F1 (6), not fixed). With 101 nodes the head refuses, and the mutant prints all 101 lines. | Mutation of `scripts/tracker-gh.sh` at `4d999f8`: deleting each of the four checks leaves `tracker-gh-queue: 61 passed, 0 failed`. Direct runs with the suite's `gh` stub: (1) page 2 `nodes: {}`: head exit 2, mutant prints `11\t\t\t0` exit 0; (4) 101 nodes: head refuses, mutant prints 101 lines | open: one row each (page 2 `nodes: {}`; a `says` row for the endCursor message; `[1,2]` for `sub-issues` with a `says` row; 101 real nodes) |
| F2 | important | claim-without-proof | PR body, Attempt 2: "each of the review's 12 mutants passed the attempt-1 suite (30/30). Against the new suite, every one fails, with 1 to 4 rows each". One of the 12, deleting the `totalCount > 100` check (review 1 F1 (6)), still passes 61/61 on `4d999f8`. The claim carries a valid `(no link: ...)` with reproduction steps, and following them disproves it. | Mutation run above; PR #194 body | open: fix the row (F1 (4)) or correct the sentence |
| F3 | nice-to-have | test-gap | The "parsing only through jq" row is a word-pattern heuristic and misses other ways to parse the response by hand in either op: `mapfile`/`readarray`, the bash regex test (`=~`), parameter expansion (`${out#*:}`), or another interpreter (`python3 -c`). None is used today. | Each of those five lines, tested against the row's pattern, does not match | open: list what the row does not catch in its comment, or widen it |
| F4 | nice-to-have | other | PR body, Red first: "Green: [`66ee035`]." is a bracketed SHA with no URL, so it renders as literal brackets. The bare SHA still satisfies L2. | PR #194 body | open: PR-body fix |

**Safety.** None of the findings is a safety finding. Both ops are read only. A test gap or a wrong sentence in the PR body cannot lose data, leak a secret, change repos or infrastructure destructively, or get around a guard, so none is safety under stages/review.md, in or out of the `mistakes` class. The fail-open in F1 (1) and (4) is in the *mutants*, not the code: the head refuses each case.

**Verdict.** F1 and F2 are important and open, so this review does not pass on its own terms. Under the landing condition that applies from review attempt 2 on (nothing critical, no in-class safety finding), there is nothing that blocks the merge. Both open kinds (`test-gap`, `claim-without-proof`) were also reported in review 1.

## Read scope

| Source | Why read | Relied on (finding or verdict) |
|---|---|---|
| Issue #141 and its comments | the brief names it; the leaf-only requirement comment | context for step zero only |
| Full clone of the repo at `4d999f8` (and review 1 on the branch) | to run the suite, the mutations and the direct probes | yes: F1, F2, F3, red-first table. Each result can be reproduced from the PR's commits |
| PR #194 checks (`gh pr checks`) | the CI claim | the claims table only |

## Raise the bar (not blocking)

- A row helper that applies a mutant and checks the suite fails would make "every refusal has its own row" something the suite proves, rather than something each review reruns.
- `JQ_PAGE`, `JQ_ROWS` and `JQ_SUBS` repeat `bad` and the object/`errors` prelude. One shared jq module would give the next read the same checks.

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings (F1, F2 open)
- [x] Every document in this PR's scope updated and matching the code
- [ ] Head still green after this commit: to be read after the commit

## Changelog

| Date | Change |
|---|---|
| 2026-12-12 | Review attempt 2 of PR #194 against #141: review 1 F2-F7 fixed, F1 fixed except its instance (6); new F1-F4. |
