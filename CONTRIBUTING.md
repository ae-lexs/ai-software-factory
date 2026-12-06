# Contributing to ai-software-factory

The factory's own conventions, in one place. Each rule says what enforces it, or says "enforced by nothing" when only the people and agents following it keep it. The factory is a target repo too: its entry in `factory.yaml` (`repos: ae-lexs/ai-software-factory: standards:`) lists this file first in `sources`, and agents read it through `scripts/repo-standards.sh`.

## 1. Commits

Every commit follows [Conventional Commits 1.0.0](https://www.conventionalcommits.org/en/v1.0.0/): `type(scope): subject`.

| Type | Use it for |
|---|---|
| `feat` | A new capability: a script, a check, a stage behaviour |
| `fix` | A defect fixed in what exists |
| `refactor` | A change of structure with no change of behaviour |
| `docs` | Documents only: contracts, standards, designs, READMEs |
| `test` | Tests only, including a red commit (§4) |
| `chore` | Upkeep with no behaviour change: baselines, pins, housekeeping |
| `perf` | A faster or cheaper path with the same behaviour |

These are the same seven types as the realtime-messaging-platform's CONTRIBUTING.md (#77 D4), so one table holds across the factory's repos.

- **Scope:** a factory component, such as `manifest`, `tracker`, `session-check`, `gate`, `guard`, `standards`, `checks`, `tmp` or `factory-run`. There is no fixed list.
- **Subject:** the outcome, not the activity, with the issue number at the end, for example `fix(manifest): set quotes a value holding ': ' (#55)`.
- **Body:** optional. End it with the attribution lines the session gives.

**Enforced by nothing.** No hook or CI job reads a commit message (#77 D1). A pull request is merged without squash (§3), so every branch commit lands on `main` unchanged and a subject is read on `main` as written.

## 2. Branches

Every change is made on a branch named `{type}/{issue}-{slug}`, for example `fix/55-manifest-sh-quoting-newlines-mirror-at`. Nobody types the name by hand; it comes from `scripts/repo-standards.sh branch-name ae-lexs/ai-software-factory <issue> <type> "<title>"`, which reads the pattern from `factory.yaml`. Every branch starts from up-to-date `main`. Branches are never stacked.

**Enforced by:** the factory, which computes the name. **Nothing checks** a branch named by hand.

## 3. How a change reaches `main` (pull request)

**The factory is no longer direct-push** (Alexis, 2026-12-05, #105). Branch protection on `main` requires a pull request and the four CI checks (`gitleaks`, `test-linux`, `test-macos`, `lint`), and blocks force pushes and deletions. Admin enforcement is off, so Alexis (admin) keeps bypass; a write collaborator, such as the agent account `aelexs-aiagents`, can't push to `main`. `factory.yaml` still says `merge: direct-push` for this repo, and the scripts that read it still treat it that way, until a follow-up switches it.

**The notes repo (the vault) is not shared with the agent account** (Alexis, 2026-12-05, #105). An agent session commits work-item notes there locally and doesn't push; Alexis pushes them. The vault's `main` has no server-side protection (the repo is private on a free plan).

1. Work in a worktree on the branch: `git worktree add -b <branch> <dir> origin/main`, never in the clone's own checkout.
2. Run `scripts/gate-check.sh --out <work-item folder> <head sha>`. It runs the repo's `gate` targets (`test`, `test-docker-down`, `lint`, `scan`) in a clean detached worktree of that SHA, and writes `gate-<sha>.log` ending in `gate-check: PASS <sha>`. It stays a local check: it is execute's evidence, and the pre-push hook still asks for it before a push to `main`.
3. Push the branch and open a pull request. CI on its head runs the four required checks.
4. Review: a fresh context given only the spec and the diff writes `review.md` (`stages/review.md`). Alexis approves at the review gate.
5. If `main` moved, rebase onto `origin/main`, then run `scripts/gate-check.sh` again on the rebased commit. Re-running `make test` alone is not enough.
6. Alexis merges, without squash, so the branch's commits (the red commit included, §4) land on `main` as written.

**Enforced by:** branch protection on `main` (a pull request and the four checks, for everyone but an admin), and `.githooks/pre-push`, which refuses a push to `main` unless `scripts/lib/gate-log.sh` accepts a PASS log for the exact SHA. The hook is still the gate for an admin push, which bypasses branch protection. **Enforced by:** the repo settings, which turn squash merging off (merge commits stay on).

## 4. Red commits

`red_commit: allowed-on-branch`: execute commits the failing test first, then the fix (`stages/execute.md`). Because this repo has no squash, the red commit also lands on `main`, between `main`'s last green commit and the fix. `main` is still green at every pushed head, which is what the pre-push hook checks.

**Enforced by:** the review stage, which checks that the red commit comes before the first implementation commit. Nothing checks this at push time.

## 5. Checks

Every check is one make target, and each caller in the table below calls its target, never the script behind it (#77 D2). The pre-commit and pre-push hooks and `scripts/gate-check.sh` clear `MAKEFLAGS`, `MFLAGS` and `GNUMAKEFLAGS` before they run make, so a caller's `n` or `i` can't skip a check or hide its failure ([Known failure classes](standards/hooks-and-checks.md#known-failure-classes) K2). CI clears nothing: it runs make in its workflow's environment, which sets none of the three today. **Enforced by:** `scripts/tests/check-entrypoints.test.sh`, which runs each hook against a failing target with `MAKEFLAGS=n` and `=i`, and `scripts/tests/gate-check.test.sh` for `scripts/gate-check.sh`. Nothing checks that a workflow leaves the three unset; review does.

| Make target | Runs | Called by |
|---|---|---|
| `make scan-staged` | `scripts/gitleaks-scan.sh staged`: secrets in the staged changes | `.githooks/pre-commit` |
| `make scan` | `scripts/gitleaks-scan.sh history`: secrets in the full history, which fails if fewer commits were scanned than exist | `scripts/gate-check.sh`; CI job `gitleaks` (`.github/workflows/gitleaks.yaml`) |
| `make test` | `scripts/run-tests.sh`: every suite in `scripts/tests/` | `scripts/gate-check.sh`; `make ci-local` (pre-push, refs other than `main`); CI jobs `test-linux`, `test-macos` |
| `make test-docker-down` | `scripts/docker-down-tests.sh`: every suite again with a `docker` that always fails first on `PATH` and the `test-macos` job's `FACTORY_EXPECT_SKIPS`, read from `.github/workflows/ci.yaml` (#103) | `scripts/gate-check.sh` |
| `make lint` | ShellCheck v0.11.0 against `.shellcheck-baseline`, then `scripts/mktemp-check.sh` | `scripts/gate-check.sh`; `make ci-local`; CI job `lint` |

`scripts/tests/check-entrypoints.test.sh` fails if the hook or a workflow calls the secrets scanner directly. `.shellcheck-baseline` only shrinks: a new finding is fixed, never added to the baseline.

## 6. Hooks

Run `make hooks` once per clone. It points git at `.githooks/`: pre-commit runs `make scan-staged`, and pre-push is the gate in §3.

**Never disable a hook or a check, in any copy:** no `core.hooksPath` pointing elsewhere, no `--no-verify`, no skip variables, and no stubbed check ([standards/hooks-and-checks.md](standards/hooks-and-checks.md)). To test a hook or a check, run it against a fixture.

**Enforced by:** written rule only (an agent's local git config is out of a check's sight). CI `gitleaks` is the server-side backstop for secrets.

## 7. Where the other standards live

- [standards/](standards/README.md): what each gate checks (artifacts, public artifacts, ADR amendments, review lenses, hooks and checks).
- [docs/design/STANDARDS.md](docs/design/STANDARDS.md): the standards adapter. A target repo's own rules win.
- [stages/](stages/): each stage's contract (inputs, outputs, gate, on fail).
- Pull requests in target repos use that repo's template; this repo's is [templates/pr.md](templates/pr.md).

## References

- Conventional Commits 1.0.0: https://www.conventionalcommits.org/en/v1.0.0/
- gitleaks: https://github.com/gitleaks/gitleaks
- ShellCheck: https://github.com/koalaman/shellcheck
- Git hooks (`core.hooksPath`): https://git-scm.com/docs/githooks

## Changelog

| Date | Change |
|---|---|
| 2026-12-06 | v1.2. §3 and §5: `make test-docker-down` in the gate (#103). |
| 2026-12-05 | v1.1. §3: `main` moves to the pull-request flow (#105): branch protection requires a PR and the four checks, Alexis keeps bypass, `gate-check.sh` stays a local check, merges don't squash (squash merging is off in the repo settings). Agents commit the vault notes locally and don't push; Alexis pushes them. `factory.yaml` still says `direct-push` until a follow-up. |
| 2026-12-05 | v1.0. Created (#77): commits (the seven types, D4; enforced by nothing, D1), branches, the direct-push flow, red commits, checks as make targets (D2), each caller clearing MAKEFLAGS (K2, review F1), hooks. |
