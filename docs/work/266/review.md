---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#266
created: 2026-12-26
attempt: 2
verdict: fail
safety: []
findings:
  - {id: F1, severity: important, kind: fail-open, status: fixed}
  - {id: F2, severity: important, kind: fail-open, status: fixed}
  - {id: F3, severity: important, kind: other, status: fixed}
  - {id: F4, severity: nice-to-have, kind: fail-open, status: fixed}
  - {id: F5, severity: nice-to-have, kind: other, status: fixed}
  - {id: F6, severity: nice-to-have, kind: test-gap, status: open}
  - {id: F7, severity: nice-to-have, kind: docs-code-mismatch, status: fixed}
  - {id: F8, severity: nice-to-have, kind: other, status: fixed}
  - {id: N1, severity: important, kind: fail-open, status: open}
  - {id: N2, severity: nice-to-have, kind: fail-open, status: open}
  - {id: N3, severity: nice-to-have, kind: other, status: open}
  - {id: N4, severity: nice-to-have, kind: other, status: open}
  - {id: N5, severity: nice-to-have, kind: docs-code-mismatch, status: open}
---

# Work item 266: review against the ticket

**Spec source:** issue #266. **Diff:** PR #269, `main...e577f83c6b46c4931f4b58f3d7bdd53aa4ad8c67`.
**Reviewer:** fresh-context reviewer, 2026-12-26, the handed set plus the sources under Read scope. **Attempt:** 2

**Result.** Review 1's three important findings are fixed. One new important finding is open (N1): once a declared path is renamed or removed on `main`, no declaration gives the whole list. Nothing is critical and nothing is a safety finding, so the landing condition for attempt 2 doesn't stop the merge.

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present | As in review 1: problem, done when, decisions, scope and class. No separate measurement plan |
| Decision section: every concern cited or answered; no needs-human-approval left | Yes: #24 D3 to D6, and the threat class (`mistakes`) |
| Definition of done: items name artifacts; documents listed | Yes: seven items, documents in item 7 |

**Grade:** usable as is.

## Diff stat

| Area | Files | Inside the ticket's scope? |
|---|---|---|
| The command | `internal/train/`, `cmd/factory/`, `scripts/train.sh`, `scripts/tests/train.test.sh`, `deploys.yaml` | yes |
| Artifact types and the key | `schemas/`, `templates/`, `scripts/factory-new.sh`, `scripts/tests/artifact-check.test.sh` | yes |
| Documents, pin, evidence | `standards/artifacts.md`, `stages/spec.md`, `stages/verify.md`, `docs/ADOPTING.md`, `skills/factory-new/SKILL.md`, `factory.yaml`, `docs/work/266/` | yes |

28 files. No context packet was handed over, so there is no file prediction to compare with.

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `42c5b5b` | `docs/work/266/red-1.log` | yes (review 1) |
| `8bff239` (attempt 2) | `docs/work/266/red-2.log`: the new tests fail on `4fb97d3`, for F1, F2, F4, F5 and F8 | not checked: the commit wasn't on GitHub yet. The log's failures match the findings |

## Review 1's findings at this head

| # | State | How it was checked |
|---|---|---|
| F1 | fixed | `deploys.yaml` against the pilot at `7da4eba`. `scripts/deploy.sh` runs `proto-gen.sh`, `auth-keys.sh` and `schema.sh`; `auth-keys.sh` sources `scripts/lib/tmp.sh`; the toolbox comes from `docker-compose.yaml`, `docker/toolbox.Dockerfile`, `versions.env`, `go.mod` and `go.sum`; the images build from `docker/` and the Go folders; `schema.sh` runs `cmd/schemactl` on `proto/`; Terraform reads only files under `terraform/`, and the manifests are under `k8s/`. All are declared, and all 17 paths are on `main`. There is no `.dockerignore` or compose override |
| F2 | fixed | Both reproductions now exit 3 and name the path or the repo. What the path check leaves is N1 and N2 |
| F3 | fixed | The interface is gone; `git` is one function |
| F4 | fixed | (a) to (e): blank and null `live_check`, no manifest, `Dev` or an empty repo or environment, and a bad or empty `next_window` are refused; a linked folder and a commit with no subject are listed. Still possible, and the spec says so: a row that names another real-looking repo or environment |
| F5 | fixed | A lone number prints "no item". Two other subject shapes are N3 |
| F6 | open, in part | Now killed: an unreadable work root, a failed `git log`, no `next_window` key, a null `live_check`, the pin check. Tests were added for an item folder with no manifest, `FACTORY_CLONE` and `scripts/train.sh`. The rest still survive, below |
| F7 | fixed | The manifest template, the `factory-new` skill and the four changelogs |
| F8 | fixed | The fetch runs through `netcall.Run`; without it `TestPendingFetchHasALimit` fails |

