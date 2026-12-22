---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#149
created: 2026-12-22
findings:
  - {id: F1, severity: nice-to-have, kind: docs-code-mismatch, status: open}
---

# Work item ae-lexs/ai-software-factory#149: review against the spec

**Diff:** `diff.patch`, main...head `7692f2c3f104063b451a704adfeb4ffc6f2130ad` (the SHA in `checks/gate-7692f2c….log`). **Attempt:** 1. No earlier reviews (`earlier/` is empty).

Paths below are under `head/` unless they name another part of the handed set. I ran no Go tests: this sandbox has no Go toolchain. Test results are the coordinator's gate log.

## Done when

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | 40 rules, each with its source at `010b9b9`; a checked rule is under "Checked by" instead | `skills/go/SKILL.md`: 40 rows with an ID, no ID repeated, 37 in Rules and 3 in Checked by (G-CTX-1, G-CTX-5, G-PKG-3). All 82 citations name `010b9b9`. Seven rows are marked "(quick reference only)", and they are the seven the spec names. I compared the rules with the `## Invariants` sections of chapters 01 to 08 and with chapter 09, and spot-checked the exceptions against the chapter text. `TestTheGoSkillHasTheFortyRules` holds the bold words to the handbook | yes |
| 2 | The citation test refuses each bad fixture; the real skill passes; no change to `.github/workflows/` or `Makefile` | `internal/skillcheck/skillcheck_test.go`, `TestCheckRefuses`: "a rule with no source", "a source at another commit", "a duplicate ID" (also across the tables), "a linter that isn't enabled", "a heading the chapter lacks", each matched on its own message. `TestTheGoSkill` reads the real skill, the real `.golangci.yml` and the vendored chapters. Gate log line 1815: `ok … internal/skillcheck`. Neither `.github/workflows/` nor `Makefile` is in `diff.patch`; `make go-test` runs `go test -race ./...` | yes |
| 3 | `[go]` reads back as `go`; unknown, empty and malformed values refused, each with its own message and row | `scripts/tests/repo-standards.test.sh`, the A1 rows; gate log lines 1398 to 1426, all PASS. Messages: `no skill "nope"`, `skills is empty`, `skills is malformed`. The three real repos read back too (lines 1438 to 1440) | yes |
| 4 | The key is decoded by the Go binary; no new parsing in shell | `internal/skills/skills.go` `Read`, through `internal/yamlio`; `cmd/factory/main.go`, case `skills`. `scripts/repo-standards.sh` `read_skills` calls the binary and prints its output. The `block()` parser is unchanged; only `KEYS` gains the name | yes |
| 5 | Review lens L4 | `standards/review-lenses.md`, "L4": points to the skill's review process and gives the severity mapping; L1 to L3 unchanged | yes |
| D | Documents | `skills/README.md` (`go` and `repo-standards`), `stages/execute.md` and `stages/review.md` (Skills), `templates/compiled-prompt.md` (v0.13), `docs/design/STANDARDS.md` §4.1, `docs/ADOPTING.md` §3, `CONTRIBUTING.md` §5: all changed, and they match the code. §4.3 and §4.4 of `STANDARDS.md` were not named by the spec: F1 | yes |
| 7 | `tooling.factory.version` bumped | `factory.yaml`: 0.24.1 to 0.25.0; gate log: `built bin/factory 0.25.0` | yes |

## Red first

| Red commit | Failing output | Before the change? |
|---|---|---|
| `293fe4a` | Quoted in `pr-body.md`: `repo-standards: 46 passed, 44 failed`; `TestTheGoSkill` fails on the missing `SKILL.md`; `internal/skills` doesn't build | Stated by the body, not confirmed here: the handed set has no git history |

The quoted output agrees with the head. 46 + 44 is the 90 cases the gate log passes (line 1448), and `skillcheck_test.go:305` and `skills_test.go:50` are the lines that would fail without the skill and the reader. The body also says the bad-fixture cases were already green in the red commit, because the check lives in the test file. That is a fair account: the red part is the real skill.

## Claims in the pull request body

