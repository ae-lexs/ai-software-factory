---
type: spec
schema_version: 1
work_item: ae-lexs/ai-software-factory#254
created: 2026-12-26
---

# Spec: the eval tasks name rules by ID only, and the Go and Terraform evals run again (factory#254)

The issue body, as it is.

Item 3 of Session A, B38 (Alexis, 2026-12-26). It follows #84 (skill evals), #249 (the Go skill's eval measures what the skill adds) and #80 (the Terraform skill).

## Problem

`skills/go/evals/task.txt` and `skills/terraform/evals/task.txt` list every rule by its ID **and its subject** ("TF-OUT-2 the type of an output", "G-ERR-4 wrapping with %w"). The arm without the skill gets the same task, so it knows what each rule is about and where to look. On #80's cases it catches 29 of 30 without the skill, and on #249's 45 of 51: the difference the eval reports is mostly what the subjects already give away, not what the rule text adds (#80's `docs/work/80/results.md`; #249's `docs/work/249/results.md`, *Limits*).

## Done when

1. Both `task.txt` files list the rules by ID only: one ID a line, never a rule's subject. The sentence that introduces the list says so.
2. `internal/skilleval`'s case tests refuse a `task.txt` whose rule line is anything but an ID, for Go and for Terraform, and still require every rule's ID.
3. Red, then green: the tests fail on today's `task.txt` and pass on the new one.
4. The Go and Terraform evals run again: three runs each, on the agents' model (`claude-opus-5-6`), with and without the skill. The last run of each is recorded in `skill-labels/<name>/result.txt`, so `skill-eval check` passes. Each run is reported with, without and the difference. The earlier numbers are replaced, not averaged in.
5. Nothing else changes: the skills, the cases and the labels are the same as on `main`.

## Decision

| Concern | Decided in | Status |
|---|---|---|
| The task gives no hint: IDs only, never a subject | Alexis, 2026-12-26 (this issue) | decided |
| Three runs each, the agents' model; the earlier numbers are replaced | Alexis, 2026-12-26 (this issue) | decided |

## Scope and class

Only the two `task.txt` files, their tests and the recorded results. The cases' own comments, and what an ID's prefix says (`TF-SEC`, `G-CONC`), are left as they are and named in the results as what can still hint. `threat_class`: `mistakes`. Appetite: half day.

## Changelog

| Date | Change |
|---|---|
| 2026-12-26 | Created from the issue body. |
