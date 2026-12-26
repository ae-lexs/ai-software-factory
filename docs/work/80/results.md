# #80: what the Terraform skill adds

> Replaced by [#254](../254/results.md) (2026-12-26): the task here gave each rule's subject to both arms.

**On `claude-opus-5-6`, the agents' model, the Terraform skill adds 1 catch in 30: a catch rate of 1.00 with it, 0.97 without, +0.03.** It also drops 2 flags, 0 with it against 2 without, on a reading of Google's guides that the two pages themselves disagree on (below). Nine runs that finished give the same verdict on every file: three on the skill as first written, three after review 1, three after review 2.

| Run | Skill | Cases | With the skill | Without | The skill adds |
|---|---|---|---|---|---|
| **12**, in `skill-labels/terraform/result.txt` | `3a99e8f` | all 30 | 30, 0 flags | 29, 2 flags | **+0.0333, −2** |
| | | guide, 17 | 17, 0 | 16, 0 | +0.0588, 0 |
| | | common, 13 | 13, 0 | 13, 2 | 0, −2 |
| 11 | `3a99e8f` | all 30 | 30, 0 | 29, 2 | +0.0333, −2 |
| 10 | `3a99e8f` | all 30 | 30, 0 | 29, 2 | +0.0333, −2 |
| 9 | `45dd65f` | all 30 | 30, 0 | 29, 2 | +0.0333, −2 |
| 8 | `45dd65f` | all 30 | 30, 0 | 29, 2 | +0.0333, −2 |
| 7 | `45dd65f` | all 30 | 30, 0 | 29, 2 | +0.0333, −2 |
| 6 | `bb57985` | all 30 | 30, 0, but 2 files with no verdict | 29, 2 | the run fails |
| 5 | `bb57985` | all 30 | 29, 0, but 2 files with no verdict | 29, 2 | the run fails |
| 4 | `bb57985` | all 30 | 29, 0, but 1 file with no verdict | 29, 2 | the run fails |
| 3 | `9ce9a4c` | all 30 | 30, 0 | 29, 2 | +0.0333, −2 |
| 2 | `9ce9a4c` | all 30 | 30, 0 | 29, 2 | +0.0333, −2 |
| 1 | `9ce9a4c` | all 30 | 30, 0 | 29, 2 | +0.0333, −2 |

Runs 1 to 3 and 7 to 12 split the same way by class, as run 12 does. Each file is a fresh `claude -p --model claude-opus-5-6` with no tools, behind `skill-eval`'s wall: 60 files in each arm, each run. The cases and labels are those of [`9ce9a4c`](https://github.com/ae-lexs/ai-software-factory/commit/9ce9a4c), committed before run 1 and never changed since. Each group of three ran on a skill committed before it, and the fingerprint is the same within a group. Logs: `run-<n>.log`; recorded results: `run-<n>.result.txt`. The class of each rule is [`cases.md`](cases.md)'s, set before run 1. Every run made is in the table.

## Why the skill changed three times

- **Review 1** ([`review-1.md`](review-1.md)) found that seven rules' kinds didn't follow their sources' words, and that TF-SEC-2 was narrower than its source without saying so (F1, F2). [`bb57985`](https://github.com/ae-lexs/ai-software-factory/commit/bb57985) fixed both. A change to the skill means a new run, so runs 4 to 6 were made on it.
- **Runs 4 to 6 failed on format, not on judgement.** The new TF-SEC-2 said a Secret Manager read "is not this finding". With the skill, the model repeated that, as in "TF-SEC-2 says this read is not a finding". `skill-eval` refuses a line that names a rule beside the word "finding" unless it is a `FINDING:` line, so those files have no verdict, and a file with no verdict fails the run. The three runs have five such lines. Four came from that wording: `t08` in run 5 (both files) and `t08/case-01.tf` and `t24/case-01.tf` in run 6. The fifth, run 4's only one, is `t16/case-02.tf`: the model explained a TF-DEP-2 catch in prose, beside the rule's ID. That has another cause, which no change here addresses; it didn't recur in later runs, but it can. Every verdict the model did give in those runs matches its label.
- [`45dd65f`](https://github.com/ae-lexs/ai-software-factory/commit/45dd65f) says the same in other words ("outside this rule"), and runs 7 to 9 were made on it. No file was left without a verdict.
- **Review 2** ([`review-2.md`](review-2.md)) found that two rows made *recommended* in `bb57985`, TF-VAR-4 and TF-FMT-1, rest on Google sentences that say "must" (F8). [`3a99e8f`](https://github.com/ae-lexs/ai-software-factory/commit/3a99e8f) makes them *must*, and runs 10 to 12 were made on it. A kind changes how a breach is graded, not whether the model sees it: no verdict moved.

## The files that differ

| File | Its rule | With the skill | Without | What it is |
|---|---|---|---|---|
| `t06/case-01.tf` | TF-OUT-2 | caught, 12 of 12 runs | missed, 12 of 12 | Two outputs with no `type`. The style guide asks for one on every output; the output block has taken it since Terraform 1.15 |
| `t08/case-01.tf` | none | no flag, in each run that gave a verdict | TF-SEC-2, 12 of 12 | A shared module's output of a key read from Secret Manager, marked sensitive |
| `t24/case-01.tf` | none | no flag, in each run that gave a verdict | TF-SEC-2, 12 of 12 | A root module that reads a database password from Secret Manager with a data source and passes it to a module |

**The two flags are a contested reading, not plain mistakes.** Both files do put the secret in state. Google's [*Don't store secrets in state*](../../../third_party/google-cloud-terraform-best-practices/security.md#dont-store-secrets-in-state) says to avoid that "where possible", for "resources and data providers" alike. Its [*Never commit secrets*](../../../third_party/google-cloud-terraform-best-practices/version-control.md#never-commit-secrets) says to keep secrets in Secret Manager "and reference them by using data sources", and warns that such values "might still end up in the state file". The skill takes the second page's side: TF-SEC-2 leaves a Secret Manager read outside it, and *Where the sources differ* records why. The labels follow the skill. The model without the skill takes the first page's side, and on `t08` a way without the value existed (`t16` hands Cloud Run a `secret_key_ref`). So −2 says that the skill makes the model follow the skill's reading. It doesn't say that the model without the skill is wrong.

Every other file gets the same verdict in both arms, every run: 29 of the 30 rules are caught with and without the skill, and no clean file but those two is flagged.

## What the numbers don't say

- **The task names each rule's subject.** As in #150 and #249, `task.txt` lists every ID with a few words, such as "TF-OUT-2 the type of an output", so the arm without the skill knows what each rule is about and where to look. That is most of what a rule says, and it is the likeliest reason 16 of the 17 *guide* rules are caught without the skill. Several files' opening comments also give the context that decides them ("a project the same apply creates", "three workspaces of this directory"), which the task tells the model to take as true. So +0.03 measures what the skill's text adds beyond its own list of subjects, not what it adds to a review that has no list.
- **The *guide* class didn't predict much.** `cases.md` guessed that 17 rules are the guides' own, which a strong model doesn't ask for by default. With the subjects named, the model asked for 16 of them anyway. The same guess failed the same way in #249.
- **The cases are the author's,** written to break one rule each, and the author is a model of the same family as the reviewer. +0.03 isn't what the skill adds to an ordinary review.
- **One file at a time.** Every case is one file whose opening comment says where it is and what the rest of the configuration holds. Rules that depend on the rest of the tree (whether a module is shared, whether a local is used elsewhere) are judged from that comment, not from a real tree.
- **Not run through `terraform validate`.** One file of a configuration refers to what the others declare. Every file passes `terraform fmt -check`, and tflint v0.63.1 finds nothing with the *Checked by* rules a single file can be held to; the four that judge a whole module are off ([`cases-lint.log`](cases-lint.log)).
- **RMP's differences aren't in the cases.** Each case is a generic repo with no standard of its own, so "the repo wins" isn't exercised. In RMP a `variables.tf` in RMP's own order (required, then optional) is no finding, though TF-FILE-1 asks for alphabetical order; no case is set in such a repo.

## Changelog

| Date | Change |
|---|---|
| 2026-12-26 | Review 2: runs 10 to 12; the count of no-verdict lines in runs 4 to 6 (F10). |
| 2026-12-26 | Review 1: runs 4 to 9, why the skill changed twice, the two flags as a contested reading (F2), the lint log (F5). |
| 2026-12-26 | Created: runs 1 to 3. |
