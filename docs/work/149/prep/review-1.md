---
type: review
schema_version: 1
work_item: "ae-lexs/ai-software-factory#149"
created: 2026-12-21
findings:
  - {id: F1, severity: important, kind: claim-without-proof, status: open}
---

# Work item 149 (preparation): review against the spec

**Verdict: FAIL**, on one important finding (F1) in the PR body only. The code, the vendored files and the licence record pass; F1 needs no commit.

**Spec source:** the orchestrator's brief and Alexis's licence answer (`spec.md`), not a ticket-template issue. **Diff:** PR #220, `main...e91e69a976da4b131194b13ca6bd51546e1ce49c`, base `0fd589e`.
**Reviewer:** independent Claude agent, 2026-12-21, fresh context: the handed set, plus the sources in Read scope. **Attempt:** 1

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present | No: it is a short brief, not the ticket template. It states the files, the test, the forbidden paths and the licence line, which is enough for a copy with a checksum test |
| Decision section | The one open question, the licence, is answered by Alexis (2026-12-21) |
| Definition of done | No tagged list. The three bullets and the licence answer are used as one below. `threat_class: mistakes` is stated |

**Grade:** usable as is for this preparation PR.

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| `third_party/go-senior-level-handbook/` | 12 added: 9 chapters, `LICENSE`, `SOURCE.md`, `handbook_test.go` | yes |
| `docs/work/149/prep/red-1.log` | 1 added | yes |
| `README.md` | 1 line changed (License) | yes: a consequence of the second licence |

14 files. Nothing under `.github/workflows/`, `.gitleaks*`, `Makefile`, `factory.yaml`, `cmd/`, `internal/`, `go.mod`, `go.sum` or `docs/adr/`; no file deleted.

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `3d17772` | `docs/work/149/prep/red-1.log`: nine chapters can't be read, `SOURCE.md` missing | yes: it is the parent of `e91e69a`. It holds only the test and the log. The test file is byte-identical at both commits. Run alone in a scratch module, it gives the same failures |

## Claims checked against the diff

| Claim | Where it holds | Result |
|---|---|---|
| Chapters 01-09 are unmodified copies at `010b9b9a6121f81bb0a54f74b570b57439ff537e` | Fetched each through the contents API; `cmp` equal for all nine. The nine sums equal those in `handbook_test.go` and in `SOURCE.md` | holds |
| The handbook has no LICENSE there; its README says MIT | The full file list at the commit has none and the contents API gives 404; README lines 165-167 are `## License`, `[MIT](LICENSE)`. `main` has none either | holds |
| `LICENSE` is the standard MIT text with "Copyright (c) 2026 Alexis Nava" | Compared with GitHub's MIT template: only the copyright line and a trailing blank line differ | holds |
| `SOURCE.md` records URL, commit, date, licence, the missing LICENSE, the README's MIT and Alexis's confirmation | `SOURCE.md`; the commit date 2026-02-06 matches the API | holds |
| The chapters link to five deep dives that don't resolve here | Five distinct `DD_*.md` names in the chapters | holds |
| The root README names this folder's licence | `README.md`, License | holds |
| The test fails on drift | Mutated scratch copies, below | holds |
| CI's `go` job runs the test | `ci.yaml` job `go` runs `make go`; `Makefile` `go-test` runs `go test -race ./...`. The job's log on the merge of `e91e69a` into `0fd589e` has `ok .../third_party/go-senior-level-handbook 1.014s` | holds |
| No pin bump | `scripts/pin-bump-check.sh` matches only `cmd/`, `internal/`, `go.mod`, `go.sum`; none changed. CI `pin-bump` passed (script read, not run) | holds |
| Gate, native run, CI 6/6 | The two logs and `ci.log` in `checks/`, all on `e91e69a` | holds |

**Drift, each on its own scratch copy** (`go test -race -count=1`, go1.26.11, macOS):

