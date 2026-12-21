---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#215
created: 2026-12-21
findings:
  - {id: F1, severity: nice-to-have, kind: other, status: open}
  - {id: F2, severity: nice-to-have, kind: other, status: open}
  - {id: F3, severity: nice-to-have, kind: test-gap, status: open}
  - {id: F4, severity: nice-to-have, kind: docs-code-mismatch, status: open}
---

# Work item 215: review against the ticket

**Spec source:** issue #215, done-when items 1-3 (planned PR 1 of 2, part (b)); items 4-10 are PR 2 and not judged here. **Diff:** PR #216, `main...0a29f37` (attempt 1: 447b5e5 red, a55b282 green, d4c2d2b red, d34517d green; 2c6fca1 review 1; attempt 2: bac03b5 red, 0a29f37 green).
**Reviewer:** fresh-context subagent, 2026-12-21, context given: the spec, the diff, the PR body, the head tree, review 1 and the named evidence logs; nothing from the session that wrote it. **Attempt:** 2

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | Problem (a) and (b) with the observed failure; Done when split per planned PR; Scope and class. The live check (item 3) is the measurement. |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | The split and PR 2's design are recorded as orchestrator decisions (2026-12-20); nothing open. |
| Definition of done: each item tagged and naming an artifact; Documents row present | Items 1-3 name the behaviour, the tests and the live output. No explicit Documents row; `run --help` is the document and the PR updates it. |

**Grade:** usable as is for PR 1.

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| run coordinator | `internal/run/exec.go`, `internal/run/cmd.go` | yes |
| tests | `internal/run/deny215_test.go` (new) | yes |
| pin | `factory.yaml` (0.22.0 to 0.23.0) | yes |
| review 1 | `docs/work/215/review.md` | yes |

Attempt 2 (`git diff 2c6fca1 0a29f37 --stat`): `exec.go` (regex and comments), `cmd.go` (one `--help` sentence), `deny215_test.go` (three tests). `scripts/tracker-gh.sh` and `scripts/public-artifact-check.sh` are unchanged.

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `447b5e5`, `d4c2d2b` (attempt 1, tests only) | red-execute-1.log, red-execute-1b.log; checked by review 1 | yes |
| `bac03b5` (attempt 2, tests only) | red-execute-2.log; re-run by this review on `git archive bac03b5`: only `TestParkReplacesALocalPathAfterAnyBoundary` fails, with the check's own `(Users\|home)` and macOS temp path refusals, the predicted reason. `TestParkUsesTheConfigsDenyFileOverTheEnvironments` and `TestRunRefusesAnUnreadableDenyFile` pass on attempt 1's code, as the log and the PR body say (they close a test gap, not a defect). | yes (before `0a29f37`) |

On `0a29f37` the package passes (`go test -count=1 ./internal/run/`, re-run by this review). Native `go test -race` ok per native-macos-0a29f37….log; gate-check PASS per gate-0a29f37….log; CI 6/6 on `0a29f37` (`gh pr checks 216`: gitleaks, go, lint, pin-bump, test-linux, test-macos all pass, run 50709959837).

## Review 1's findings

| # | Review 1 severity | Fixed? | How this review verified it |
|---|---|---|---|
| F1 | important (claim-without-proof) | yes | PR body, Summary bullet 2 now links the `os/exec` `Cmd` documentation and names `TestParkUsesTheConfigsDenyFileOverTheEnvironments`; Verification bullet 3 says `(no link: the manifest is in the operator's local notes, not in this repo)`. Mutation `append(extra, os.Environ()...)` in `shEnv` (a copy) is now killed by that test. |
| F2 | nice-to-have (test-gap) | in part | The environment-order mutation is now killed (above), and a mode-000 deny file is refused at start (`TestRunRefusesAnUnreadableDenyFile`, passes). Review's and Merge's link checks still have no real-script test: `nil` env at `exec.go:474` and `exec.go:638` (copies) still pass the package. Carried as F3 below. |
| F3 | nice-to-have (other) | yes | The start class is now `(^\|[^A-Za-z0-9_./~])` (`exec.go:700`). `bac03b5` red and `0a29f37` green re-run; a 44-input probe of the regex, with the real check run on its output, shows `[`, `{`, `<`, `,`, `:`, `-`, `@`, `*`, `!`, `=`, a tab, `«`, an em dash all replaced. Two residual shapes remain (F1 below), both fail closed. |
| F4 | nice-to-have (docs-code-mismatch) | yes | `run --help` (`cmd.go:74-75`) says the comment says `<local path>` and the row keeps the reason; the `localPathRE` comment now says "then at least one more /" (matches `/Users/`); the Park doc comment is wrapped. |
| F5 | nice-to-have (scope-drift) | yes | PR body, **Recorded exceptions**: `publicWhy` is outside the Scope list, with the reason (done-when 3). |

