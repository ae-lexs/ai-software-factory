---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#141
created: 2026-12-12
findings:
  - {id: F1, severity: important, kind: test-gap, status: open}
  - {id: F2, severity: important, kind: test-gap, status: open}
  - {id: F3, severity: important, kind: claim-without-proof, status: open}
  - {id: F4, severity: nice-to-have, kind: test-gap, status: open}
  - {id: F5, severity: nice-to-have, kind: test-gap, status: open}
  - {id: F6, severity: nice-to-have, kind: other, status: open}
  - {id: F7, severity: nice-to-have, kind: docs-code-mismatch, status: open}
---

# Work item 141: review against the ticket

**Spec source:** issue #141 and its approved spec (gate comment https://github.com/ae-lexs/ai-software-factory/issues/141#issuecomment-7607309394). **Diff:** PR #194, `main...e0b7d30d7118ac661d8ff8d20806af75b1d29c06`.
**Reviewer:** fresh-context Claude reviewer, 2026-12-12, given the spec, the issue, the PR body and the diff (full clone at the head). **Attempt:** 1

**Scope.** PR 1 of #141's split: the two tracker reads (`tracker-gh.sh queue-fields` and `sub-issues`), their adapter contract rows and their tests. That is spec DoD row 3 and the test-plan row for `queue-fields` (A2 (a) with Alexis's condition). The Go queue, the continuation check, the run loop and the other documents land in later PRs and are not judged here.

**Threat class:** `mistakes` (an honest but mistaken agent; input the factory itself produces).

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | Present |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | A1 and A2 answered by Alexis (gate comment above); D1-D15 decided with evidence |
| Definition of done: each item tagged and naming an artifact; Documents row present | Yes; row 3 names `adapters/tracker.md`, `adapters/github-issues.md`, `scripts/tracker-gh.sh`; row D present |