## Claims checked against the diff

| Claim | Where it holds | Result |
|---|---|---|
| Lists commits by path, owed checks, open and next window | `internal/train/cmd.go` (`pending`) | holds |
| It never passes a part off as the whole | `internal/train/records.go` | the four cases the PR body names hold; N1 and N2 are cases where it does |
| The paths are all that the pilot's deploy script reads | `deploys.yaml` | holds at the pilot's `7da4eba` |
| Live run: 1 commit, as by hand | `docs/work/266/green-2.log` | the commit holds: `git log 8aa2c00..origin/main` on the 17 paths gives `21870ac` only. The owed count rests on private records and wasn't checked |
| 14 fixes removed in turn, 13 fail a test, one changes nothing | `docs/work/266/green-2.log` | 12 re-run with mutants of my own: 11 killed, and the survivor (`TrimSpace`) changes nothing. The two on item folders weren't re-run |
| Nothing existing gets weaker | `schemas/manifest.schema.yaml`, `scripts/factory-new.sh`, `cmd/factory/main.go` | holds: one optional key, one clearer refusal, one new subcommand |
| Pin 0.36.0 | `factory.yaml` | holds; a different pin is refused, now with a test |
| The gate passed on this head | `checks/` | holds: `gate-check: PASS` on `e577f83`, lint 0 issues, `train.test.sh` among the suites |
| Links in the PR body | 17 files, 2 commits | every linked file is in the head's tree. The links to `e577f83` and `8bff239` gave 404 at review time, because the branch wasn't pushed yet; `42c5b5b` resolves |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | Two artifact types | schemas, templates, `artifact-check` cases | yes |
| 2 | `deploys.yaml` | the file, `ReadDeclared` | yes |
| 3 | `factory train pending` | `internal/train` | yes |
| 4 | Never a short list as if whole | `TestPendingRefusals` | for every case the item names; not for N1 |
| 5 | `live_check` | schema, stages | yes |
| 6 | Tests, red then green, live run | `train_test.go`, the four logs | yes for the inputs named; F6 for the rest |
| D | Documents: `standards/artifacts.md`, `stages/spec.md`, `stages/verify.md`, `docs/ADOPTING.md`, `--help` | all in the diff | yes; one sentence of `--help` is in N3 |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | |
| L2 A PR claim without a link | no | The local runs say so |
| L3 Reading outside the handed set | listed below | F1's check rests on the pilot's public repo, as the review was asked to do |
| L4 Go that breaks a rule of the Go skill | no | F3 is fixed; no new breach |
| L5 Terraform that breaks a rule of the Terraform skill | no | No Terraform |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important | fail-open | The pilot's declared paths left out files that decide what a deploy ships. | `deploys.yaml` | fixed |
| F2 | important | fail-open | A path that matches nothing, or a second entry for a repo, was accepted. | `records.go:64-83`, `263-268` | fixed |
| F3 | important | other | The `Git` interface beside its only implementation. | `cmd.go:52` | fixed |
| F4 | nice-to-have | fail-open | Malformed or missing records skipped with exit 0. | `records.go` | fixed |
| F5 | nice-to-have | other | A lone pull request number shown as the item. | `records.go:243-249` | fixed |
| F6 | nice-to-have | test-gap | Refusals and guards that no test holds. | mutants, below | open |
| F7 | nice-to-have | docs-code-mismatch | Documents the change made stale. | see above | fixed |
| F8 | nice-to-have | other | The fetch bypassed `internal/netcall`. | `cmd.go:55-58` | fixed |
| N1 | important | fail-open | After a declared path is renamed or removed on `main`, no declaration gives the whole list, and the one the refusal leads to gives a short list with exit 0. | `internal/train/records.go:263-268` | open |
| N2 | nice-to-have | fail-open | A declared file written with a trailing slash passes the path check and matches nothing. | `internal/train/records.go:264-267` | open |
| N3 | nice-to-have | other | Two subject shapes give wrong items. | `internal/train/records.go:239-249`, `cmd.go:29-30` | open |
| N4 | nice-to-have | other | With `log.showSignature` on, signature lines are counted as commits. | `internal/train/records.go:262`, `274-277` | open |
| N5 | nice-to-have | docs-code-mismatch | Two statements in the committed spec don't match the tests. | `docs/work/266/spec.md` | open |

