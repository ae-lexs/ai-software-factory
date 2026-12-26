---
type: spec
schema_version: 1
work_item: ae-lexs/ai-software-factory#259
created: 2026-12-26
---

# Spec: main's Go code after #257 gets its own pin (factory#259)

The issue body, as it is.

## Problem

`main` has two different builds with the same pin. #258 (`0127bd2`) took 0.35.7, and #257, which had bumped to 0.35.7 before that, merged after it as `f8c0067` with the pin unchanged. `f8c0067` changes Go code (`internal/mergeeligible`, `internal/iteration`).

The pin exists so that a clone that pulls new Go code refuses its old binary until `make install` runs (ADR-001 D5). Here it doesn't: a binary built from `0127bd2` also says 0.35.7, so a clone at `f8c0067` accepts it, and `merge-eligible` then counts review rounds the old way, without #256.

The `pin-bump` check passed on #257 because it ran before #258 merged. It runs on pull requests only, not on `main`.

## Done when

1. `tooling.factory.version` in `factory.yaml` is 0.35.8: used by no earlier commit on `main`, and higher than #258's 0.35.7.
2. Red, then green, with real binaries: a binary built from `0127bd2` is accepted by a clone at `f8c0067`, and refused by a clone with the new pin, naming `make install`.
3. Nothing else changes.

## Decision

| Concern | Decided in | Status |
|---|---|---|
| A colliding pin is fixed in a small pull request, with the normal gate | Alexis, 2026-12-26 (this issue) | decided |

## Scope and class

Only the pin. That `pin-bump` doesn't run again when `main` moves is not part of this. `threat_class`: `mistakes`. Appetite: half day. Documents: none.

## Changelog

| Date | Change |
|---|---|
| 2026-12-26 | Created from the issue. |
