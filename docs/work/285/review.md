---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#285
created: 2026-12-27
attempt: 2
verdict: fail
safety: []
findings:
  - {id: F1, severity: important, kind: docs-code-mismatch, status: fixed}
  - {id: F2, severity: important, kind: claim-without-proof, status: fixed}
  - {id: F3, severity: nice-to-have, kind: other, status: fixed}
  - {id: F4, severity: nice-to-have, kind: other, status: fixed}
  - {id: F5, severity: nice-to-have, kind: fail-open, status: fixed}
  - {id: F6, severity: nice-to-have, kind: docs-code-mismatch, status: fixed}
  - {id: F7, severity: nice-to-have, kind: other, status: fixed}
  - {id: N1, severity: important, kind: docs-code-mismatch, status: open}
  - {id: N2, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: N3, severity: nice-to-have, kind: other, status: open}
  - {id: N4, severity: nice-to-have, kind: claim-without-proof, status: open}
---

# Work item 285: review against the ticket

**Spec source:** issue #285, its spec comment. **Diff:** the item's PR, `43e15c6..0ce9f40`.
**Reviewer:** Claude, fresh context, 2026-12-27; given the spec, the PR body, the diff, review 1 and the head's tree. **Attempt:** 2

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present | Context, measurements, done-when, scope and tests are there; no separate measurement plan |
| Decision section | The maintainer's brief; the four suites are named as his decision and left out |
| Definition of done | Six items, each naming its artifact; documents are item 6 |

**Grade:** usable as is.

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| Sandbox and profile | `scripts/claude-sandbox.sh`, `scripts/install-agent-profile.sh`, `profile/settings.json` | yes |
| Preflight | `internal/preflight/`, `factory.yaml` (pin) | yes |
| Notes hook | `hooks/notes-pre-commit` | yes |
| Tests, documents, logs | two shell suites, three documents, `docs/work/285/` | yes |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `db66414` | `docs/work/285/red-1.log`: 9 failures in `claude-sandbox`, 5 Go cases, the profile's env cases | yes, by the handed commit list (`3f62061` comes later) |
| `704c4e3` | `docs/work/285/red-2.log`: the buildx case | yes, same list |
| `1806de9` | `docs/work/285/red-3.log`: 14 cases | yes, before `754e719` |

## The findings of review 1

| # | Really fixed? | Evidence |
|---|---|---|
| F1 | yes | On rendered settings, `del(.env)` gives `check.sandbox=WARN env lacks DISABLE_TELEMETRY=1, DISABLE_ERROR_REPORTING=1`; a number in place of `"1"` warns too. The sentence was rewritten; a smaller error in the new one is N1 |
| F2 | yes | The PR body names `754e719` for both runs and links `docs/work/285/green-2.log` and `live-2.log`, which show what it lists |
| F3 | yes | `.git/commondir` is in `denyWrite`. Under `sandbox-exec` with the rendered `.git` rules, writing it gave "Operation not permitted", rc 1 |
| F4 | yes | `hooks/notes-pre-commit:27` uses `printf` and a pipe; the suite and `live-2.log` show the file named |
| F5 | yes | A plain folder, a missing one, a linked worktree and a subfolder each give a refusal or a WARN that names `FACTORY_NOTES_REPO`. Side effect: N3 |
| F6 | yes | Stated in the PR body's table and in `standards/hooks-and-checks.md:107` |
| F7 | yes | No home, temp or clone path left in the committed logs (searched) |

## Claims checked against the diff

| Ticket claim | Where it holds | Result |
|---|---|---|
| 1. `api.anthropic.com`, telemetry off, any other variable refused | `scripts/claude-sandbox.sh` (`DOMAINS`, `ENV_OFF`), `scripts/install-agent-profile.sh` (`$base[0].env`) | holds |
| 2. New write roots; the notes repo's hooks and config denied | `scripts/claude-sandbox.sh` (`wanted`) | holds; the rendered roots are the listed ones and no more |
| 3. The notes hook works in a folder that isn't writable | `hooks/notes-pre-commit` | holds: with the repo's top and the shared temp folder not writable, a commit of an invalid artifact reached the real validator, which named both violations and refused it |
| 4. `check.sandbox` names what is missing | `status-now` | holds for every rule this item adds |
| 5. `preflight` needs `check.sandbox=ok` in an agent session | `internal/preflight/preflight.go:165` | holds, from reading the code and its tests; unchanged since review 1, which ran it |
| 6. Documents | three files | one sentence is wrong (N1) |

No check is weaker than on the base: `status` keeps each earlier condition and adds two. The pull request opens nothing for a session on the personal folder.

