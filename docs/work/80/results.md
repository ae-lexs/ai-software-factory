# #80: what the Terraform skill adds

**On `claude-opus-5-6`, the agents' model, the Terraform skill adds 1 catch in 30 and removes 2 false flags: a catch rate of 1.00 with it, 0.97 without, +0.03; false flags 0 with it, 2 without, −2.** The three runs give the same verdict on every file.

| Run | Cases | With the skill | Without | The skill adds |
|---|---|---|---|---|
| **3**, in `skill-labels/terraform/result.txt` | all 30 | 30, 0 false flags | 29, 2 false flags | **+0.0333, −2** |
| | guide, 17 | 17, 0 | 16, 0 | +0.0588, 0 |
| | common, 13 | 13, 0 | 13, 2 | 0, −2 |
| 2 | all 30 | 30, 0 | 29, 2 | +0.0333, −2 |
| | guide, 17 | 17, 0 | 16, 0 | +0.0588, 0 |
| | common, 13 | 13, 0 | 13, 2 | 0, −2 |
| 1 | all 30 | 30, 0 | 29, 2 | +0.0333, −2 |
| | guide, 17 | 17, 0 | 16, 0 | +0.0588, 0 |
| | common, 13 | 13, 0 | 13, 2 | 0, −2 |

Each file is a fresh `claude -p --model claude-opus-5-6` with no tools, behind `skill-eval`'s wall: 60 files in each arm, each run. The three runs were set in advance ([`spec.md`](spec.md)), on the cases of [`9ce9a4c`](https://github.com/ae-lexs/ai-software-factory/commit/9ce9a4c), committed before the first: the fingerprint `2ae9afb5…` is the same in all three. No case, label or line of the skill changed between or after them. Logs: `run-<n>.log`; recorded results: `run-<n>.result.txt`. The class of each rule is [`cases.md`](cases.md)'s, set before run 1.

## The files that differ

| File | Its rule | With the skill | Without | What it is |
|---|---|---|---|---|
| `t06/case-01.tf` | TF-OUT-2 | caught, 3 of 3 | missed, 3 of 3 | Two outputs with no `type`. The style guide asks for one on every output; the output block has taken it since Terraform 1.15 |
| `t08/case-01.tf` | none | clean, 3 of 3 | TF-SEC-2, 3 of 3 | A shared module's output of a secret read from Secret Manager, marked sensitive |
| `t24/case-01.tf` | none | clean, 3 of 3 | TF-SEC-2, 3 of 3 | A root module that reads a database password from Secret Manager with a data source and passes it to a module |

The two false flags are one objection: without the skill, reading a secret through a data source is "a secret in state". It does land in state, but Google's page says to do exactly that: put the secret in Secret Manager "and reference them by using data sources" ([*Never commit secrets*](../../../third_party/google-cloud-terraform-best-practices/version-control.md#never-commit-secrets)), and TF-SEC-2 names the resources it is about. With the skill the model reads the rule as written.

Every other file gets the same verdict in both arms, every run: 29 of the 30 rules are caught with and without the skill, and no clean file but those two is flagged.

## What the numbers don't say

- **The task names each rule's subject.** As in #150 and #249, `task.txt` lists every ID with a few words, such as "TF-OUT-2 the type of an output", so the arm without the skill knows what each rule is about and where to look. That is most of what a rule says, and it is the likeliest reason 16 of the 17 *guide* rules are caught without the skill. So +0.03 measures what the skill's text adds beyond its own list of subjects, not what it adds to a review that has no list.
- **The *guide* class didn't predict much.** `cases.md` guessed that 17 rules are the guides' own, which a strong model doesn't ask for by default. With the subjects named, the model asked for 16 of them anyway. The same guess failed the same way in #249.
- **The cases are the author's,** written to break one rule each, and the author is a model of the same family as the reviewer. +0.03 isn't what the skill adds to an ordinary review.
- **One file at a time.** Every case is one file whose opening comment says where it is and what the rest of the configuration holds. Rules that depend on the rest of the tree (whether a module is shared, whether a local is used elsewhere) are judged from that comment, not from a real tree.
- **Not run through `terraform validate`.** One file of a configuration refers to what the others declare. Every file passes `terraform fmt -check`, and tflint v0.63.1 finds nothing with the *Checked by* rules a single file can be held to; the four that judge a whole module are off ([`cases-lint.log`](cases-lint.log)).
- **RMP's differences aren't in the cases.** Each case is a generic repo with no standard of its own, so "the repo wins" isn't exercised: In RMP a `variables.tf` in RMP's own order (required, then optional) is no finding, though TF-FILE-1 asks for alphabetical order; no case is set in such a repo.

## Changelog

| Date | Change |
|---|---|
| 2026-12-26 | Created: runs 1 to 3. |
