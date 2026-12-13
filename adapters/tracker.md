# Adapter contract: tracker

A tool-agnostic contract for the ticket tracker. Every stage that touches the tracker goes through these operations, and nothing else. An implementation maps each one onto a tool: [GitHub Issues](github-issues.md) (the first, used by the pilot) and [Jira](jira.md) (a mapping stub).

## Ownership

| Data | Owner | Rule |
|---|---|---|
| Title, body, comments, an answered decision, open or closed | **Tracker** | Read its changes before acting. A tracker edit wins over the manifest's copy |
| **Stage** | **Manifest** (`docs/work/<id>/manifest.md`) | Advance it in the manifest first, then mirror it with `set stage`. A tracker mirror that disagrees is reset from the manifest, and the reset is logged |
| Gate evidence, the stage log | Manifest | Never mirrored in full; a comment may link to it |

This is the one exception to "external systems are the source of truth" ([DESIGN.md §2](../docs/design/DESIGN.md#2-principles)). The stage is the factory's own state, so the factory owns it.

## Preconditions for every write

- **Public boundary.** The text passes [`scripts/public-artifact-check.sh`](../scripts/public-artifact-check.sh) and redaction ([standard](../standards/public-artifacts.md)). A failed check blocks the write.
- **Fresh read.** `read changes` ran in this session, and the tracker had nothing newer than the manifest's `external_updated`, or what it had was taken in first.
- **Read back.** After the write, read the item's last-updated timestamp and store it as the manifest's `external_updated`. Otherwise the factory's own write looks like an outside change on the next read.

## Operations

| Operation | Input | Output | Notes |
|---|---|---|---|
| **create** | repo, title, body (the ticket's public issue shape), initial stage | the item's id and URL | Also mirrors the initial stage (`set stage`). The id becomes the work item's `<id>` |
| **update** | id, title and/or body | the new last-updated timestamp | Replaces the body. A decision Alexis has answered is never deleted by an update; summarize it and link the comment |
| **comment** | id, body | the comment's URL | Comments are append-only. The factory never edits or deletes a human's comment |
| **read changes** | id, `since` (the manifest's `external_updated`) | `updated` (the tracker's last-updated time), the stage mirror's value, state, title, body, and every comment created after `since`, each with author and time | The only read stages need. If `updated` ≤ `since`, nothing changed |
| **set stage** | id, stage (one of `factory.yaml` `stages`, or `done`) | the mirror's value after the write | Idempotent. Never closes the item, `done` included (Alexis, 2026-11-29, #26) |
| **close** | id | the item's state after the write (closed) | Its own operation, called by verify after `set stage done` (#26) |
| **list queue fields** | repo | one row per issue of the repo on its board: number, `Phase`, `Order`, its sub-issue count and whether it is open (an unset field is empty) | Read only, for `factory run`'s queue (factory#141, A2 a). All or nothing: an empty, malformed or failed read is refused (exit 2) and returns no rows, so the caller never sees part of the board. A deferred read stays **deferred** |
| **list sub-issues** | repo, id | the item's sub-issues, each as repo and id; none for a leaf | Read only: names a parent's children when a run is refused on a parent (factory#141). Refused like **list queue fields** |

A failure is reported with the tool's error, and the stage stops: the factory does not retry a tracker write blindly, because a partial write (for example, an issue created but its stage not set) must be seen first.

**Budget** (#26). The adapter spends from a per-session budget of API points (local config, default 1,000 an hour). A spent budget, or a rate-limit refusal it can't wait out within the gate's 10-minute cap, is reported as **deferred**, not failed. The caller logs it and retries the mirror at its next stop. It never retries in a loop.

## Stage values

The mirror's values are exactly the keys of `factory.yaml` `stages` plus `done`: `context`, `spec`, `split`, `execute`, `review`, `verify`, `done`. `needs-human-approval` is not a stage. It is a flag set and cleared next to the stage, and it blocks the gate until Alexis answers.

## Permissions

The operations write the tracker only, never code or infrastructure. Every stage may use them on its own work item; the two **list** reads look at the whole board (or one item's children) and change nothing ([stages/README.md](../stages/README.md)). The credential comes from the environment (for GitHub, the `gh` login), never from this repository.

## Open questions

- An engine-run adapter (a script or an MCP) versus documented commands. Today agents run the commands in the implementation file.
- How to treat a human moving the stage on the tracker. Today it is reset from the manifest and logged. It could instead be read as a request and reported.

## Changelog

| Date | Change |
|---|---|
| 2026-12-12 | v0.3. Two read operations for the run queue: **list queue fields** and **list sub-issues**, all or nothing (factory#141, A2 a). |
| 2026-11-29 | v0.2. `close` is its own operation; `set stage` never closes; the per-session budget and "deferred" (#26). |
| 2026-11-29 | v0.1. Created: ownership, write preconditions, five operations, stage values. |
