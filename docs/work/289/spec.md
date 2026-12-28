---
type: spec
schema_version: 1
work_item: ae-lexs/ai-software-factory#289
created: 2026-12-28
---

# Spec: the gate's native Mac run reports itself as `macos-native` (factory#289)

From the issue, and from the orchestrator's decisions of 2026-12-28, which settle the issue's five open questions.

## Problem

`test-macos` is a required check, and GitHub's macOS runner queue stalls it. The gate already runs on the operator's Mac, but it runs the Go tests only in a Linux container, and nothing on GitHub shows what it found on macOS.

## Decisions

| Question in the issue | Decided |
|---|---|
| What `macos-native` covers | Both: `go test -race ./...` with a checksum-verified toolchain, and the shell suites `test-macos` runs. The gate runs them |
| Where the log goes | Committed under `docs/work/<item>/`, its path in the status description |
| Who vouches for it | The agent account posts it. A self-reported status is accepted under the threat model (an honest but mistaken agent), because it is tied to a SHA and backed by a committed log |
| Merges by an agent | `merge-eligible` waits for the required checks only |
| What stops being required | `test-macos`, by Alexis, after this merges. Its job keeps running |

## Design

**The run.** `make macos-native` is a new gate target. It runs `go test -race -count=1 ./...` on macOS with the official Go archive of the `Makefile`'s `GO_VERSION`, whose SHA-256 is pinned beside it. The gate's `test` target already runs every shell suite on the same Mac, with its bash 3.2 and BSD tools: the ones `test-macos` runs, and the Docker ones that it skips. So one gate log holds both halves, and nothing runs twice.

**The commit the log is for.** A log can't be in the commit it is about. The gate runs on commit C, the log is committed on top, and the review commit on top of that is the pull request's head H. The status goes on H only when everything between C and H is the item's own review files and logs. Any other change needs a new gate run.

**The status.** `scripts/macos-native-status.sh OWNER/REPO#ITEM PR`, run after the push, reads the logs committed in H: a pass from H's own tree, a failure from any commit H holds.

| The log for C | Status |
|---|---|
| `PASS`, by the check `advance` and the pre-push hook use, with `test` and `macos-native` among its targets | `success` |
| `FAIL` at `test` or `macos-native`, in any version of a log the branch's history holds | `failure`. It wins over any pass on the same code, a second run on the same commit included (review 1, F2) |
| Missing, cut short, for other code, or failed at another target | none posted, and a refusal |

**The merge.** `merge-checks.sh --required-only` lets a check that isn't named with `--require` stay pending. One that failed still refuses, also while its re-run waits (review 1, F1): the decision is about waiting. `merge-eligible` passes it. `factory run --agent-merge` stops waiting for every check first, and asks `merge-eligible --wait` instead.

## Done when

1. `make macos-native` refuses a system other than macOS, an archive whose checksum differs, and any other Go version. A failing test fails it.
2. The gate runs it, on the clean worktree of the commit.
3. The status is posted on the pull request's head by the agent account, with the log's path in its description and a link to the log.
4. A run that didn't start or didn't finish never posts `success`.
5. A pending check that `main` doesn't require doesn't hold an agent merge. A pending required one does, and so does any failed one.
6. Each of these has a test that failed first.
7. Live: a fixture pull request shows `failure`, and this item's own shows `success`.
8. The documents say what the merge waits for, and how to post the status.

## Threat class

`mistakes`.

## Out of scope

- Branch protection, which only Alexis changes, and the `test-macos` job, which stays.
- Verify's wait on the merge commit: it still reads every check, `test-macos` included.
- `factory run` posting the status for the factory's own items. Until it does, such an item stops at the merge for a person or a hand session. It fails closed.
