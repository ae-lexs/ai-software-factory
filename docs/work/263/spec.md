---
type: spec
schema_version: 1
work_item: ae-lexs/ai-software-factory#263
created: 2026-12-26
---

# Spec: refuse a binary older than main's last Go change (factory#263)

The issue body, as it is.

## Problem

A clone can run a `bin/factory` that is older than its code, and nothing says so. The only check is the pin: the binary's `tooling.factory.version` against the clone's `factory.yaml` (ADR-001 D5). When two merges carry the same pin, an old binary passes it.

It happened with #257 and #258: both took 0.35.7. A binary built before #257 was accepted by a clone that had it, and it said `merge-eligible: yes` to a pull request with four review rounds and no override line ([red-1.log of #259](https://github.com/ae-lexs/ai-software-factory/blob/8518487/docs/work/259/red-1.log)). So a guard that is fixed on `main` can stay off on a machine that looks up to date.

`pin-bump` didn't catch it. It passed on #257 before #258 merged, and it runs on pull requests only. A merge by hand after `main` moved is never checked again.

## Done when

1. `make install` stamps `bin/factory` with the git commit it was built from, in both build modes. `factory commit` prints it. A build with uncommitted changes under the Go paths, or outside a git work tree, is stamped as such, never as a clean commit.
2. `preflight` and `factory run` refuse to start when `main` has a commit under the Go paths (`cmd/`, `internal/`, `go.mod`, `go.sum`) that the binary's commit doesn't contain. `main` is `origin/main` of the factory clone, after a fetch. The refusal names both commits and says to run `make install`.
3. They also refuse when the check can't be made: no stamp, a stamp that isn't a clean commit, a commit the clone doesn't have, a failed fetch or a failed read.
4. A merge on `main` that changes no Go path doesn't make the binary stale.
5. `pin-bump` also runs on pushes to `main`, comparing the push's old tip with its new one. It is report-only: a collision is an error annotation and a line in the job's summary, and the job doesn't fail. On pull requests it still fails, as today.
6. Red, then green, for each part, plus a live check with real binaries: a stale one with the clone's own pin is refused, and a fresh one passes.
7. ADR-001 D5, `standards/hooks-and-checks.md` and the `--help` texts say so.

## Decision

| Concern | Decided in | Status |
|---|---|---|
| Stamp the commit at build time. `preflight` and `factory run` refuse a binary older than `main`'s last change under the Go paths, naming both commits | Alexis, 2026-12-26 | decided |
| `pin-bump` on pushes to `main`, report-only | Alexis, 2026-12-26 | decided |
| Threat class: guard bypass | Alexis, 2026-12-26 | decided |

## Scope and class

The pin check stays as it is; this is a second check beside it. Not covered: other subcommands keep the pin check only, and a binary built from an unmerged branch that contains `main` passes, because it isn't older. `threat_class`: `mistakes` (the risk is a guard bypassed by an honest mistake). Appetite: 1 day.

## Changelog

| Date | Change |
|---|---|
| 2026-12-26 | Created from the issue. |
