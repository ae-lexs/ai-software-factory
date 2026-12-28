# stages/

One contract per stage, in the order work moves through the factory. Each contract has the same sections: Purpose, Inputs, Outputs, Context loaded, Skills, Permissions, Gate, On fail, Next stage, Open questions. [`factory.yaml`](../factory.yaml) points to each one.

```
context → spec → split → execute → review → merge → verify → done
```

| Stage | Contract | Permission |
|---|---|---|
| context | [context.md](context.md) | read-only |
| spec | [spec.md](spec.md) | read-only |
| split | [split.md](split.md) | read-only |
| execute | [execute.md](execute.md) | write |
| review | [review.md](review.md) | read-only |
| verify | [verify.md](verify.md) | read-only |

**Overlays.** `overlays/<stage>.json` is the settings overlay that `scripts/run-attempt.sh` gives a stage's headless child (factory#137, #82 D10): an explicit allowlist under `dontAsk`. The child gets only the tools the allow rules name. #51 adds the sandbox, and #140 narrows the reviewer's scope.

"Read-only" is toward code and infrastructure. Every stage may write its own artifacts (`docs/work/<id>/`, the tracker issue, the manifest).

**Order rules:**
- Execute owns green checks; review starts on a head green except the late checks (`stages.execute.late_checks`), and the merge waits for every check `main` requires (#207, #289).
- Review completes, with `review.md` committed, before the merge. Alexis merges, or the agent does in a run whose prompt from Alexis allows it, under the agent-merge policy (`review.md`, Agent merge; #125). Merges are squash merges; the red-commit proof stays on the PR.
- Verify happens after the merge.
- A stage is left through its gate, with `gate_evidence` recorded in the manifest, or sent back by `scripts/manifest.sh reopen`, with `reopened` (the reason, never gate evidence) recorded instead. An item that ends without finishing leaves through `scripts/manifest.sh close-unfinished`, whose evidence is the superseding item or Alexis's recorded decision (#64).
- **One owner at a time.** A session claims the work item before it starts a stage and releases it when the stage closes (`scripts/claim.sh`, the manifest's `owner` and `claimed_at`). A session that finds the item held by another stops and reports; only Alexis clears a stale claim. One session holds one item.
- **Checkpoints.** Inside a stage, the owner appends a checkpoint row at each milestone (`scripts/checkpoint.sh`). At session start, `scripts/resume.sh` reads the manifest, re-checks the connections, and the stage continues from the last checkpoint.
- **A stage is not closed until its log entry is written** in the manifest's Log (what was done, the gate evidence, anything notable), in the same commit as `left` and `gate_evidence` (or `left` and `reopened`). Reports are assembled from the log, so an interrupted session loses nothing that was closed.
- **Standing rules** (threat model, two execute attempts then merge or park, follow-ups, ADR versions at merge, security bumps, stored prompts and reports never edited): [`review.md`](review.md#standing-rules) (#177).
- **Documents are part of the change.** The ticket's definition of done names the documents a change creates or updates; review checks each one against the diff.

## Changelog

| Date | Change |
|---|---|
| 2026-12-28 | Order rules: the merge waits for the checks `main` requires (#289). |
| 2026-12-19 | Order rules: review starts on a head green except the late checks; the merge waits for every check (#207). |
| 2026-12-11 | Order rules: a pointer to the standing rules in `review.md` (#177). |