| Change | Result |
|---|---|
| none | ok |
| one space added to chapter 03 | FAIL, sha256 differs |
| chapter 05 with CRLF line ends | FAIL, sha256 differs |
| chapter 07 removed | FAIL, can't be read |
| `DD_X.md` added | FAIL, no sum |
| a subfolder added | FAIL, no sum |
| one sum changed in `SOURCE.md` | FAIL, `TestTheSourceRecordMatchesTheSums` |
| `LICENSE` text replaced | ok: not covered (Raise the bar) |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | Chapters, source record, licence per Alexis's answer | Claims above | yes |
| 2 | A Go test fails on any drift of a vendored file | Drift table | yes |
| 3 | No stop-the-line file touched; the `go` job covers the test | Diff stat; the job's log | yes |
| D | Documents: `SOURCE.md`, `README.md` | Both in the diff and matching the files | yes |

**Public artifacts:** `public-artifact-check.sh` is clean on the PR body, the commit messages, the README, `SOURCE.md`, `LICENSE`, the test and the red log. Tracker comments were not read. On chapter 07 it matches line 225, an HTTP route in a code example that looks like a home path: a false positive in third-party text the check isn't run on. **ADR amendments:** no ADR changed, so the check was not run.

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | the test compares sha256 hex strings |
| L2 A PR claim without a link to its source | yes | `pr-body.md`, Verification (F1) |
| L3 Reading outside the handed set | yes, by instruction | Read scope. The coordinator asked for these reads; no finding rests on them |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important (lens L2; not safety) | claim-without-proof | **PR-body Verification claims with no link and no `(no link: reason)`.** (a) Tests: "One space added to the real chapter 03 also failed the first test; the change was undone": no source of any kind. (b) Gate: `gate-check.sh` PASS and the native `go test -race` run name the SHA, but not that the logs are local. (c) CI: "6/6" has no link to the runs, though they are public. (d) The sums: "The same files read through GitHub's contents API give the same sums" has no source or reason | `pr-body.md`, Verification. All four are true: (a) and (d) reproduced here, (b) and (c) seen in `checks/`. (a) and (d) are the clear hits; (b) and (c) name a commit SHA, which L2's text accepts, but earlier reviews rated the same gate and CI lines a hit (`docs/work/192/review-1.md` F3, `docs/work/141/review-pr196-1.md` F5) | open. Fix in the PR body, no commit (`stages/review.md`, On fail): `(no link: local run)` on (a), (b) and (d), and a link to [run 50980619300](https://github.com/ae-lexs/ai-software-factory/actions/runs/50980619300) on (c) |

No critical findings, no safety findings, no finding on the diff itself.

## Read scope

| Source | Why read | Relied on (finding or verdict) |
|---|---|---|
| `ae-lexs/go-senior-level-handbook` at `010b9b9`: file list, root files, commit; `main`'s file list | the byte comparison and the licence facts, as instructed | yes, the claims table; anyone can repeat it from the public repo |
| PR #220 through the API: body, commits, files, and `handbook_test.go` at `3d17772` | commit order, the test unchanged from red to green, `pr-body.md` equal to the live body | yes, the red-first proof |
| Check runs on `e91e69a` and the `go` job's log (job 157387573940) | `checks/ci-go-job.log` in the handed set is empty (0 bytes) | yes, the `go` job claim; `Makefile` and `ci.yaml` in `head/` support it too |
| GitHub's MIT licence template | compare the `LICENSE` text | yes, the claims table |

## Raise the bar (not blocking)

- `LICENSE` is allowed by name but its text isn't checked, so an edit passes. A sum for it would cover the whole folder. The spec asks only for files taken from `010b9b9`, which `LICENSE` isn't.
- The README's Layout table has no row for `third_party/`.

## Gate

- [ ] `review.md` committed on the PR head (as `docs/work/149/prep/review.md`)
- [ ] No open critical or important findings: F1 open
- [x] Every document in the definition of done updated and matching the code
- [ ] Head still green after this commit

## Changelog

| Date | Change |
|---|---|
| 2026-12-21 | Review attempt 1 of PR #220 against the preparation spec of #149. |