| Claim | Where it holds | Result |
|---|---|---|
| 40 rules, 37 and 3, plus five more checked rows | `skills/go/SKILL.md`: 8 rows under Checked by, 3 with an ID and 5 marked `none` | holds |
| The test also holds the 40 rules to the handbook's words | `TestTheGoSkillHasTheFortyRules` | holds |
| `skills` is in all three repos' blocks | `factory.yaml`, `repos:` | holds |
| The shell prints names only after its own allowlist passes | `scripts/repo-standards.sh`: `read_skills`, `read_block`, then `cat`; the anchor case prints nothing (gate log line 1415) | holds |
| All 40 rules are `invariant`; `guidance` is only for four checked rows | Both tables. Chapter 09 opens "Invariants by Theme" with "rules that must never be violated", so the choice for the seven is sound | holds |
| `skills` is a required key | `KEYS` in `scripts/repo-standards.sh`; the "no skills key refuses every key" row. It follows from the spec's refusal of an empty value and the block's existing rule | holds |
| Known gap: `factory run`'s prompt doesn't list the skills, and the stages say so | `internal/prompt/prompt.go` has no mention of skills; `stages/execute.md` gives the prompt half, `stages/review.md` the "only when the repo holds them" half | holds |
| A row for each refusal, among them no binary and an older binary | `scripts/tests/repo-standards.test.sh`, `nobin` and `oldbin` | holds |
| `make test`, `lint`, `go`, `scan` pass | Gate log: every target exits 0, `gate-check: PASS` | holds |
| `make pin-bump` passes | Not a gate target, so not in the handed checks. The diff shows the version changed | not confirmed by a check here; consistent with the diff |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | No key types in the diff |
| L2 A claim without a link | no | Claims carry a link, `#149`, or the "no link" reason for local runs; `checks/link-check-7692f2c.txt` is clean |
| L3 Reading outside the handed set | no | See Read scope |
| L4 Go that breaks a rule of the Go skill | no | Walked over `internal/skills`, `internal/skillcheck` and `cmd/factory`. The double `%w` in `skills.go` (lines 54, 58, 121) exposes the cause next to the sentinel. It follows the repo's existing pattern (`internal/pin/pin.go:44`, `internal/sessioncheck/sessioncheck.go:215`), and a test relies on the file-read case |

## Findings

| # | Severity | Kind | Finding | Evidence |
|---|---|---|---|---|
| F1 | nice-to-have | docs-code-mismatch | Two later parts of `STANDARDS.md` don't know about this change. §4.3 still proposes a separate `go-review` skill, a role `skills/go` with lens L4 now fills. §4.4 step 1 lists what a new repo's `standards:` block names and leaves out `skills`, so a block written from it alone is refused. Not important: the document's status line calls the rest of §4 a proposal, the refusal's message shows the key, and `docs/ADOPTING.md` §3, the adoption guide, is right | `docs/design/STANDARDS.md` §4.3 (`go-review` row), §4.4 step 1; `scripts/repo-standards.sh` `KEYS` and `how_to_add` |

## Raise the bar (not blocking)

- **Loading inside `factory run`.** Until `internal/prompt` lists the skills, a child gets no pointer to them from its prompt, and the spec's 30-day query (`grep -l 'skills/go' prompt-execute-*.md`) would miss those runs. The body discloses the gap; it needs a follow-up issue before that query is read.
- **G-ERR-4 and `errorlint`.** The rule says to use `%v` unless callers should depend on the cause. `.golangci.yml` enables `errorlint`, whose default, as I know it, flags `%v` on an error in `fmt.Errorf`. I couldn't confirm that from the handed set. If it holds, the row should say what to write in a repo with that linter on.
- **The "Config line" column** in Checked by is not tested: `internal/skillcheck` looks up the check itself, not the config path the row prints.

## Read scope

Only the handed set: `spec.md`, `pr-body.md`, `diff.patch`, `head/`, `checks/`; `earlier/` is empty. No web page, issue, or other branch was read. The `errorlint` note above rests on general knowledge, is marked so, and is not a finding.

## Verdict

**PASS.** No critical or important finding is open. Open: 0 critical, 0 important, 1 nice-to-have (F1).
