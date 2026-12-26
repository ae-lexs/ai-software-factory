---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#266
created: 2026-12-26
attempt: 1
verdict: fail
safety: []
findings:
  - {id: F1, severity: important, kind: fail-open, status: open}
  - {id: F2, severity: important, kind: fail-open, status: open}
  - {id: F3, severity: important, kind: other, status: open}
  - {id: F4, severity: nice-to-have, kind: fail-open, status: open}
  - {id: F5, severity: nice-to-have, kind: other, status: open}
  - {id: F6, severity: nice-to-have, kind: test-gap, status: open}
  - {id: F7, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: F8, severity: nice-to-have, kind: other, status: open}
---

# Work item 266: review against the ticket

**Spec source:** issue #266. **Diff:** PR #269, `main...4fb97d3dc6871dbcaa1fe010b8928c7d9dea8982`.
**Reviewer:** fresh-context reviewer, 2026-12-26, the handed set plus the sources under Read scope. **Attempt:** 1

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present | Problem, done when, decisions, scope and class are there. No separate test or measurement plan; done-when 6 covers the tests |
| Decision section: every concern cited or answered; no needs-human-approval left | Yes: #24 D3 to D6, and the threat class (`mistakes`) |
| Definition of done: items name artifacts; documents listed | Yes: seven items, documents in item 7. Items aren't tagged pre-merge or later |

**Grade:** usable as is. "The paths a deploy takes its code from" doesn't say how the pilot's paths were derived, which is where F1 comes from.

## Diff stat

| Area | Files | Inside the ticket's scope? |
|---|---|---|
| The command | `internal/train/`, `cmd/factory/main.go`, `scripts/train.sh`, `deploys.yaml` | yes |
| Artifact types and the key | `schemas/`, `templates/`, `scripts/factory-new.sh`, `scripts/tests/artifact-check.test.sh` | yes |
| Documents, pin, evidence | `standards/artifacts.md`, `stages/spec.md`, `stages/verify.md`, `docs/ADOPTING.md`, `factory.yaml`, `docs/work/266/` | yes |

21 files. No context packet was handed over, so there is no file prediction to compare with.

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `42c5b5b` | `docs/work/266/red-1.log`: `internal/train` doesn't build, 5 `artifact-check` cases fail | yes: it holds only the tests and the log |

## Claims checked against the diff

