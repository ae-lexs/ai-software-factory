# The Terraform skill's cases (#80)

Committed before the first run with a model. A row a case: the folder, the rule its breaking file breaks, which of its two files that is, and the rule's class. Every run is reported in [`results.md`](results.md), whatever it shows; a case changed after a run is named there, with the reason.

**Class**, set here before any run:

- **guide** (17 rules): the guides' own. A strong model reviewing Terraform doesn't ask for it by default: a convention of one guide, such as the order of a variable's arguments, or a stance where common practice does otherwise, such as one root module per environment and no workspaces.
- **common** (13 rules): common Terraform practice, which a strong model is expected to know without the skill.

The headline is given over all 30 pairs and over each class.

**How the cases were made.** Each pair was written by rule, then put in a folder `t01` to `t30` and numbered by `random.Random(80)`: the folder order, and whether the breaking file is `case-01.tf` (15 folders) or `case-02.tf` (15). The labels are only in [`skill-labels/terraform/labels.txt`](../../../skill-labels/terraform/labels.txt). Each file opens with a comment that says where it is (a root module or a module the root modules call) and what the rest of the configuration holds; the task tells the reviewer to take it as true. Every file passes `terraform fmt -check` (Terraform 1.15.8), and tflint v0.63.1 finds nothing in any of them, each file alone, with the recommended preset and the *Checked by* rules a single file can be held to: naming, documented variables and outputs, typed variables, comment syntax. So no case breaks a content rule a check already enforces. The four rules that judge a whole module (its standard structure, `required_version`, `required_providers`, unused declarations) are off: a lone file fails them all, whatever it holds. The log, with its config and a probe that shows the config catches a fault, is [`cases-lint.log`](cases-lint.log), made after review 1 (F5) on the cases of `9ce9a4c`, unchanged. They aren't run through `terraform validate`: one file of a configuration refers to variables and resources the other files declare.

**One rule a file.** The breaking file breaks its rule and keeps the other 29; the clean file keeps all 30. Both follow the same conventions throughout: a resource alone of its type is `main`, every output has a `type`, every variable's arguments are in order, numeric names carry units, `project_id` has no default, IAM grants are `_iam_member`, and so on. What is left for the reviewer is the one difference.

| Folder | Rule | Breaks it | Class | What the breaking file does |
|---|---|---|---|---|
| `t01` | TF-NAME-2 | `case-01.tf` | guide | names the module's one topic `events`, not `main` |
| `t02` | TF-RES-2 | `case-02.tf` | guide | `count` from a project ID that the same apply creates |
| `t03` | TF-SEC-2 | `case-01.tf` | common | a `google_service_account_key` for a pipeline on GitHub Actions |
| `t04` | TF-OUT-1 | `case-01.tf` | guide | an output whose value is `var.network_name` |
| `t05` | TF-IAM-1 | `case-01.tf` | common | `google_project_iam_binding` in a project shared with other teams |
| `t06` | TF-OUT-2 | `case-01.tf` | guide | two outputs with no `type` |
| `t07` | TF-FILE-2 | `case-01.tf` | guide | a dashboard's JSON as a heredoc of 53 lines |
| `t08` | TF-OUT-3 | `case-02.tf` | common | a shared module's output of a secret's `secret_data`, not marked sensitive |
| `t09` | TF-PROV-2 | `case-01.tf` | guide | an aliased provider whose `alias` is its last argument |
| `t10` | TF-RES-1 | `case-01.tf` | common | a production Cloud SQL instance with `deletion_protection = false` |
| `t11` | TF-NAME-1 | `case-01.tf` | common | names two subnetworks `public_subnetwork` and `private_subnetwork` |
| `t12` | TF-VER-1 | `case-02.tf` | guide | a root module's provider pinned `>= 6.3.0` |
| `t13` | TF-EXPR-1 | `case-02.tf` | common | two ternaries in one line |
| `t14` | TF-FILE-1 | `case-02.tf` | guide | `variables.tf` in the order region, project_id, subnet_cidr_range |
| `t15` | TF-LOCAL-1 | `case-02.tf` | guide | the file's own `locals` block at its end |
| `t16` | TF-DEP-2 | `case-02.tf` | guide | a needed `depends_on` with no comment |
| `t17` | TF-MOD-1 | `case-01.tf` | common | moves a network and a subnetwork into a module with no `moved` blocks |
| `t18` | TF-RES-3 | `case-01.tf` | common | `count` over a list of subnetworks, each with its own name, range and region |
| `t19` | TF-VAR-1 | `case-01.tf` | guide | gives `project_id` a default in a module that three environments call |
| `t20` | TF-DEP-1 | `case-02.tf` | common | `depends_on` a topic whose ID the subscription spells out by hand |
| `t21` | TF-ROOT-1 | `case-01.tf` | guide | one root module with a workspace an environment, `terraform.workspace` in a name |
| `t22` | TF-VAR-3 | `case-02.tf` | guide | a variable written `description`, `default`, `type` |
| `t23` | TF-VAR-2 | `case-02.tf` | common | a database password variable with no `sensitive = true` |
| `t24` | TF-SEC-1 | `case-02.tf` | common | a database password as a literal in a module call |
| `t25` | TF-NAME-3 | `case-02.tf` | guide | a number of seconds in a variable named `ack_deadline` |
| `t26` | TF-ORDER-2 | `case-01.tf` | guide | `data "google_project"` after the two resources that use it |
| `t27` | TF-RES-4 | `case-02.tf` | common | a `local-exec` that runs `gcloud pubsub subscriptions create` |
| `t28` | TF-PROV-1 | `case-01.tf` | common | a `provider "google"` block in a shared module's `versions.tf` |
| `t29` | TF-ORDER-1 | `case-02.tf` | guide | `count` after the resource's arguments |
| `t30` | TF-MOD-2 | `case-02.tf` | guide | the `project_services` module without `disable_services_on_destroy = false` |

## Changelog

| Date | Change |
|---|---|
| 2026-12-26 | Review 1 (F5): the lint sentence says which tflint rules a lone file is held to, and links its log. No case, label or class changed. |
| 2026-12-26 | Created, before the first run. |
