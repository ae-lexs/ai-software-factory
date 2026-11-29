# Standard: hooks and checks are never disabled

**Rule.** No agent disables a git hook or a factory check, in any copy of a repo: the working clone, a worktree, or a throwaway repo made only to test something. That covers `git config core.hooksPath /dev/null` (or any path other than `.githooks`), `git commit --no-verify`, skip variables, and replacing a check script with a stub. Disabling a check in a copy teaches the agent's run that the check is optional, and a copy can be pushed by mistake.

**To test a hook or a check, use a fixture.** Build the case the check should catch, run the real check on it, and assert the result. `scripts/tests/` does this for the ADR amendment check and the session check: each case is a throwaway repo or file with the hooks left on.

**When a hook blocks a legitimate test,** stop and report it with `needs-human-approval`. Alexis decides whether the hook or the test changes.

**Where it came from.** A correction (pilot phase 9, 2026-11-29): an agent set `core.hooksPath=/dev/null` in a throwaway worktree to test the gitleaks fix. The permission classifier denied it, and the rerun kept the hooks on.

**Why it's a rule, not a check.** Disabling happens in the agent's own local git config, often in a throwaway copy that no factory check runs on, so a check can't see it. The rule sits in the execute contract ([`stages/execute.md`](../stages/execute.md), limit 5) and the review rubric.

**The server-side backstop.** The local hook is a convenience. CI's gitleaks job ([`.github/workflows/gitleaks.yaml`](../.github/workflows/gitleaks.yaml)) scans the full history, merge commits included (`-m`), on every pull request and every push to `main`. The stricter count guard (fail when fewer commits are scanned than history holds) is in `scripts/gitleaks-scan.sh history` (`make scan`), not yet in the CI job. Whatever a disabled local hook let through is caught there before or right after it reaches `main`. In a repo where `main` takes direct pushes (this one), the scan runs after the push, so a leak found there means rotating the secret, not just fixing the commit.

## References

- Git. *githooks*, `core.hooksPath`. https://git-scm.com/docs/githooks
- Git. *git-commit*, `--no-verify`. https://git-scm.com/docs/git-commit
- gitleaks. https://github.com/gitleaks/gitleaks
- GitHub Docs. *About secret scanning*. https://docs.github.com/en/code-security/secret-scanning/introduction/about-secret-scanning

## Changelog

| Date | Change |
|---|---|
| 2026-11-29 | v0.1. Created from the phase 9 correction: the rule, fixture testing, and CI as the server-side backstop. |