| Claim | Where it holds | Result |
|---|---|---|
| Lists commits by path, owed checks, open and next window | `internal/train/cmd.go` (`pending`) | holds for the declared paths (F1) |
| It never passes a part off as the whole | `internal/train/records.go` | the cases the PR body names hold, each by a test; F1, F2 and F4 are cases where it does |
| The list starts at the last successful deploy, by finish time | `LastSuccess`, `TestPendingStartsAtTheLastSuccess` | holds; F4 (c) for a mistyped row |
| Writes nothing but the fetch | `NotDeployed` | holds: work tree clean after a run. The fetch moves `origin/main` and brings new tags |
| New schemas accept the templates and refuse bad files | `schemas/environment.schema.yaml`, `schemas/baseline.schema.yaml` | holds: 5 valid files accepted, 22 bad ones refused, both unfilled templates among them |
| `live_check` is `owed` or `done`, set by `manifest.sh set` | `schemas/manifest.schema.yaml` | holds: `owed` and `done` are written, `null` is refused and restored |
| Nothing existing gets weaker | `schemas/manifest.schema.yaml`, `scripts/factory-new.sh`, `cmd/factory/main.go` | holds: one optional key, one clearer refusal, one new subcommand |
| A repo with no entry exits 2 and says so | `ReadDeclared`, `TestUsageAndConfig` | holds |
| Pin 0.36.0, and a different pin refuses | `factory.yaml`, `cmd/factory/main.go` | holds: exit 3 when run with another pin (untested, F6) |
| 20 behaviours removed, a test fails each time | `docs/work/266/red-1.log` lists 20 | the list is there; not re-run one by one. 23 other mutants survive (F6) |
| Live run on the pilot: 1 commit, as by hand | `docs/work/266/green-1.log` | the commit holds: `21870ac`, reproduced on the public repo. The owed count rests on private records and wasn't checked |
| Links in the PR body | all 14 | all resolve |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | Two artifact types | schemas, templates, `artifact-check` cases | yes |
| 2 | `deploys.yaml` | the file, `ReadDeclared` | partly: the pilot's paths are incomplete (F1) |
| 3 | `factory train pending` | `internal/train` | yes |
| 4 | Never a short list as if whole | `TestPendingRefusals` | no: F1, F2 |
| 5 | `live_check` | schema, stages | yes |
| 6 | Tests, red then green, live run | `train_test.go`, both logs | yes for the inputs named; F6 for the rest |
| D | Documents: `standards/artifacts.md`, `stages/spec.md`, `stages/verify.md`, `docs/ADOPTING.md`, `--help` | all in the diff, and they match the code | yes; documents not named in the item are F7 |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | |
| L2 A PR claim without a link | no | The two local runs say so and give the reason |
| L3 Reading outside the handed set | listed below | F1 rests on the pilot's public repo |
| L4 Go that breaks a rule of the Go skill | yes | `internal/train/records.go:217` (F3) |
| L5 Terraform that breaks a rule of the Terraform skill | no | No Terraform |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important | fail-open | The pilot's declared paths leave out files that decide what a deploy ships. | `deploys.yaml:9` | open |
| F2 | important | fail-open | A declaration that covers less than it says is accepted silently: a path that matches nothing, and a second entry for the same repo. | `internal/train/records.go:62-75`, `252-266` | open |
| F3 | important | other | L4, G-TYPE-2: the `Git` interface is declared beside its only implementation, with no recorded departure. | `internal/train/records.go:217`, `internal/train/cmd.go:50` | open |
| F4 | nice-to-have | fail-open | Five malformed or missing records are skipped or printed with exit 0. | `internal/train/records.go`, places below | open |
| F5 | nice-to-have | other | A pull request number is shown as the item when the subject has one number. | `internal/train/records.go:231-240` | open |
| F6 | nice-to-have | test-gap | Refusals and guards that no test holds. | mutants, below | open |
| F7 | nice-to-have | docs-code-mismatch | Documents outside done-when 7 that the change makes stale, and missing changelog rows. | places below | open |
| F8 | nice-to-have | other | The fetch bypasses `internal/netcall`. | `internal/train/cmd.go:55-72` | open |

**F1.** At the pilot's `7da4eba`:

- `versions.env` pins `protoc-gen-go`, `protoc-gen-go-grpc` and `protoc-gen-grpc-gateway`. `docker/toolbox.Dockerfile` installs them from it, `scripts/deploy.sh` runs `scripts/proto-gen.sh` in that toolbox first, and every image is compiled against the stubs it writes. A bump there changes the deployed binaries.
- `scripts/` holds what a deploy runs: `deploy.sh` (which also rewrites the manifests it applies), `proto-gen.sh`, `auth-keys.sh`, `schema.sh`.
- `docker-compose.yaml` defines the toolbox the deploy runs in.

Reproduced on a clone of the pilot: a commit changing `PROTOC_GEN_GO_VERSION` in `versions.env` and another changing `scripts/deploy.sh`, both on `origin/main`. `pending` still printed `merged, not deployed: 1`, neither commit listed, exit 0. No commit since the last recorded deploy is hidden this way today. `versions.env` is the clear omission; naming the four scripts rather than all of `scripts/` avoids listing check-only changes.

**F2.** Both give a short list with exit 0, against done-when 4:

- **A path that matches nothing.** `paths: [cmdd, go.mod]` with a commit under `cmd/`: `merged, not deployed: 0`, exit 0. A typo does it, and so does a folder renamed in the target repo: the rename is listed once, and after the next deploy every later change to it is invisible. A path absent from both the deployed commit and `origin/main` can be named and refused.
- **A second entry for the repo.** The first wins. With `[go.mod]` first and `[cmd]` second, a commit under `cmd/` isn't listed, exit 0. The same happens to a second environment.

