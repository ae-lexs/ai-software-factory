---
type: spec
schema_version: 1
work_item: ae-lexs/ai-software-factory#274
created: 2026-12-27
---

# Spec: how to repair a damaged window file by hand (factory#274)

The issue body, as it is.

## Problem

An open paid window is written in three places: the environment manifest, the window's own copy (`window.yaml`) and, until a deploy is recorded, a note (`deploying.json`). When one is damaged, every `factory train` command refuses, which is right, and nothing is destroyed. But the timer refuses too, so the environment goes on costing, and the docs don't say how to repair the file. For a damaged note, the message names a way out that is refused as well.

#271 tried to solve this with a repair command and was closed without a merge ([decision](https://github.com/ae-lexs/ai-software-factory/issues/271#issuecomment-8122407340)). The repair stays manual, so it needs to be written down.

## Done when

1. `docs/ADOPTING.md` §9 has a short note: where the three files are, how to tell which window is open, how to repair each file, and how to check the result.
2. Each step was tried against `main`'s code.
3. It says when not to repair and to tear down by hand.
4. Documents only: no code, message, check or ADR changes.

## Decision

| Concern | Decided in | Status |
|---|---|---|
| A short manual-repair note in the docs, in place of #272 | the orchestrator, 2026-12-27 ([on #271](https://github.com/ae-lexs/ai-software-factory/issues/271#issuecomment-8122407340)) | decided |

## Scope and class

`docs/ADOPTING.md` and this item's own record. `threat_class`: `mistakes`. Appetite: half day.

## Changelog

| Date | Change |
|---|---|
| 2026-12-27 | Created from the issue. |
