---
type: spec
schema_version: 1
work_item: ae-lexs/ai-software-factory#260
created: 2026-12-26
---

# Spec: #254's results state fault detection and rule naming apart (factory#260)

The issue body, as it is.

## Problem

`docs/work/254/results.md` reports one measure of what the Go and Terraform skills add: a catch is the exact rule ID. The arm without the skill never saw the rules, so the number mixes two things: seeing that a file has a fault, and knowing the fault's ID. The file says so, and says that which part is which "isn't measured". The run logs already hold both.

Four wording findings of #254's review are open in the same file: F1 (an inference stated as a fact), F2 (the cause given for the four Terraform failures fits two of them), F3 ("the cap of eight" isn't explained, and failing is tied to what is measured) and F5 ("nearly all" false flags are on breaking files: true for Go, not for Terraform).

## Done when

1. `docs/work/254/results.md` states two measures for Go and for Terraform, each with the skill, without it, and the difference, from the three complete runs of each:
   - **fault detection:** the file that breaks a rule is flagged, under any rule ID;
   - **rule naming:** it is flagged under the right rule ID (the measure there today).
2. It says what detection can't show: a flag under another ID may be about something else in the file.
3. Both come from the committed logs, with no new model run, and the script and its output are committed, so anyone can check them.
4. F1, F2, F3 and F5 of #254's review are corrected.
5. Nothing else changes: no log, recorded result, skill, case, label or check.

## Decision

| Concern | Decided in | Status |
|---|---|---|
| Score detection apart from naming, from the existing logs, and correct the results on `main` | Alexis, 2026-12-26 (this issue) | decided |

## Scope and class

`docs/work/254` only. `threat_class`: `mistakes`. Appetite: half day. Documents: `docs/work/254/results.md`.

## Changelog

| Date | Change |
|---|---|
| 2026-12-26 | Created from the issue. |