Suites run on the head: `claude-sandbox` 251 passed, `preflight` 28 passed, 0 failed. `agent-profile` and the Go tests were read, not run.

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | Host, telemetry | above | yes |
| 2 | Write scope | above | yes |
| 3 | Notes hook | above | yes |
| 4 | Status warns by name | above | yes |
| 5 | Preflight | above | yes |
| D | `docs/ADOPTING.md`, `standards/hooks-and-checks.md`, `skills/factory-run/SKILL.md` | all updated; `docs/ADOPTING.md:220` has one wrong case | no (N1) |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types in the diff |
| L2 A PR claim without a link to its source | no | the claims are in the linked logs |
| L3 Reading outside the handed set | no | *Read scope* |
| L4 Go that breaks a rule of the Go skill | no | `internal/preflight/` |
| L5 Terraform | no | no Terraform |
| K1-K5 | no | a status that fails, prints nothing or prints more than ok is not ready |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| N1 | important | docs-code-mismatch | `docs/ADOPTING.md:220` says `preflight` is not ready in `claude-agent` when "a rule of the sandbox" is missing, and names it. One rule isn't checked: `excludedCommands: ["docker *"]`. `status` only refuses entries beyond it. The gap in `status` is on the base too; the sentence is new. Important only because `stages/review.md` makes a named document that contradicts the code important; the effect is small, and it opens nothing. | Rendered settings with `del(.sandbox.excludedCommands)`: `check.sandbox=ok`, which is all `preflight` asks of the sandbox | open: warn when `docker *` is missing, or name the exception in the sentence |
| N2 | nice-to-have | docs-code-mismatch | Comments and help that the change left behind: the header of `scripts/claude-sandbox.sh` lists the settings it writes without `env`, the denied paths without `.git/commondir`, and the refusals without a notes repo that has no `.git` or a wrong-typed `env`. The header of `scripts/install-agent-profile.sh` lists its refusals without the `env` rule. `docs/ADOPTING.md:189` and `internal/config/config.go:316` still describe `FACTORY_NOTES_REPO` as only for the notes hook, though it now also sets the write scope. | those lines; the code at `scripts/claude-sandbox.sh:154-156` | open |
| N3 | nice-to-have | other | With `FACTORY_NOTES_REPO` set to a linked worktree, a subfolder or a plain folder, the whole sandbox install is now refused, where the base installed it. It fails closed, and the PR body says so. But the advice, to point it at the main checkout, also moves what the deletion guard and the reviewer's sandbox protect, since they read the same key. | `check.sandbox=WARN FACTORY_NOTES_REPO (...) has no .git folder`; `internal/deleteguard/deleteguard.go:194`, `internal/runattempt/runattempt.go:1857` | open: say so in the document, or install without the `.git` rule and warn |
| N4 | nice-to-have | claim-without-proof | `docs/ADOPTING.md`, *Child sessions*, states as fact that a child signs in with the agent profile's own Keychain entry. The PR body says that wasn't run: the runs used the personal entry. | PR body, *Not run here*; `docs/work/285/live-2.log:3` | open: mark it as not yet checked until the install's live check |

No critical finding, and no safety finding in the item's threat class.

## Read scope

Only the handed set. The factory clone was asked whether it holds `0ce9f40` and `43e15c6` (both there); nothing rests on it.

Not done: one batch of commands was refused by the deletion guard and dropped, not rephrased. It held a run of the real `preflight` against altered settings, a commit of a valid artifact under `sandbox-exec`, and a direct probe of the guard on the notes repo's `.git`. For these the review rests on the code, on `docs/work/285/live-2.log`, and on the guard's suite, which denies a delete in the notes repo outside its work roots.

## Raise the bar (not blocking)

- `preflight` can say ready while a session's sandbox is off. `status` reads only the profile's `settings.json`, not a project's settings files or `--settings` on the command line, which Claude Code puts above it. This is from reading; it wasn't run. The spec defines the check as `status`, so it holds as written. A probe from inside the session, such as a write that must be refused, would close it.
- `status` stays ok with an extra root (the whole notes repo was tried), an extra host, or an extra variable such as `ANTHROPIC_BASE_URL` in the installed settings. The same was so on the base.
- When `FACTORY_NOTES_REPO` goes through a link, the denied paths are written with the link unresolved. `.git/commondir` doesn't exist, so whether the sandbox resolves that path wasn't checked. Writing the physical path would settle it.

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings
- [ ] Every document in the definition of done updated and matching the code
- [ ] Head still green after this commit

## Changelog

| Date | Change |
|---|---|
| 2026-12-27 | Review attempt 2 of the PR against #285. |
