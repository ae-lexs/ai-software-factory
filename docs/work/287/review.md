---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#287
created: 2026-12-28
attempt: 1
verdict: pass
safety: []
findings:
  - {id: F1, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: F2, severity: nice-to-have, kind: docs-code-mismatch, status: open}
---

# Work item 287: review against the ticket

**Spec source:** issue #287. **Diff:** `main...6325b97`, pull request not open yet.
**Reviewer:** Claude, fresh context, 2026-12-28, given the spec, the PR body, the diff, the commit list and the head's tree. **Attempt:** 1

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present | Problem, measurements, decision, done-when, out of scope, threat class and live check are there. There is no separate test plan or measurement plan; done-when 4 and the live check stand in for them |
| Decision section | Both concerns cited; nothing left for a person to decide |
| Definition of done | Five checkable items; item 5 names the documents |

**Grade:** usable with the gap above.

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| Code and test | `internal/preflight/preflight.go`, `internal/preflight/preflight_test.go` | yes |
| Documents | `docs/ADOPTING.md`, `standards/hooks-and-checks.md` | yes |
| Pin | `factory.yaml` (0.41.0 to 0.41.1) | yes, the binary changes |
| Logs | `docs/work/287/` (4 files) | yes |

No prediction was handed over; the set is judged against the issue.

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `68ed448` | `docs/work/287/red-1.log`: 13 cases fail, the two accepted values among them | yes, `7306b52` follows it |

## Claims checked against the diff

| Claim | Where it holds | Result |
|---|---|---|
| One exact value and its `/private` form pass, only with `SANDBOX_RUNTIME=1` | `internal/preflight/preflight.go` (`checkTmpdir`) | holds |
| Each refusal says which of the two it is | same function, two messages; `docs/work/287/live-1.log` | holds |
| A profile's own `env.CLAUDE_CODE_TMPDIR`, the sandbox's status and the personal folder are handled as before | `checkProfile`, `checkSandbox`, `configDir`: outside the changed lines | holds |
| The refusals held on `main`; their cases fail in the red run for the new reason only | `docs/work/287/red-1.log`: exit 3 in all of them | holds |
| Four mutants are caught | `docs/work/287/mutants-1.log`; repeated in this review, the same 4, 5, 1 and 1 cases fail | holds |
| Live: ready in a sandboxed session where `main` isn't; not ready with a moved folder or no sandbox | `docs/work/287/live-1.log` | holds |
| The tests pass | `docs/work/287/green-1.log`; the package also passes here, as root and as another uid | holds |

Against `main`: the only newly accepted input is the one the issue asks for. A fifth mutant, which cleans the path before comparing, is caught by the trailing-slash case.

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | Accepts the exact folder or its `/private` form, own uid, sandboxed | `checkTmpdir`; two cases of `TestConfigDir`; live run | yes |
| 2 | Refuses any other value | five sandboxed cases and one unsandboxed; live run | yes |
| 3 | Refuses any value when not sandboxed | four cases; live run | yes |
| 4 | A test for each, the first red before the fix | `docs/work/287/red-1.log` | yes |
| D | Documents: `docs/ADOPTING.md`, `standards/hooks-and-checks.md`, `preflight`'s help | all in the diff; the help matches the code; F1 and F2 on the other two | yes |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types |
| L2 A PR claim without a link | no | results link their logs, which are in the tree; the rest describes the diff itself |
| L3 Reading outside the handed set | no | see Read scope |
| L4 Go that breaks a rule of the Go skill | no | `go vet` and `gofmt` clean on the package |
| L5 Terraform | no | no Terraform |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | nice-to-have | docs-code-mismatch | §9 says that only the exact value `/tmp/claude-<uid>` passes. The code also accepts its `/private` form, as the help and the standard say | `docs/ADOPTING.md` §9; `checkTmpdir` | open |
| F2 | nice-to-have | docs-code-mismatch | "The value tells the two apart" is too strong, in two places. By the measured rule, a launcher that sets `/tmp` gives a sandboxed command the same `/tmp/claude-<uid>`, which `preflight` accepts. No harm: it is the same folder | `standards/hooks-and-checks.md`, the new paragraph and its second table row; the comment on `checkTmpdir` ("gives another value there") | open |

No critical or important findings.

## Read scope

Only the handed set.

## Raise the bar (not blocking)

- `scripts/install-agent-profile.sh` still says "an agent session never has it" when it refuses the variable. The refusal is out of scope here, but its reason is no longer true.
- The live log has no run for the table's row "not sandboxed, the launcher set nothing"; only the issue records that measurement.

## Gate

- [ ] `review.md` committed on the PR head
- [x] No open critical or important findings
- [x] Every document in the definition of done updated and matching the code (F1 and F2 are wording)
- [ ] Head still green after this commit: not checked here, the pull request isn't open yet

The public-artifact check is clean on the PR body and the four logs with its built-in patterns only; the private names were not available here. No ADR is in the diff.

## Changelog

| Date | Change |
|---|---|
| 2026-12-28 | Review attempt 1 against #287. |
