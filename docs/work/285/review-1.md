---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#285
created: 2026-12-27
attempt: 1
verdict: fail
safety: []
findings:
  - {id: F1, severity: important, kind: docs-code-mismatch, status: open}
  - {id: F2, severity: important, kind: claim-without-proof, status: open}
  - {id: F3, severity: nice-to-have, kind: other, status: open}
  - {id: F4, severity: nice-to-have, kind: other, status: open}
  - {id: F5, severity: nice-to-have, kind: fail-open, status: open}
  - {id: F6, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: F7, severity: nice-to-have, kind: other, status: open}
---

# Work item 285: review against the ticket

**Spec source:** issue #285, its spec comment. **Diff:** the item's PR, `43e15c6..3f62061`.
**Reviewer:** Claude, fresh context, 2026-12-27; given the spec, the PR body, the diff and the head's tree. **Attempt:** 1

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present | Context, measurements, done-when, scope and tests are there; no separate measurement plan |
| Decision section | The maintainer's brief; one decision (the four suites) is named as his and left out |
| Definition of done | Six items, each naming its artifact; documents are item 6 |

**Grade:** usable as is. "One of these" in item 4 doesn't say whether item 1's variables count (F1).

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| Sandbox and profile | `scripts/claude-sandbox.sh`, `scripts/install-agent-profile.sh`, `profile/settings.json` | yes |
| Preflight | `internal/preflight/`, `factory.yaml` (pin) | yes |
| Notes hook | `hooks/notes-pre-commit` | yes |
| Tests, documents, logs | two suites, three documents, `docs/work/285/` | yes |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `db66414` | `docs/work/285/red-1.log`: 9 failures in `claude-sandbox`, 5 in Go, and the profile's env cases | not checked: the handed set has no history |
| `704c4e3` | `docs/work/285/red-2.log`: the buildx case | not checked, same reason |

## Claims checked against the diff

| Ticket claim | Where it holds | Result |
|---|---|---|
| 1. `api.anthropic.com`, telemetry off, any other variable refused | `scripts/claude-sandbox.sh` (`DOMAINS`), `profile/settings.json`, `scripts/install-agent-profile.sh:82` | holds |
| 2. New write roots; the notes repo's hooks and config denied | `scripts/claude-sandbox.sh` (`wanted`) | holds; see F3, F5 |
| 3. The notes hook works in a folder that isn't writable | `hooks/notes-pre-commit:34` | holds on the main path; see F4 |
| 4. `check.sandbox` names what is missing | `status-now` | holds for hosts and roots, not for the variables (F1) |
| 5. `preflight` needs `check.sandbox=ok` in an agent session | `internal/preflight/preflight.go:165` | holds |
| 6. Documents | three files | one sentence is wrong (F1) |

Check 5 was run through the real binary, in a temporary clone at `3f62061`, with a stub `gh` and a temporary home. Sandbox off, `{}` as settings, and no `api.anthropic.com` each gave exit 3 with the reason. With the sandbox off, `CLAUDE_SETTINGS_FILE` pointing at a good file still gave exit 3. The personal folder is ready without a sandbox, as the spec says.

