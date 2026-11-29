# Tracker adapter: GitHub Issues

The first implementation of the [tracker contract](tracker.md), using the `gh` CLI. The pilot, [RMP](https://github.com/ae-lexs/realtime-messaging-platform), runs on it. The stage is mirrored to a **GitHub Project** with a `Stage` single-select field, and only there: the `stage:*` labels are retired (decision below). `needs-human-approval` stays a label, because it is a flag, not a stage.

## Setup (once per repo)

The `gh` login needs the `repo` and `project` scopes: `gh auth refresh -h github.com -s project`.

```sh
OWNER=<owner>; REPO=<owner>/<repo>
N=$(gh project create --owner "$OWNER" --title "<repo title>" --format json | jq -r .number)
gh project link "$N" --owner "$OWNER" --repo "$REPO"
gh project field-create "$N" --owner "$OWNER" --name Stage --data-type SINGLE_SELECT \
  --single-select-options "context,spec,split,execute,review,verify,done"
```

The options are exactly `factory.yaml` `stages` plus `done`. The `needs-human-approval` label is created as in [ADOPTING.md §3](../docs/ADOPTING.md#3-repo-setup). Make the Project public when the repo is public (`gh project edit "$N" --owner "$OWNER" --visibility PUBLIC`), so readers of the issues can see the board. Look up IDs by name at run time; don't hard-code them:

```sh
PID=$(gh project view "$N" --owner "$OWNER" --format json | jq -r .id)
FIELD=$(gh project field-list "$N" --owner "$OWNER" --format json | jq -c '.fields[] | select(.name=="Stage")')
FID=$(jq -r .id <<<"$FIELD")
opt() { jq -r --arg s "$1" '.options[] | select(.name==$s) | .id' <<<"$FIELD"; }
item() { gh project item-list "$N" --owner "$OWNER" --format json --limit 500 \
  | jq -r --argjson n "$1" '.items[] | select(.content.number==$n) | .id'; }
```

## Operations

Run [`scripts/public-artifact-check.sh`](../scripts/public-artifact-check.sh) on every body before it is sent (contract precondition).

| Operation | Commands | Returns |
|---|---|---|
| **create** | `gh issue create --repo "$REPO" --title "$T" --body-file body.md`, then `gh project item-add "$N" --owner "$OWNER" --url "$URL"` and **set stage** | The issue URL (its number is the work item id) |
| **update** | `gh issue edit "$ID" --repo "$REPO" [--title "$T"] [--body-file body.md]` | Then read back `updatedAt` |
| **comment** | `gh issue comment "$ID" --repo "$REPO" --body-file comment.md` | The comment URL |
| **read changes** | `gh issue view "$ID" --repo "$REPO" --json updatedAt,state,title,body,labels,comments` and filter `comments` by `createdAt > since`. The stage mirror: `gh project item-list "$N" --owner "$OWNER" --format json` (`.stage` on the item) | `updatedAt` is the external last-updated timestamp |
| **set stage** | `gh project item-edit --id "$(item "$ID")" --project-id "$PID" --field-id "$FID" --single-select-option-id "$(opt "$S")"`. For `done`, also `gh issue close "$ID"` | Read the field back from `item-list` |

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
| 2026-11-29 | v0.3. The `stage:*` label definitions are retired, not deleted, and kept for closed history (Alexis's decision). |
| 2026-11-29 | v0.2. Decided: the Project `Stage` field replaces the `stage:*` labels; `create` and `set stage` no longer touch labels; Project made public. |
| 2026-11-29 | v0.1. Created: setup, five operations with `gh`, the `updatedAt` measurement, and the labels-or-field decision (both written meanwhile). |
