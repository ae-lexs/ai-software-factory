# Tracker adapter: GitHub Issues

The first implementation of the [tracker contract](tracker.md), using the `gh` CLI. The pilot, [RMP](https://github.com/ae-lexs/realtime-messaging-platform), runs on it, and so does this repo. **Each repo has its own Project** (Alexis, 2026-11-29): RMP's is "Realtime Messaging Platform backlog", this repo's is "AI Software Factory backlog". Each has the fields `Stage`, `Order` and `Appetite`, plus the built-in `Repository`. The stage is mirrored to the Project's `Stage` single-select field, and only there: the `stage:*` labels are retired (decision below). `needs-human-approval` stays a label, because it is a flag, not a stage.

## Setup (once per repo)

The `gh` login needs the `repo` and `project` scopes: `gh auth refresh -h github.com -s project`.

```sh
OWNER=<owner>; REPO=<owner>/<repo>
N=$(gh project create --owner "$OWNER" --title "<repo title>" --format json | jq -r .number)
gh project link "$N" --owner "$OWNER" --repo "$REPO"
gh project field-create "$N" --owner "$OWNER" --name Stage --data-type SINGLE_SELECT \
  --single-select-options "context,spec,split,execute,review,verify,done"
gh project field-create "$N" --owner "$OWNER" --name Order --data-type NUMBER
gh project field-create "$N" --owner "$OWNER" --name Appetite --data-type SINGLE_SELECT \
  --single-select-options "half day,1 day,2 days"
```

Link exactly one open Project to each repo: the script finds a repo's Project from its links and fails when there are none or several.

The options are exactly `factory.yaml` `stages` plus `done`. The `needs-human-approval` label is created as in [ADOPTING.md §3](../docs/ADOPTING.md#3-repo-setup). Make the Project public when the repo is public (`gh project edit "$N" --owner "$OWNER" --visibility PUBLIC`), so readers of the issues can see the board. IDs are looked up by name at run time, never hard-coded. [`scripts/tracker-gh.sh`](../scripts/tracker-gh.sh) does it:

```sh
scripts/tracker-gh.sh project   "$REPO"              # the repo's one linked Project
scripts/tracker-gh.sh item      "$REPO" "$ID"        # the Project item: repo AND number
scripts/tracker-gh.sh get-stage "$REPO" "$ID"
scripts/tracker-gh.sh set-stage "$REPO" "$ID" "$S"   # writes the field, reads it back
```

**Lookup by repo and number, never number alone.** Issue numbers are unique per repo only. The v0.3 helper selected `.content.number==$n`, which on a board holding two repos returns the other repo's item, or two items (phase 10 friction 1). The failing case is in [`scripts/tests/tracker-gh.test.sh`](../scripts/tests/tracker-gh.test.sh).

## Operations

Run [`scripts/public-artifact-check.sh`](../scripts/public-artifact-check.sh) on every body before it is sent (contract precondition).

| Operation | Commands | Returns |
|---|---|---|
| **create** | `gh issue create --repo "$REPO" --title "$T" --body-file body.md`, then `gh project item-add "$N" --owner "$OWNER" --url "$URL"` and **set stage** | The issue URL (its number is the work item id) |
| **update** | The body: `scripts/tracker-gh.sh edit-body "$REPO" "$ID" body.md` (public check, then owner check, then `gh issue edit --body-file`; nothing sent unless both pass, #55). The title: `gh issue edit "$ID" --repo "$REPO" --title "$T"` | The issue URL; then read back `updatedAt` |
| **comment** | `scripts/tracker-gh.sh comment "$REPO" "$ID" comment.md` (public check, then owner check, then `gh issue comment --body-file`, #55) | The comment URL |
| **read changes** | `gh issue view "$ID" --repo "$REPO" --json updatedAt,state,title,body,labels,comments` and filter `comments` by `createdAt > since`. The stage mirror: `scripts/tracker-gh.sh get-stage "$REPO" "$ID"` (a narrow GraphQL read) | `updatedAt` is the external last-updated timestamp |
| **set stage** | `scripts/tracker-gh.sh set-stage "$REPO" "$ID" "$S"` (a GraphQL `updateProjectV2ItemFieldValue` on the item found by repo and number). It never closes the issue | The field, read back narrowly; exit 1 if it differs or a call hung to its limit, 4 if deferred |
| **close** | `scripts/tracker-gh.sh close "$REPO" "$ID" [REASON]` (`gh issue close --reason`; REASON is `completed`, the default, `not planned` or `duplicate`). From a manifest's `closed_as`: completed → `completed`; duplicate and merged → `duplicate`; wont-do → `not planned` | `CLOSED`, read back; called by verify after `set stage done`, and after `manifest.sh close-unfinished` |
| **list queue fields** | `scripts/tracker-gh.sh queue-fields "$REPO"`: one GraphQL query over the Project's items, 100 a page, asking each item's issue number, state, repo, `subIssuesSummary.total`, and the `Phase` (single select) and `Order` (number) values. Each page is checked by a jq filter that stops on any shape it does not expect (a GraphQL `errors` key, no `pageInfo`, a field of the wrong type); rows print only after every page passed. Pull requests, draft issues and other repos' issues are skipped | `NUMBER<TAB>PHASE<TAB>ORDER<TAB>SUB_ISSUES<TAB>STATE` lines (STATE `OPEN` or `CLOSED`, anything else refused) (ORDER as jq prints GitHub's number, `30.0` or `30`; the reader parses a decimal); exit 2 and nothing printed on an empty, malformed or failed read; 4 if deferred |
| **list sub-issues** | `scripts/tracker-gh.sh sub-issues "$REPO" "$ID"`: one GraphQL query for `subIssues(first:100)`; more than 100, or a count that disagrees with the list, is refused | `OWNER/REPO#N` lines (none for a leaf); exit 2 and nothing printed when refused; 4 if deferred |

### Cost and budget (#26)

GraphQL costs come from the nodes a query requests (5,000 points an hour per user). Measured on the factory's Project 2 (42 items), 2026-11-29:

| Read | Cost |
|---|---|
| `gh project item-list --limit 1000` (every field of every item) | ≈101 points. The adapter no longer uses it |
| The adapter's narrow item read (id, repo and number, `Stage`), per page of 100 | ≈1 point |
| `queue-fields`, per page of 100 (each item's issue number, repo, sub-issue count, `Phase`, `Order`) | 1 point a page: 2 pages for the factory's 159 issues, measured 2026-12-12 |
| The Project's fixed ids (number, id, `Stage` field and options) | ≈1 point, then cached 24 h per repo |
| `set-stage` on a warm cache: item pages, the write, the narrow read-back | ≈3–4 points (was ≈303) |

- **Ledger.** Every call records its cost (the response's `rateLimit.cost`; 1 as an estimate for `gh issue`/`gh pr` calls and the write) in a per-session ledger under the user cache directory. At `FACTORY_TRACKER_BUDGET` (local config, default 1000) points in the last hour, the next call exits 4 without calling GitHub.
- **Limit (#218).** Each `gh` call has 120 s, or `FACTORY_NET_TIMEOUT` (whole seconds, 1 to 600). At the limit it is stopped and the operation exits 1 (2 for `queue-fields` and `sub-issues`) with a reason that names the call and the limit. A board write that hung is never sent again: whether it took effect isn't known, so read the field first.
- **Back-off.** On a rate-limit refusal it waits for the reset only when it is at most 10 minutes away, then retries once. Otherwise it exits 4, "deferred until <time>". The reset time is the refused response's own `X-RateLimit-Reset` header (GraphQL calls run with `gh api --include`).
- **Which counter.** Trust the cost each response reports and the refused response's own headers. GraphQL `rateLimit.remaining` can return a frozen value alternating with the live one, and REST `/rate_limit` showed the frozen one (2026-11-29). Neither is read to decide anything.
- **Cache age.** The cached ids carry their fetch time; age is read from it, not from the file's mtime, so it works the same on GNU and BSD systems.

**Measured (2026-11-29, RMP #36):** editing the Project field did **not** change the issue's `updatedAt` (`03:22:03Z` before and after). So `read changes` cannot see a stage moved on the board from `updatedAt` alone. It reads the field value and compares it with the manifest. A label change does update `updatedAt`, which is why the contract's read-back step stores `updatedAt` after every write.

## Labels or the Project field

**Decided: the field replaces the labels** (Alexis, 2026-11-29, [RMP #40, D7](https://github.com/ae-lexs/realtime-messaging-platform/issues/40#issuecomment-7251232389)). The Project is public. `set stage` writes the field only, and `read changes` reads the field directly, because a card moved on the board does not change the issue's `updatedAt`. The question as it was put:

| Question | Options | Evidence for each | Recommendation | What changes if yes |
|---|---|---|---|---|
| **Context.** While setting up the RMP Project, the factory gained a second place to mirror a work item's stage: the Project's `Stage` field, next to the existing `stage:*` labels. The manifest stays the source, so the question is only which mirror the adapter writes, and the trade-off involves token scope and drift, so it is Alexis's call. <br><br>**Question.** Should the Project's `Stage` field replace the `stage:*` labels as the tracker's stage mirror? | **a.** Field replaces labels. **b.** Keep both. **c.** Labels only, no Stage field | **a:** one value per issue (a select can't hold two stages, labels can), and the board groups by it. Costs the `project` scope for every agent that sets stage, and a board edit is invisible to `updatedAt` (measured above). **b:** two mirrors to keep in step, so two writes and two places to drift. **c:** labels need only `repo`, show in the issue list and in `gh issue list --label`, and bump `updatedAt`, but there's no board | **a**, keeping `needs-human-approval` as a label, since it is a flag, not a stage | `set stage` writes one field. Remove the `stage:*` labels from open issues and the label set. Update ADOPTING §3, `stages/context.md` and `stages/verify.md` (which name the labels), and the manifest note |

## Retired labels

The `stage:*` label definitions are **retired, not deleted** (Alexis, 2026-11-29). They stay in the repo so closed issues keep their record (RMP #34 still carries `stage:done`). The adapter never writes them: `create` and `set stage` touch only the Project `Stage` field. Don't apply a `stage:*` label by hand, and don't read one as a work item's stage.

## References

- GitHub CLI manual. *gh project*. https://cli.github.com/manual/gh_project
- GitHub CLI manual. *gh issue*. https://cli.github.com/manual/gh_issue
- GitHub Docs. *About Projects*. https://docs.github.com/en/issues/planning-and-tracking-with-projects/learning-about-projects/about-projects
- GitHub Docs. *About single select fields*. https://docs.github.com/en/issues/planning-and-tracking-with-projects/understanding-fields/about-single-select-fields

## Changelog

| Date | Change |
|---|---|
| 2026-12-22 | v0.7. Every `gh` call of `tracker-gh.sh` has a limit, 120 s or `FACTORY_NET_TIMEOUT` (1 to 600): at the limit it is stopped, exit 1 (2 for `queue-fields` and `sub-issues`), with a line that names it, and a `Stage` write that hung is never sent again, since it may have landed (factory#218). |
| 2026-12-12 | v0.6. `queue-fields` and `sub-issues`, the run queue's two reads: every read of the response is a jq filter, all or nothing, exit 2 on an empty, malformed or failed read (factory#141, A2 a; Alexis, 2026-12-10). |
| 2026-12-05 | `comment` and body `update` go through `tracker-gh.sh comment` and `edit-body`; `set-stage`, `close`, `comment` and `edit-body` refuse an item another session owns (exit 1, nothing sent); `manifest.sh advance`, `reopen` and `close-unfinished` call `set-stage` and `close` themselves (#55). |
| 2026-12-05 | `close` takes a reason, mapped from the manifest's `closed_as` (#64). |
| 2026-11-29 | v0.5. Narrow GraphQL reads, cached ids, a per-session budget and bounded back-off; `close` is its own operation and `set stage` never closes (#26). |
| 2026-11-29 | v0.4. One Project per repo (Alexis); `Order` and `Appetite` in setup; `scripts/tracker-gh.sh` looks items up by repo and number, with the failing case as a test. |
| 2026-11-29 | v0.3. The `stage:*` label definitions are retired, not deleted, and kept for closed history (Alexis's decision). |
| 2026-11-29 | v0.2. Decided: the Project `Stage` field replaces the `stage:*` labels; `create` and `set stage` no longer touch labels; Project made public. |
| 2026-11-29 | v0.1. Created: setup, five operations with `gh`, the `updatedAt` measurement, and the labels-or-field decision (both written meanwhile). |