**Grade:** usable as is. The later requirement on #141 (only leaf items run; a parent refuses and names its children) explains the extra `SUB_ISSUES` column and the `sub-issues` op beyond A2's `number<TAB>phase<TAB>order`.

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| Adapter script | `scripts/tracker-gh.sh` (+107) | yes (DoD 3) |
| Contract docs | `adapters/tracker.md`, `adapters/github-issues.md` | yes (DoD 3) |
| Tests | `scripts/tests/tracker-gh-queue.test.sh` (new, 137 lines; picked up by `scripts/run-tests.sh`, which runs every `*.test.sh`) | yes (test plan row) |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| [`48a9164`](https://github.com/ae-lexs/ai-software-factory/commit/48a9164) | Reproduced by the reviewer: `tracker-gh-queue: 4 passed, 26 failed`, the 4 passes being the usage rows (unknown op prints the usage). Fails because the ops don't exist, as the body says | yes: `48a9164` then `66ee035` then `e0b7d30` |

The green commit `66ee035` also edits the test: two rows renamed from "usage 2" to "bad input" with a new `must be` check, and the parsing-rule check rewritten (see F4, F6).

## Claims checked against the diff

| Ticket / PR claim | Where it holds | Result |
|---|---|---|
| One paged GraphQL query, 100 a page, through `call` (budget, ledger, back-off) | `scripts/tracker-gh.sh` `queue_fields`, `Q_QUEUE`; test rows "one query per page (2)", "each page in the ledger" | holds |
| `NUMBER<TAB>PHASE<TAB>ORDER<TAB>SUB_ISSUES`; PRs, drafts, other repos' issues skipped; repo match ignores case | `JQ_ROWS`; good-read row covers each | holds |
| Rows print only after every page passed | `rows` accumulated, `printf` after the loop; row "page 2 malformed after a good page 1" | holds |
| Empty, malformed or failed read is exit 2, `REFUSED`, nothing on stdout; deferred and budget stay exit 4 | `refuse`, `read_rc`; rows 2-15 | holds for `queue-fields`; the exit-4 pass-through of `sub-issues` is untested (F1) |
| `sub-issues`: `OWNER/REPO#N` lines, none for a leaf; more than 100 or a count that disagrees is refused | `JQ_SUBS`, `sub_issues` | holds; several of its refusals are untested (F1) |
| "Every read of the response is a jq filter" | both ops read the response only with `jq` | holds; the guarding test is weaker than described (F4) |
| No Go code and no behaviour of the existing ops changed | diff adds two functions, two dispatch lines and header lines only | holds |
| 30 rows in the suite, 8 for `sub-issues`; existing `tracker-gh.test.sh` 60/60 | Reproduced: 30/30 and 60/60 at `e0b7d30` (after `make install`) | holds; 60/60 is not linked (F3) |

## Definition of done (pre-merge items, this PR's scope)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 3 | `queue-fields` in the contract and `tracker-gh.sh`; parsing only through `gh --json`/`--jq`; empty or malformed output exits 2; its fail-closed test | contract rows in both adapter docs; op and tests in the diff | Met in substance. Parsing uses the `jq` program, not `gh --jq` (disclosed in the PR body, F6). Fail-closed tests exist, with gaps (F1, F2) |
| D | Documents for this PR: `adapters/tracker.md`, `adapters/github-issues.md`, the script header | updated in the diff and match the code, with the small gaps in F7 | yes |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no Go code or key types in the diff |
| L2 A PR claim without a link to its source | yes | PR body Verification (F3) |
| L3 Reading outside the handed set | no | this review ran with a full clone and the issue, as its brief directed (see Read scope) |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important | test-gap | `sub-issues` has refusal branches with no test. Instances: (1) a GraphQL `errors` key in a 200 response; (2) `subIssues` null ("no sub-issue list"); (3) `nodes` not a list or `totalCount` not a number; (4) a sub-issue node with a non-number `number` or no repository; (5) the exit-4 pass-through (rate limit deferred, budget spent) for this op. For (2) and (3) the surviving mutant fails open: a parent whose list is missing or malformed reads as a leaf (exit 0, no lines), which is the input #141's "a parent refuses and names its children" rule depends on. (6) The `totalCount > 100` branch is also never reached alone (the 101 fixture is also caught by the count check). | Mutation of `scripts/tracker-gh.sh` at `e0b7d30`: deleting the `errors` check, replacing `$i.subIssues // bad(...)` with an empty list, deleting the list-shape check, deleting the node-shape check, replacing `read_rc` with `refuse` in `sub_issues`, or deleting the `> 100` check each leaves `tracker-gh-queue: 30 passed, 0 failed` | open: add one fixture row each |
| F2 | important | test-gap | `queue-fields` refusal branches with no test. Instances: (1) no `data.node.items` (`node: null`); on a later page the surviving mutant (treating it as an empty page) prints page 1's rows and exits 0, a partial board, which is exactly what "all or nothing" rules out; (2) an issue number that is a non-integer number (`11.5`): the `. == floor` part of `int` can be deleted with no test failing; (3) a cached Project id that is unreadable (`jq -er '.id \| strings'`): replacing it with a plain `jq -r .id` survives. Branches that, deleted, still refuse only by an accidental jq error: (4) the response not an object, (5) an item not an object, (6) an issue with no repository. | Mutation at `e0b7d30`: each of the six edits leaves 30/30 passing | open: rows for (1)-(3) needed; (4)-(6) cheap to add in the same pass |
| F3 | important | claim-without-proof | Lens L2: checkable claims in the PR body with no link and no `(no link: reason)`. Instances: (1) Verification, Live read: "159 rows over 2 pages at 1 point each", "the five parents show their sub-issue counts" (a live read has no public source, so it needs the escape and its reason); (2) Verification, Tests: "The existing `tracker-gh.test.sh` still passes (60/60)" (true when reproduced, but not linked; a CI run link would do); (3) Verification, CI: "to be read on the head before review" is stale now that CI has run on the head. The same live measurement is stated as a fact in the `adapters/github-issues.md` cost row ("measured 2026-12-12") with no source. | PR #194 body, Verification section | open: PR-body fix, no new commit needed (stages/review.md On fail) |
| F4 | nice-to-have | test-gap | The "parsing only through jq" check matches a command only after `^`, `\|`, `;`, `&`, `(` or `$(`, so it misses commands after `while`, `if`, `then`, `do`, `!` or `{`. The PR body describes it as "no `awk`, `sed`, `cut`, `grep`, `read` ... in either op". | Inserting `while read -r x; do :; done <<<"${list}"` and `if grep -q x <<<"${list}"; then :; fi` into `sub_issues` leaves the row PASS and the suite 30/30 | open: widen the prefix set and add a second positive control |
| F5 | nice-to-have | test-gap | The refusal when the Project's ids can't be read ("the Project of REPO can't be read", e.g. zero or two open Projects, `ids` exit 1 turned into exit 2) has no row. Only its exit-4 branch is covered, by the budget-spent row. | Replacing `\|\| read_rc $? queue-fields ...` with `\|\| exit 0` fails only "budget spent -> 4"; no fixture serves a `projectsV2` list other than one open Project | open |
| F6 | nice-to-have | other | Alexis's A2 condition and spec DoD row 3 say parsing goes through "`gh --json`/`--jq`"; the PR uses the `jq` program on `call`'s raw output, with a sound reason (the ledger cost and the refused response's reset header need the raw response). The PR body calls this a "contract difference" but also says "Recorded exceptions: none". The two statements should agree, and the difference should reach Alexis as a recorded exception. Also, the green commit `66ee035` rewrote the red commit's parsing check and renamed two rows; the body does not say the test changed after red (the change is not a weakening: the old `\bread\b` would have matched the word "read" in the ops' own messages). | PR #194 body, Summary and Red first; `git diff 48a9164 e0b7d30 -- scripts/tests/` | open |
| F7 | nice-to-have | docs-code-mismatch | Small doc gaps. Instances: (1) `adapters/tracker.md` Permissions now says every stage may use "them on its own work item", but **list queue fields** reads the whole board, not one work item; (2) `scripts/tracker-gh.sh` header, the general exit list ("Exit 1: ... a failed call. Exit 2: usage") is not updated for the two reads, which exit 2 on a failed call; the op-specific paragraph above it is correct. | `adapters/tracker.md` Permissions; `scripts/tracker-gh.sh` header, exit lines | open |

**Safety.** None of the findings is a safety finding. Both ops are read only; a gap in their tests cannot lose data, leak a secret, change repos or infrastructure, or get around a guard, so none is safety under stages/review.md, in or out of the `mistakes` class. F1 (2)-(3) and F2 (1) are fail-open *mutants*, not fail-open code: the code at the head refuses each case.

F1, F2 and F3 are important and open, so this attempt does not pass.

## Read scope

| Source | Why read | Relied on (finding or verdict) |
|---|---|---|
| Issue #141 and its comments | the brief names it; the leaf-only requirement comment | context for step zero only; no finding rests on it |
| Full clone of the repo at `e0b7d30` (and `48a9164`) | to run the suites and the mutations | yes: F1, F2, F4, red-first proof. Every result is reproducible from the PR's commits |

## Raise the bar (not blocking)

- A shared `fail-closed` table for both ops (spec DoD row 5's convention) would make every refusal's row visible at a glance; it lands with a later PR of #141.
- `JQ_ROWS` and `JQ_SUBS` could share the `bad`/`int` helpers as one jq module, so the next read added to the adapter starts from the same checks.

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings (F1, F2, F3 open)
- [x] Every document in this PR's scope updated and matching the code (nice-to-have gaps in F7)
- [ ] Head still green after this commit: to be read after the commit

## Changelog

| Date | Change |
|---|---|
| 2026-12-12 | Review attempt 1 of PR #194 against #141. |