## Claims checked against the diff

| Ticket claim | Where it holds | Result |
|---|---|---|
| 1. The deny-list path is resolved once, from the local config | `internal/run/cmd.go` (`deny := cfg.Values[...]`, `Exec.Deny: deny`) | holds |
| 1. It is passed to every command that checks or posts a comment | `Exec.denyEnv` used by Review's link check (`exec.go:474`), Merge's link check (`exec.go:638`) and Park's `tracker-gh.sh comment` (`exec.go:724`); no other caller of either script in `internal/run` (`grep -n 'public-artifact-check\|tracker-gh' internal/run/*.go`) | holds |
| 1. Still fails closed, with a clear error, when the file is missing | `readableFile` refuses at start (exit 3, naming key and path); at park time the real check exits 2 naming the path and no row is written (`TestParkFailsClosedWhenTheDenyFileIsGone`) | holds |
| 2. Tests, red first | `TestParkPostsWithTheDenyFileFromTheConfig`, `TestParkFailsClosedWhenTheDenyFileIsGone`, `TestRunRefusesAMissingDenyFile`, all red at `447b5e5`; mutation `mustEnv(e.Clone, nil, …)` in Park is killed | holds |
| 3. Live check: re-run on factory-fixture#1, child refuses, item parks, comment posted, row written, output kept | live-pr1-run-2.log (exit 0, "the queue is empty"), live-pr1-park.md, the posted [factory-fixture#1 comment](https://github.com/ae-lexs/factory-fixture/issues/1#issuecomment-7898289521); checked by review 1. The run was on `d34517d`; attempt 2 changed only `publicWhy`'s start class, comments and tests, and the live park reason named no path, so the live result carries to `0a29f37` | holds |
| PR body: URLs and `origin/main` are left alone | Probe: `https://…`, `http://…`, `origin/main`, `refs/heads/x`, `refs/remotes/origin/main`, `docs/work/1/manifest.md`, `./scripts/x.sh`, `../a/b` unchanged; `\| a \| /Users/<u>/y \| b \|` and `\|/Users/<u>/y\|` with a macOS temp path in the next cell keep every `\|` | holds |
| PR body: the check is not weakened | `publicWhy` only removes text before the check; the check still runs on `park.md`; neither script changed | holds |
| PR body: the row keeps the reason | `exec.go:727` writes the raw `why`; asserted in `TestParkPostsAReasonThatNamesALocalPath` | holds |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | Resolve once from the config, pass to every comment check, fail closed with a clear error | see claims above | yes |
| 2 | Tests, red first | `447b5e5`, `d4c2d2b`, `bac03b5`, re-run by reviews 1 and 2 | yes |
| 3 | Live check on factory-fixture#1, full output kept | live-pr1-run.log, live-pr1-run-2.log, live-pr1-park.md, live-pr1-execute-result.json, the posted comment | yes |
| D | Documents: `factory run --help` | `internal/run/cmd.go:70-75` matches the code (deny file rule and the comment's path replacement) | yes |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types in the diff |
| L2 A PR claim without a link to its source | no | Review 1's two hits now link or give a reason. The closest remaining sentence, "Both passed on attempt 1's code" (Attempt 2, F2), is checkable at `bac03b5`, linked in the next bullet. The gate, native and CI lines each name the commit. |
| L3 Reading outside the handed set | no finding rests on an unlisted source | see Read scope |

Known failure classes (`standards/hooks-and-checks.md`): K1, missing, folder and mode-000 deny files each refused at start, with a test each; K3, the row is written only after the comment succeeded; K4, the check runs on `park.md` after it is written. K2 and K5 not touched.

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | nice-to-have (not a safety finding: each miss is refused by the check, nothing is posted) | other | Two path shapes the check catches are still not replaced: a home path right after `/` (`//Users/<u>/y`, and so a `file:` URL of a home path, which the check's file-URL pattern refuses anyway) and right after `~` that follows a name (`x~/Users/<u>/b`). The check's start class `[^A-Za-z0-9_.]` lets `/` and `~` precede a path; `localPathRE`'s `[^A-Za-z0-9_./~]` does not, by design (so a URL's `//` is left alone). A park whose reason has one of these shapes still stops the line. The comment's "as the check's own patterns allow" reads broader than this. Also: a path with a space in it is replaced only up to the space, and the rest goes to the check (with the operator's deny file, a vault-shaped path left a clean residue in this review's probe). | this review's 44-input probe of `localPathRE`, with `public-artifact-check.sh` run on its output: lines `//Users/<u>/y`, `x~/Users/<u>/b`, a `file:` URL of a home path are the only path refusals | Optional: name the two shapes in the comment; replacing them would need URL-aware matching, not worth it for shapes no known park reason has |
| F2 | nice-to-have (not safety: the comment loses text, it never gains any) | other | The tail stops only at a space, a quote, a backtick, `\|`, `,`, `;`, `)`, `]`, `}`, `>` and `»`, so it eats what follows a path with no space: `/Users/<u>/b: exit 2` posts `<local path> exit 2` (the colon is gone), `/tmp/a/b(exit 2) tail` posts `<local path> 2) tail`, `/tmp/a/b[0] tail` posts `<local path>] tail`, `/Users/<u>/b—/Users/<v>/d` is one `<local path>`. It also replaces slash-words that are not paths: `PASS /FAIL/` and `1 /2/3` become `<local path>`, and the trailing tilde-slash of the check's own home-relative pattern, when a park reason quotes the check's refusal, becomes `<local path>`. The comment documents the stop set, so the code matches its doc; the cost is a less readable park reason. | the same probe | Optional: stop the tail at `:` followed by a space, and at `(`/`[` |
| F3 | nice-to-have (not safety) | test-gap | Mutations of the regex and the env wiring that survive the whole package (each in a copy, `go test -count=1 ./internal/run/`): `.` allowed as a start (relative `./x/y` paths would be replaced); `~` allowed as a start; `,` dropped from the tail stops; `\|` dropped from the tail stops (the PR body's table-cell claim is untested); `(?:/…)+` relaxed to `(?:/…)*` (one-part slash-words like `/FAIL` replaced); Review's and Merge's link checks given `nil` env (review 1 F2's remainder). Killed: `/` allowed as a start, the old start class, `:` excluded, `»` and `]` dropped from the stops, `\s` dropped, `${1}` dropped, `publicWhy` removed, Park's `nil` env, the env order reversed. | this review's 17 mutation runs | Add `./scripts/x.sh`, `\|/Users/<u>/b\|c\|`, `/Users/<u>/b,/Users/<v>/d` and `PASS /FAIL/` to the keep/replace lists; a real-script test for Review's and Merge's link checks |
| F4 | nice-to-have (not safety) | docs-code-mismatch | PR body: the Documents row for `run --help` lists only the deny-file rule, not the path-replacement sentence added for review 1 F4; the Verification "Tests" bullet lists only attempt 1's four tests (`TestRunRefusesAnUnreadableDenyFile` is named nowhere in the body); "CI: 6/6 on `d34517d`" is not updated for `0a29f37` (also 6/6); and the live check line says "this PR's head", which was `d34517d` then (live-pr1-run-2.log), not the current head. | PR #216 body; `gh pr checks 216` | Edit the PR body; no commit needed |

No critical or important findings. No safety finding (threat class `mistakes`; every gap above fails closed or only shortens the posted text).

## Read scope

| Source | Why read | Relied on (finding or verdict) |
|---|---|---|
| issue #215 (body) | the spec | yes (all) |
| PR #216 body, diff, checks | the change, its claims, CI on the head | yes (all; F4) |
| the head tree at `0a29f37`, `git archive` of `bac03b5` | code, tests, contracts, the red re-run, the probe, mutations | yes |
| review 1 (`docs/work/215/review.md` at `2c6fca1`) | the findings to check | yes |
| red-execute-2.log, gate-0a29f37….log, native-macos-0a29f37….log, live-pr1-run-2.log, live-pr1-park.md | attempt 2's red, gate and native evidence; the live run's commit | yes (red-first, DoD 3, F4) |
| the operator's deny file | one probe of a vault-shaped path's residue against the real private names | yes (F1's last sentence only; no name from it is quoted here) |

## Raise the bar (not blocking)

- PR 2's live run is the first chance to see `publicWhy` on a real path-bearing park reason; keep its park comment beside the run log.
- `readableFile` opens before it stats, so a FIFO would block the start (review 1's note, still open; out of the threat model).

## Gate

- [ ] `review.md` committed on the PR head
- [x] No open critical or important findings
- [x] Every document in the definition of done updated and matching the code
- [ ] Head still green after this commit: <check run link>

**Verdict: PASS.** Review 1's F1 is fixed, F3-F5 are fixed, F2 is fixed in part (the rest is F3 here, nice-to-have). Nothing critical, no safety finding: the landing condition (review attempt 2) is met.

## Changelog

| Date | Change |
|---|---|
| 2026-12-21 | Review attempt 2 of PR #216 against #215 (planned PR 1 of 2). |