**N1.** The path check looks at `main` only, not at the deployed commit. Reproduced on a fixture, with `[cmd, go.mod]` declared and two commits after the last deploy: one changes `cmd/b.go`, the next renames `cmd` to `command`.

- `[cmd, go.mod]`: exit 3, "deploys.yaml names cmd, which main doesn't have". Correct, and it sends the reader to edit `deploys.yaml`.
- `[command, go.mod]`: exit 0, `merged, not deployed: 1`. Only the rename is listed; the change to `cmd/b.go` is left out.
- `[cmd, command, go.mod]`, the declaration that would list both: exit 3.

A path removed from `main` is the same. With `go.mod` deleted after the deploy, the old declaration is refused, and without `go.mod` in it the list is `0`, exit 0, although the deletion isn't deployed.

It lasts until the next successful deploy, and needs a declared path to be renamed or removed between two deploys; no commit on the pilot is hidden this way today. It is important because it breaks done-when 4 and the refusal itself leads there. It isn't a safety finding: nothing is lost, leaked, destroyed or got around. **Fix:** refuse a path only when both the deployed commit and `main` lack it, so the old and the new name can be declared together until the next deploy; and say so in the refusal.

**N2.** `paths: [cmd/, go.mod/]` with a commit to `go.mod`: `merged, not deployed: 0`, exit 0. With `go.mod` it is listed. The check trims the slash, and the pathspec keeps it, which matches only a folder. A slash after a folder works. Use the trimmed path in both places.

**N3.** Both shapes run on a fixture:

- `fix(run): c (#215, PR 2 of 2) (#217)` and `fix(run): d (#215, #216) (#218)` print "no item", though the subject names one. `--help` says "no item" means the subject names only its pull request. The first shape is on this repo's `main`; none was found on the pilot's.
- `Revert "feat: b (#3) (#4)" (#7)`, GitHub's own subject for a revert, prints `#3 #4`; #4 is a pull request.

The subject is printed in full on the same line, so a reader can see it.

**N4.** With `log.showSignature` set in the user's git config and one signed commit after the deploy, the output is `merged, not deployed: 2`, one of the two being `No sign  no item`. GitHub signs its squash merges, so every commit would be counted this way. It lists too much, never too little. `--no-show-signature` prevents it, and so does refusing a line that doesn't start with a commit id.

**N5.** The spec's test plan says "fourteen refusals"; `TestPendingRefusals` has 21. Its attempt 2 section says F6 got "tests for what no test held"; 15 of F6's mutants still survive.

**F6, what is left.** Run on copies of the package with `go test`; the unchanged package passes. Surviving:

- Refusals: a missing `deploys.yaml` read as "no train" (exit 2 instead of 3); a manifest of another `type`; no `events` value; `finished` before `started`; a window with no `owner`, or no `deadline`.
- Reading rules: names compared without case, in the local config, the environment manifest and the events file; an absolute `events` path; entries of the work root that aren't numbers.
- Git: `GIT_*` variables dropped, `GIT_TERMINAL_PROMPT`, the `+` in the fetch refspec, `:(top,literal)`.
- Not in review 1's list: a manifest of another `project`; a window with no `id`, or no `commit`; the trimmed slash (N2).

## Read scope

| Source | Why read | Relied on (finding or verdict) |
|---|---|---|
| ae-lexs/realtime-messaging-platform at `7da4eba` (public): `scripts/`, `docker/`, `docker-compose.yaml`, `versions.env`, `proto/`, `terraform/`, `k8s/`, history | whether the declared paths cover a deploy; the live run; subject shapes | F1, N3 |
| ae-lexs/ai-software-factory (public): `main`'s history, PR #269's commits | the links, subject shapes | N3 |

## Raise the bar (not blocking)

- The pilot's path list is kept by hand on this side, so a script its deploy starts to call is missed until someone adds it. A check in the pilot's CI could compare the two.
- The fetch still follows tags; `--no-tags` keeps it to `main`.
- A `next_window` already past prints as the next one.

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings: N1 is open
- [x] Every document in the definition of done updated and matching the code
- [ ] Head still green after this commit

## Changelog

| Date | Change |
|---|---|
| 2026-12-26 | Review attempt 2 of PR #269 against #266. |
