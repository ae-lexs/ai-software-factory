# Source record: Go Senior-Level Handbook

An unmodified copy of the handbook's chapters 01 to 09, so that work in this repo can read them without the network ([#149](https://github.com/ae-lexs/ai-software-factory/issues/149)).

| | |
|---|---|
| Repo | https://github.com/ae-lexs/go-senior-level-handbook |
| Commit | [`010b9b9a6121f81bb0a54f74b570b57439ff537e`](https://github.com/ae-lexs/go-senior-level-handbook/tree/010b9b9a6121f81bb0a54f74b570b57439ff537e), dated 2026-02-06 |
| Copied | 2026-12-21 |
| Licence | MIT, [LICENSE](LICENSE), Copyright (c) 2026 Alexis Nava |

**The licence text is not from the handbook.** At this commit the handbook has no `LICENSE` file; its README says `[MIT](LICENSE)`, a link to a file that isn't there. The author, Alexis Nava, confirmed MIT and the copyright line for this copy on 2026-12-21, and `LICENSE` here is the standard MIT text with that line. It covers the nine chapters only; the rest of this repo is under the [Apache License 2.0](../../LICENSE).

**Not copied:** the handbook's `DD_*` deep dives, README, `CONTRIBUTING.md` and `EXECUTION_PLAN.md`. The chapters link to five of the deep dives, and those links don't resolve here.

## Files

sha256 sums, taken from the handbook's git objects at the commit:

```
1fc3fb414fc7f7ce6b20717ccc74d89fe76bcb6bca333cfb9433c4d164fb59ec  01_GO_DESIGN_PHILOSOPHY.md
2c1ff9187ed271fc9c9c59787d8d3972e561cda5d3ddc9cc852c8689a753d967  02_TYPES_AND_COMPOSITION.md
adce25d46f66b113f506b661a48689a20d43a5e6b06a04f6f487ae3bef239c2e  03_ERROR_PHILOSOPHY.md
9a0c5fbc4ebea1ae8a9bafb61c52588f569edd4695c2a618fd491fd73f76208e  04_CONTEXT_AND_LIFECYCLE.md
5ef5ee65b3c11f1db280885de23408569bcf75dfdf923ea2c85f0e38f3bf8f6d  05_CONCURRENCY_ARCHITECTURE.md
aaca616356d9c5959b3bab9c01beb6bbebf91fea64a9fe7be763f76ce3d2f878  06_GRACEFUL_SHUTDOWN.md
68a98f1365e976f224de6ef009fc2a4d88090052be126ab8e37148d5eefa0513  07_TESTING_PHILOSOPHY.md
be5bb35a6f6dd8943cecf59460acdb7092226d156601ee8034fc6e59ee13114e  08_PACKAGE_AND_PROJECT_DESIGN.md
8eafc822c03d7c5cbf1a33686573633d36d139f0e9e8b38f56f9bf85ce9e1909  09_QUICK_REFERENCE.md
```

[`handbook_test.go`](handbook_test.go) holds the same sums. It fails when a chapter's bytes change, a chapter is missing, or a file with no sum is added. It runs with `go test ./...`, so in `make go` and CI's `go` job.

## Moving the pin

Don't edit a chapter here: change it in the handbook, then copy all nine again. In one pull request, replace the chapters, the commit and sums in `handbook_test.go`, and the commit, dates and sums in this file. If the new commit has its own `LICENSE`, copy that too and drop the licence note above.
