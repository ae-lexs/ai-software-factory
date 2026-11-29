# Standard: hooks and checks are never disabled

**Rule.** No agent disables a git hook or a factory check, in any copy of a repo: the working clone, a worktree, or a throwaway repo made only to test something. That covers `git config core.hooksPath /dev/null` (or any path other than `.githooks`), `git commit --no-verify`, skip variables, and replacing a check script with a stub. Disabling a check in a copy teaches the agent's run that the check is optional, and a copy can be pushed by mistake.

**To test a hook or a check, use a fixture.** Build the case the check should catch, run the real check on it, and assert the result. `scripts/tests/` does this for the ADR amendment check and the session check: each case is a throwaway repo or file with the hooks left on. A test may stand in for the *tool* a check calls (the gitleaks scan tests put a stub `docker` on `PATH` to replay a log line), because the check itself still runs unchanged. Replacing the check, or the hook that calls it, is what the rule forbids.

**When a hook blocks a legitimate test,** stop and report it with `needs-human-approval`. Alexis decides whether the hook or the test changes.

**Where it came from.** A correction (pilot phase 9, 2026-11-29): an agent set `core.hooksPath=/dev/null` in a throwaway worktree to test the gitleaks fix. The permission classifier denied it, and the rerun kept the hooks on.

**Why it's a rule, not a check.** Disabling happens in the agent's own local git config, often in a throwaway copy that no factory check runs on, so a check can't see it. The rule sits in the execute contract ([`stages/execute.md`](../stages/execute.md), limit 5) and the review rubric.

**The server-side backstop.** The local hook is a convenience. CI's gitleaks job ([`.github/workflows/gitleaks.yaml`](../.github/workflows/gitleaks.yaml)) runs `scripts/gitleaks-scan.sh history`, the same script as `make scan`, on every pull request and every push to `main`. It scans the full history, merge commits included (`-m`), and fails closed: on a gitleaks error, on fewer commits scanned than history holds, and on a shallow clone (where git and gitleaks agree on a truncated history, so the count can't show the gap). Tests: `scripts/tests/gitleaks-scan.test.sh`. Whatever a disabled local hook let through is caught there before or right after it reaches `main`. In a repo where `main` takes direct pushes (this one), the scan runs after the push, so a leak found there means rotating the secret, not just fixing the commit.

**Stale hooks.** The hook runs from the checked-out tree, so a branch cut from an old `main` runs that `main`'s hook. `scripts/hook-check.sh` warns when `main` changed `.githooks/` or `scripts/gitleaks-scan.sh` after the branch forked, or when the hooks are not enabled. The pre-commit hook calls it first and `make hooks` runs it; it warns and never blocks (`--strict` exits 1, for tests). Branches older than the check itself can't warn; CI is their backstop. Tests: `scripts/tests/hook-check.test.sh`.

## Shared scripts

**One source, this repo** (Alexis, 2026-11-29; factory#19). A repo that runs the factory's hooks and checks keeps **copies** of these files, never edited versions:

| File | Used by |
|---|---|
| `.githooks/pre-commit` | the local hook |
| `scripts/gitleaks-scan.sh`, `scripts/hook-check.sh` | the hook, `make` targets, CI |
| `scripts/adr-amendment-check.sh`, `scripts/adr_amendment_check.py` | CI on every pull request |
| `scripts/tests/gitleaks-scan.test.sh`, `scripts/tests/hook-check.test.sh` | the repo's script tests |
| `scripts/shared-drift-check.sh` | CI: the check below |

**The header.** Each copy carries one line naming its source: `# shared-from: ae-lexs/ai-software-factory@<40-hex commit> <path>`, on line 2 after a shebang, otherwise on line 1. With that line removed, the copy is byte-identical to the source at that commit. Sources are written to read correctly in any repo: absolute URLs, no repo-relative paths or targets.

**The check.** `scripts/shared-drift-check.sh` compares every file that carries a header with its source at the pinned commit (fetched from `raw.githubusercontent.com`), and fails on any difference. It fails closed on a header that is malformed, misplaced (above a shebang, or on line 2 without one) or names any repo but this one; on a source it can't fetch; and on a run that finds no header at all. A header quoted further down a document is not a copy. Run it in the consuming repo's CI on every pull request and push to `main`. Tests: `scripts/tests/shared-drift-check.test.sh`.

**To change a shared file,** change it here first, then copy it into the consuming repo with a new header pinning the new commit. Editing a copy in place is what the check catches.

## References

- Git. *githooks*, `core.hooksPath`. https://git-scm.com/docs/githooks
- Git. *git-commit*, `--no-verify`. https://git-scm.com/docs/git-commit
- gitleaks. https://github.com/gitleaks/gitleaks
- GitHub Docs. *About secret scanning*. https://docs.github.com/en/code-security/secret-scanning/introduction/about-secret-scanning

## Changelog

| Date | Change |
|---|---|
| 2026-11-29 | v0.3. Shared scripts: one source here, a header on each copy pinning the source commit, and `shared-drift-check.sh` (factory#19). |
| 2026-11-29 | v0.2. CI runs `gitleaks-scan.sh history`, so the backstop has the count guard, plus a shallow-clone guard; stale-hook check; a test may stub the tool a check calls, never the check. |
| 2026-11-29 | v0.1. Created from the phase 9 correction: the rule, fixture testing, and CI as the server-side backstop. |
