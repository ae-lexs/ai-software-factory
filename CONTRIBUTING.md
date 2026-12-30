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

**Enforced by nothing.** No hook or CI job reads a commit message (#77 D1). A pull request is squash-merged (§3), so `main` gets one commit per PR, whose subject defaults to the PR title (to the commit's own subject when the PR has one commit; repo setting `COMMIT_OR_PR_TITLE`): write the PR title, and a lone commit's subject, in this format too. Branch commits stay on the PR, where the red-then-green order is read (§4).

## 2. Branches

Every change is made on a branch named `{type}/{issue}-{slug}`, for example `fix/55-manifest-sh-quoting-newlines-mirror-at`. Nobody types the name by hand; it comes from `scripts/repo-standards.sh branch-name ae-lexs/ai-software-factory <issue> <type> "<title>"`, which reads the pattern from `factory.yaml`. Every branch starts from up-to-date `main`. Branches are never stacked.

**Enforced by:** the factory, which computes the name. **Nothing checks** a branch named by hand.

## 3. How a change reaches `main` (pull request)

**The factory is no longer direct-push** (Alexis, 2026-12-05, #105). Branch protection on `main` requires a pull request and the four CI checks (`gitleaks`, `test-linux`, `test-macos`, `lint`; the fifth, `go`, once Alexis adds it to the rule, factory#134), and blocks force pushes and deletions. Admin enforcement is off, so Alexis (admin) keeps bypass; a write collaborator, such as the agent account `aelexs-aiagents`, can't push to `main`. `factory.yaml` says `merge: pull-request` for this repo (#123). Because the repo lists `gate` targets, `scripts/manifest.sh advance` still closes execute only on a `gate-check.sh` PASS log for the branch head, as it did under direct-push.

**The notes repo (the vault) is not shared with the agent account** (Alexis, 2026-12-05, #105). An agent session commits work-item notes there locally and doesn't push; Alexis pushes them. The vault's `main` has no server-side protection (the repo is private on a free plan).

1. Work in a worktree on the branch: `git worktree add --no-track -b <branch> <dir> origin/main`, never in the clone's own checkout.
2. Run `scripts/gate-check.sh --out <work-item folder> <head sha>`. It runs the repo's `gate` targets (`install`, `test`, `macos-native`, `lint`, `go`, `scan`; `install` builds `bin/factory`, which the suites need, factory#134) in a clean detached worktree of that SHA, and writes `gate-<sha>.log` ending in `gate-check: PASS <sha>`. It first refuses a branch with a commit that isn't the agent account's (#222). It stays a local check: it is execute's evidence, and the pre-push hook still asks for it before a push to `main`.
3. Commit the log as `docs/work/<issue>/gate-<sha>.log`, push the branch and open a pull request, assigned by name to the `owner` in `factory.yaml` (#301). CI runs its checks on the head. Then run `scripts/macos-native-status.sh ae-lexs/ai-software-factory#<issue> <pr>`, which posts the commit status `macos-native` on the head from that log (#289). Run it again after every push. It accepts a head that adds only the item's review files and logs to the commit the gate ran on; after any other change, run the gate again.
4. Run `gh pr view <pr> --json body -q .body | scripts/pr-body-check.sh -`: each list item, table row and paragraph of the PR body has an evidence link or `(no link: the reason)` (#294). Then review: a fresh context given the spec, the diff and the PR body writes `review.md` (`stages/review.md`). Alexis approves at the review gate, or the agent proceeds under the agent-merge policy where the run allows it (`stages/review.md`, Agent merge; #125).
5. If `main` moved, rebase onto `origin/main`, then run `scripts/gate-check.sh` again on the rebased commit. Re-running `make test` alone is not enough.
6. Alexis merges, or the agent under the agent-merge policy, as a **squash merge** (Alexis, 2026-12-06). The PR body links the red commit and its failing output, and the red commit stays reachable through the PR after the branch is deleted on merge (§4).

**Enforced by:** branch protection on `main` (a pull request and the four checks, for everyone but an admin), and `.githooks/pre-push`, which refuses a push to `main` unless `scripts/lib/gate-log.sh` accepts a PASS log for the exact SHA. The hook is still the gate for an admin push, which bypasses branch protection. Since #222 no PASS log exists for a person's own commits, so a person's change goes through a pull request that they merge on GitHub. **Enforced by:** the repo settings, which allow squash merges only (merge commits and rebase merges are off).

## 4. Red commits

`red_commit: allowed-on-branch`: execute commits the failing test first, then the fix (`stages/execute.md`). The squash merge keeps the red commit off `main`, so `main` is green at every commit. **The proof lives on the PR**: its commit list shows red before green, its body links the red commit with the failing output, and the red commit stays reachable through the PR (GitHub keeps a PR's commits under `refs/pull/<n>/head`), so those links resolve after the merge deletes the branch (Alexis, 2026-12-06).

**Enforced by:** the review stage, which checks that the red commit comes before the first implementation commit. Nothing checks this at push time.

## 5. Checks

Every check is one make target, and each caller in the table below calls its target, never the script behind it (#77 D2). The pre-commit and pre-push hooks and `scripts/gate-check.sh` clear `MAKEFLAGS`, `MFLAGS` and `GNUMAKEFLAGS` before they run make, so a caller's `n` or `i` can't skip a check or hide its failure ([Known failure classes](standards/hooks-and-checks.md#known-failure-classes) K2). CI clears nothing: it runs make in its workflow's environment, which sets none of the three today. **Enforced by:** `scripts/tests/check-entrypoints.test.sh`, which runs each hook against a failing target with `MAKEFLAGS=n` and `=i`, and `scripts/tests/gate-check.test.sh` for `scripts/gate-check.sh`. Nothing checks that a workflow leaves the three unset; review does.

| Make target | Runs | Called by |
|---|---|---|
| `make scan-staged` | `scripts/gitleaks-scan.sh staged`: secrets in the staged changes | `.githooks/pre-commit` |
| `make scan` | `scripts/gitleaks-scan.sh history`: secrets in the full history, which fails if fewer commits were scanned than exist | `scripts/gate-check.sh`; CI job `gitleaks` (`.github/workflows/gitleaks.yaml`) |
| `make test` | `scripts/run-tests.sh`: every suite in `scripts/tests/` | `scripts/gate-check.sh`; `make ci-local` (pre-push, refs other than `main`); CI jobs `test-linux`, `test-macos` |
| `make macos-native` | `scripts/macos-native.sh`: `go test -race -count=1 ./...` on macOS, with the official Go archive of `GO_VERSION`, whose SHA-256 the `Makefile` pins (#289) | `scripts/gate-check.sh`; no CI job, since the operator's Mac runs it |
| `make lint` | ShellCheck v0.11.0 against `.shellcheck-baseline`, then `scripts/mktemp-check.sh`, `scripts/heredoc-check.sh`, `scripts/git-read-check.sh` and `scripts/assignee-check.sh` | `scripts/gate-check.sh`; `make ci-local`; CI job `lint` |
| `make go` | `go build`, `go test -race` and golangci-lint v2.16.0 (`.golangci.yml`) on the Go module, each in a container pinned by digest | `make ci-local`; CI job `go` |
| `make pin-bump` | `scripts/pin-bump-check.sh`: a change to `cmd/`, `internal/`, `go.mod` or `go.sum` between the merge base and the head needs a pin in `factory.yaml` that differs from the base branch's; both pins read by `bin/factory pin` (#167) | CI job `pin-bump`, on pull requests |
| `make pin-bump-report` | `scripts/pin-bump-report.sh`: the same check on a push to `main`, old tip against new; reports a collision, never fails (#263) | CI job `pin-bump`, on pushes to `main` |
| `make install` | builds `bin/factory`, stamped with `factory.yaml`'s `tooling.factory.version` and the git commit, in the pinned `golang` container (`FACTORY_BUILD=host`: the host's Go, version-checked) | every suite that reads the config needs it first; CI jobs `test-linux`, `test-macos` |

**Go.** The factory's core tooling moves to Go one script at a time ([ADR-001](docs/adr/ADR-001.md)); `factory config` is the first, `factory session-check` the second (#102). No Go toolchain is needed on the host: `make install` and `make go` run in containers, pinned in the `Makefile` (`GO_IMAGE`, `GOLANGCI_IMAGE`). The code follows the house Go standards (ADR-001 D6): the Go skill, [`skills/go/SKILL.md`](skills/go/SKILL.md), 40 rules from the Go Senior-Level Handbook, each with its source (#149). A departure is one line at the departure, `// go-skill: <ID>: <reason>`, or the same in the PR body. **Enforced by:** the linters the skill lists under *Checked by*; for the rest, review lens L4. `internal/skillcheck` (in `make go`) keeps the skill's sources, IDs and linters right. `depguard` keeps each parsing library in its one package: the YAML library only in `internal/yamlio`, the shell parser only in `internal/shconfig`, and the shell interpreter nowhere. Bump `tooling.factory.version` in `factory.yaml` with every change to `cmd/`, `internal/`, `go.mod` or `go.sum`, then run `make install`. CI's `pin-bump` job fails a pull request that changes the Go code without a bump (#167, ADR-001 D5, factory#134 Q5). Commit before `make install`: `factory run` and one suite (`run-parked`) refuse a binary built with uncommitted Go changes (#263).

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
| 2026-12-30 | v1.14. §3: a pull request is assigned to the `owner` in `factory.yaml`; §5: `make lint` runs `scripts/assignee-check.sh` (#301). |
| 2026-12-29 | v1.13. §5: `make lint` runs `scripts/git-read-check.sh` (#295). |
| 2026-12-29 | v1.12. §3: the PR body's claims are checked before review (#294). |
| 2026-12-28 | v1.11. §5: `make lint` runs `scripts/heredoc-check.sh` (#290). |
| 2026-12-28 | v1.10. §3, §5: `make macos-native` in the gate, its log committed on the branch, and the status `macos-native` (#289). |
| 2026-12-26 | v1.9. §5: `make pin-bump-report`; the commit in `bin/factory`, and committing before `make install` (#263). |
| 2026-12-22 | v1.8. §3: the gate refuses a commit that isn't the agent account's; what that means for a person's push to `main` (#222). |
| 2026-12-22 | v1.7. §5: the factory's Go rules are the Go skill's; how to record a departure (#149). |
| 2026-12-11 | v1.6. §5: `make pin-bump` and the CI job `pin-bump`; the pin bump is enforced (#167). |
| 2026-12-11 | v1.5. The Go paragraph: `factory session-check` is the second command; the YAML library lives in `internal/yamlio` (ADR-001 D4's named package), which `internal/pin` and `internal/sessioncheck` call (factory#102). |
| 2026-12-10 | v1.4. §5: `make go` and `make install`; the Go paragraph (toolchain in containers, depguard, the pin bump); §3: the `go` check, and the gate targets gain `install` and `go` (factory#134). |
| 2026-12-06 | v1.3. §3: `factory.yaml` says `merge: pull-request`; a repo that lists `gate` targets still closes execute only on a gate-check log (#123). |
| 2026-12-06 | v1.2. §1, §3, §4: pull requests are squash-merged (Alexis, 2026-12-06): the PR title is the commit on `main` (a lone commit's subject for a one-commit PR), and the red-commit proof lives on the PR (its commits, a link in its body; the red commit stays reachable through the PR). §3: review gets the spec, the diff and the PR body; the agent-merge policy (#125). |
| 2026-12-05 | v1.1. §3: `main` moves to the pull-request flow (#105): branch protection requires a PR and the four checks, Alexis keeps bypass, `gate-check.sh` stays a local check, merges don't squash (squash merging is off in the repo settings). Agents commit the vault notes locally and don't push; Alexis pushes them. `factory.yaml` still says `direct-push` until a follow-up. |
| 2026-12-05 | v1.0. Created (#77): commits (the seven types, D4; enforced by nothing, D1), branches, the direct-push flow, red commits, checks as make targets (D2), each caller clearing MAKEFLAGS (K2, review F1), hooks. |