Suites run on the head: `claude-sandbox` 238 passed, `agent-profile` 313 passed, `preflight` 28 passed, 0 failed. The Go tests were read, not run.

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | Host, telemetry | above | yes |
| 2 | Write scope | above | yes |
| 3 | Notes hook | above | yes |
| 4 | Status warns by name | F1 | partly |
| 5 | Preflight | above | yes |
| D | `docs/ADOPTING.md`, `standards/hooks-and-checks.md`, `skills/factory-run/SKILL.md` | all updated; `docs/ADOPTING.md:220` contradicts the code | no (F1) |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types in the diff |
| L2 A PR claim without a link to its source | yes | PR body, *Verification* (F2) |
| L3 Reading outside the handed set | yes, not relied on for a finding | *Read scope* |
| L4 Go that breaks a rule of the Go skill | no | `internal/preflight/` |
| L5 Terraform | no | no Terraform |
| K1-K5 | K1, in F5 | `scripts/claude-sandbox.sh` (`wanted`) |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important | docs-code-mismatch | `docs/ADOPTING.md:220` says that after a change to `profile/settings.json`, `preflight` is not ready until the install is run again, and names what is missing. Neither `status` nor `preflight` compares the settings with that file. A profile without the two telemetry variables this PR adds is ready. | Settings from `render`, with `.env` null: `check.sandbox=ok`, then `preflight: ready`, exit 0. No script but the installer names `DISABLE_TELEMETRY`. | open: check the variables in `status` or `preflight`, or correct the sentence (limit it to the sandbox's rules and roots) |
| F2 | important | claim-without-proof | The PR body says a list of live checks ran "on `3f62061`", with no link. The committed log can't show it: it is part of that commit. Its section 7 is headed "before the buildx rule", and there the image build fails; section 8 has only the builds. The **Tests** line has no link either. | PR body, *Verification*, "Live, on `3f62061`" and "Tests"; `docs/work/285/live.log:174-191` | open: link that run's output and the checks, or say which commit and settings each run used. The PR body alone can fix it |
| F3 | nice-to-have | other | Denying `.git/hooks` and `.git/config` doesn't stop a redirect. A `.git/commondir` file, which the new rule lets a command write, makes git take its config and hooks from another folder. It has to be crafted, so it is outside the item's threat class. | Under `sandbox-exec` with only those two paths denied, writing `.git/commondir` gave rc 0; the next `git commit`, outside it, ran the other folder's `pre-commit` | open: also deny `.git/commondir` |
| F4 | nice-to-have | other | The hook's own here-string runs before the new `cd`. With a staged file that has unstaged changes, the commit is still refused, but the file names are lost. | `hooks/notes-pre-commit:27`; with the repo and the shared temp folders not writable: "line 27: cannot create temp file for here document", rc 1, no file named | open: use `printf` and a pipe there |
| F5 | nice-to-have | fail-open | When the notes repo's `.git` is a file (a linked worktree), or `FACTORY_NOTES_REPO` is a subfolder of the repo, no `.git` rule is added and nothing says so. Status is ok while a notes commit can't work. `scripts/notes-hook.sh` supports both through `git rev-parse`. | `scripts/claude-sandbox.sh`, `-d "${FACTORY_NOTES_REPO}/.git"`; with a linked worktree, `render` had no `.git` root and `status` printed `check.sandbox=ok`. The subfolder case is from reading | open: warn or refuse when it is set and has no `.git` folder |
| F6 | nice-to-have | docs-code-mismatch | The costs of the host and of telemetry are stated; the cost of the `.git` rule isn't. A sandboxed command can now delete the notes' history, commits not pushed included, which the sandbox refused before. The rule itself is needed for commits. | PR body, rule table; `standards/hooks-and-checks.md:107` | open: state it |
| F7 | nice-to-have | other | The committed live log keeps raw local temp paths that its other lines replace with placeholders. No private name was seen in them. | `docs/work/285/live.log:60-62`, `141-143`, `150`, `152`, `153` | open: replace them |

No critical finding, and no safety finding in the item's threat class.

## Read scope

| Source | Why read | Relied on (finding or verdict) |
|---|---|---|
| A temporary clone of the factory repo, `main` set to `3f62061` | `preflight` needs the commit its binary was built from, and `head/` has no `.git` | Only for running `preflight` on the reviewed commit; its result supports F1, whose `status` half needs only the handed set |

## Raise the bar (not blocking)

- `status` stays ok when `allowWrite` holds a root the config doesn't name, unless it is the home folder or a parent of it. That is so on the base too; now that `preflight` relies on `status`, naming extra roots would be worth it.

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings
- [ ] Every document in the definition of done updated and matching the code
- [ ] Head still green after this commit

## Changelog

| Date | Change |
|---|---|
| 2026-12-27 | Review attempt 1 of the PR against #285. |