**F3.** `Exec` is the only implementation, and the tests use it too, so nothing is decoupled. The skill lists this shape under *Red flags*, and lens L4 makes an unexplained departure from an invariant important. It has no effect on behaviour. Drop the interface, take the runner the repo already has (`preflight.Exec`, which also settles F8), or record the departure.

**F4.** Every instance found, each run on a fixture, all exit 0:

- (a) `live_check:` left blank or `null` counts as nothing owed (`records.go:315`). The schema refuses it, and `manifest.sh set` can't write it, so it takes a hand edit.
- (b) An item folder with no `manifest.md` is skipped without a word (`records.go:284`), as is an item folder that is a symlink (`records.go:279`).
- (c) An events row whose `repo` or `environment` is empty or mistyped (`Dev`) is dropped as another environment's (`records.go:198`), so the list starts at an older deploy. Usually that lists too much; if the dropped row is a rollback, it lists too little. An empty or ill-formed value could refuse the file, as the other columns do.
- (d) A commit with an empty subject that ends the log output is dropped, and the count with it: `TrimSpace` removes the tab that `Cut` needs (`records.go:261-262`). A line that doesn't parse should refuse. A GitHub squash merge always has a subject.
- (e) `next_window: soon`, and an empty string, print as the next window's date (`cmd.go:135-138`).

**F5.** `fix: upgrade otel, x/net and grpc ... (#101)` on the pilot would be listed as item `#101`. That is the pull request; the item is #100, the one that owes the live check. Printing a lone number as a pull request or an unknown would be true.

**F6.** These mutants survive `go test ./internal/train ./cmd/factory`. The three controls run with the same harness (no ancestor check, no fetch, no environment name check) are killed.

- Refusals: an unreadable work root returned as an empty list (prints `live checks owed: 0`, exit 0); a failed `git log` returned as an empty list; a missing `deploys.yaml` read as "no train"; a missing `next_window` key; a manifest of another `type`; no `events` value; `finished` before `started`; a window with no `owner`, or no `deadline`.
- Reading rules: names compared without case (three places); an absolute `events` path; `live_check: null`; an item folder with no manifest; entries that aren't folders, or aren't numbers.
- Git: `GIT_*` variables dropped, `GIT_TERMINAL_PROMPT`, the `+` in the fetch refspec, `:(top,literal)`.
- `cmd/factory`: the pin check, and the refusal without `FACTORY_CLONE`. No test runs `scripts/train.sh` either; by hand it works.

**F7.**

- `templates/manifest.md`: its list of the optional keys the schema admits lacks `live_check`.
- `skills/factory-new/SKILL.md`, *Not through this command*: names `report` and `escalation`, not `environment` and `baseline`, which `scripts/factory-new.sh` now refuses.
- No changelog row in `docs/ADOPTING.md` (which gets one for each §9 change), `stages/spec.md`, `stages/verify.md` or `standards/artifacts.md`.

**F8.** `internal/netcall` is where the Go code runs a git command that talks to a remote: its own process group, stopped whole at the limit, and `FACTORY_NET_TIMEOUT`. `train.Exec` has a limit of its own, which kills only `git` and ignores that variable. A stalled fetch still ends in a refusal.

No critical finding, and no safety finding: nothing here loses data, leaks a secret, destroys anything or gets around a guard.

## Read scope

| Source | Why read | Relied on (finding or verdict) |
|---|---|---|
| ae-lexs/realtime-messaging-platform at `7da4eba` (public): `scripts/deploy.sh`, `scripts/proto-gen.sh`, `docker/`, `versions.env`, `docker-compose.yaml`, history; #100 and #101 | whether the declared paths cover a deploy; the live run | F1, F5 |
| ae-lexs/ai-software-factory#24, #266, PR #269 and commit `42c5b5b` (public) | the decisions, the red commit, the links | no finding |

## Raise the bar (not blocking)

- The fetch follows tags, so a run can add tags to the clone; `--no-tags` keeps it to `main`.
- A `next_window` already past prints as the next one; a word such as "past" would help.

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings: F1, F2 and F3 are open
- [x] Every document in the definition of done updated and matching the code
- [ ] Head still green after this commit

## Changelog

| Date | Change |
|---|---|
| 2026-12-26 | Review attempt 1 of PR #269 against #266. |
