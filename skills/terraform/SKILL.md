---
name: terraform
description: Write and review Terraform by HashiCorp's style guide and Google Cloud's best practices for Terraform, each rule with its page and heading at a pin, after the target repo's own Terraform sources, which win where they differ. Use at execute before writing Terraform, and at review as lens L5, in a repo whose standards block lists the terraform skill.
---

# terraform

## Overview

Forty-one rules from two guides, for writing Terraform and for reviewing it (#80). Thirty need judgement and are under *Rules*. Eleven are what `terraform fmt`, `terraform validate` or a tflint rule already enforces, and are under *Checked by*.

- **Google Cloud,** [*Best practices for using Terraform*](../../third_party/google-cloud-terraform-best-practices/SOURCE.md), ten pages, vendored as Markdown and retrieved `2026-12-25` (CC BY 4.0).
- **HashiCorp,** the Terraform [*Style Guide*](../../docs/work/80/spec.md#hashicorp-excerpts), `style.mdx` in `hashicorp/web-unified-docs` at `9327005`. Its licence is unclear for a copy, so the sentences the rules rest on are quoted in #80's spec, under the page's own headings.

Every rule names its page and heading. A citation test keeps them right (*Verification*).

**The repo wins.** A target repo's own Terraform sources come first; these rules fill what they leave open. Where RMP's standard and a guide differ, or the two guides differ, *Where the sources differ* says so. **Not rigid:** any rule can be departed from with a one-line reason at the departure. An unexplained departure is the finding.

A repo gets this skill by listing it: `skills: [terraform]` in its `standards:` block in `factory.yaml`, read with `scripts/repo-standards.sh OWNER/REPO skills`.

## When to use

- Execute: before writing or changing Terraform (`.tf`, `.tfvars`, `.tftpl`).
- Review: for a diff that holds Terraform, through lens L5 ([`standards/review-lenses.md`](../../standards/review-lenses.md)).
- Not for generated configuration, or for a third-party module kept as it came.

## Process

**Execute:**

1. **Read the repo's Terraform sources**, from its `standards:` `sources` (`scripts/repo-standards.sh OWNER/REPO sources`). Where they differ from a rule here, the repo wins, and the work names the repo's rule.
2. **Read its `.tflint.hcl` and its CI** to see which rows of *Checked by* are on. A row whose check is off in that repo is a rule like the others: walk it by hand. tflint's bundled ruleset runs its `recommended` preset unless the config says otherwise.
3. **Know which module you are in.** A root module (an environment directory, where `terraform` runs) and a shared module (called by others) have different rules: TF-PROV-1, TF-VER-1 and TF-ROOT-1 say which.
4. **Write.**
5. **Walk the rules that apply to the diff.** For each departure, write `# terraform-skill: <ID>: <reason>` on the line above it, for example `# terraform-skill: TF-RES-1: <reason>`, or the same line in the PR body. The reason says why the rule doesn't fit here, in one line.
6. **Run the repo's checks**, through its own targets (RMP: `make terraform-fmt terraform-validate terraform-lint terraform-security`).

**Review:** each rule is a lens.

1. Read the same two things: the repo's Terraform sources, then its `.tflint.hcl` and CI.
2. Walk the rules over the diff. A broken **must** rule is an `important` finding. A departure from a **recommended** one is `nice-to-have`. The finding names the rule's ID.
3. For a recorded departure, judge the reason, not just the rule. A reason that holds is no finding. A missing reason, or one that doesn't hold, is a finding at the rule's severity.
4. Code that follows the repo's own rule where it differs from one here is no finding.

## Rules

- **Kind:** *must* where the sentence the rule rests on says must, never, don't, do not, always, ensure, make sure or use only; *recommended* where it has none of them: it recommends, suggests or describes. The test holds each rule to the sentence it quotes, and a rule whose source mixes the two quotes the stronger sentence when the rule states that part. Where another source the rule cites says more, the test holds a second quote from there, and the stronger of the two sets the kind.
- **Source:** the page and the heading that state the rule, then, after "why", one that explains it. A Google source is a vendored page; a HashiCorp source links to its quoted sentences.
- **Doesn't apply when:** "none named" means the guides give no exception. A departure still can, with its reason.

| ID | Rule | Kind | Source | Doesn't apply when |
|---|---|---|---|---|
| TF-NAME-1 | **Don't repeat the resource type in its name.** `google_compute_global_address.main`, not `.main_global_address`: the address already holds the type. | must | [`style.mdx#Resource naming`](../../docs/work/80/spec.md#resource-naming) at `9327005`, why [`general-style-structure.md#Adopt a naming convention`](../../third_party/google-cloud-terraform-best-practices/general-style-structure.md#adopt-a-naming-convention) retrieved `2026-12-25` | none named |
| TF-NAME-2 | **Name a resource `main` when it is the only one of its type in the module.** Give resources of the same type names that tell them apart, such as `primary` and `secondary`. | recommended | [`general-style-structure.md#Adopt a naming convention`](../../third_party/google-cloud-terraform-best-practices/general-style-structure.md#adopt-a-naming-convention) retrieved `2026-12-25` | none named |
| TF-NAME-3 | **A numeric input, local or output carries its unit in its name:** `ram_size_gb`, `timeout_seconds`. | must | [`general-style-structure.md#Use variables carefully`](../../third_party/google-cloud-terraform-best-practices/general-style-structure.md#use-variables-carefully) retrieved `2026-12-25` | none named |
| TF-VAR-1 | **A variable whose value depends on the environment, such as `project_id`, has no default; one that doesn't, such as a disk size, has one.** The caller must then give the environment's value. | must | [`general-style-structure.md#Use variables carefully`](../../third_party/google-cloud-terraform-best-practices/general-style-structure.md#use-variables-carefully) retrieved `2026-12-25` | none named |
| TF-VAR-2 | **A variable that holds a password, a key or another secret sets `sensitive = true`.** The value still lands in state in plain text; `sensitive` keeps it out of plan and apply output. | recommended | [`style.mdx#Variables`](../../docs/work/80/spec.md#variables) at `9327005` | none named |
| TF-VAR-3 | **A variable's arguments come in this order:** `type`, `description`, `default`, `sensitive`, then `validation` blocks. | recommended | [`style.mdx#Variables`](../../docs/work/80/spec.md#variables) at `9327005` | none named |
| TF-OUT-1 | **An output references a resource's attribute, never an input variable passed straight through.** Passing the variable through leaves the output out of the dependency graph. | must | [`general-style-structure.md#Expose outputs`](../../third_party/google-cloud-terraform-best-practices/general-style-structure.md#expose-outputs) retrieved `2026-12-25` | none named |
| TF-OUT-2 | **Every output has a `type`,** as every variable does. Its arguments come in this order: `type`, `description`, `value`, then `sensitive`. | recommended | [`style.mdx#Outputs`](../../docs/work/80/spec.md#outputs) at `9327005` | the repo's Terraform is older than 1.15, whose output block has no `type` |
| TF-OUT-3 | **An output that exports a sensitive value is marked `sensitive = true`.** Rely on Terraform's own handling, not on encrypting the value by hand. In a root module `terraform validate` refuses an unmarked output of a value Terraform knows is sensitive; in a shared module nothing does. | must | [`security.md#Mark sensitive outputs`](../../third_party/google-cloud-terraform-best-practices/security.md#mark-sensitive-outputs) retrieved `2026-12-25` | none named |
| TF-FILE-1 | **`variables.tf` holds its variables, and `outputs.tf` its outputs, in alphabetical order.** | recommended | [`style.mdx#File names`](../../docs/work/80/spec.md#file-names) at `9327005` | the repo orders them another way (RMP: required, then optional) |
| TF-FILE-2 | **A lengthy heredoc goes in a file of its own, read with `file()`; a file read with `templatefile` ends in `.tftpl` and sits in `templates/`.** Static files Terraform references but doesn't run go in `files/`. | must | [`general-style-structure.md#Put static files in a separate directory`](../../third_party/google-cloud-terraform-best-practices/general-style-structure.md#put-static-files-in-a-separate-directory) retrieved `2026-12-25` | none named |
| TF-ORDER-1 | **A resource's parameters come in this order:** `count` or `for_each`, then plain arguments, then nested blocks, then `lifecycle`, then `depends_on`. A blank line separates the meta-arguments from the rest. | recommended | [`style.mdx#Resource order`](../../docs/work/80/spec.md#resource-order) at `9327005`, why [`style.mdx#Code formatting`](../../docs/work/80/spec.md#code-formatting) at `9327005` | none named |
| TF-ORDER-2 | **The code builds on itself: a data source comes before the resource that references it,** next to it rather than in a file of data sources. | recommended | [`style.mdx#Resource order`](../../docs/work/80/spec.md#resource-order) at `9327005`, why [`general-style-structure.md#Use data sources`](../../third_party/google-cloud-terraform-best-practices/general-style-structure.md#use-data-sources) retrieved `2026-12-25` | there are many data sources: a `data.tf` of their own |
| TF-LOCAL-1 | **A local value that only one file uses is defined at the top of that file; one that several files use, in `locals.tf`.** | recommended | [`style.mdx#Local values`](../../docs/work/80/spec.md#local-values) at `9327005` | none named |
| TF-EXPR-1 | **Never more than one ternary in a line.** Build the logic up from several local values instead, and split an expression that needs many functions the same way. | must | [`general-style-structure.md#Limit the complexity of expressions`](../../third_party/google-cloud-terraform-best-practices/general-style-structure.md#limit-the-complexity-of-expressions) retrieved `2026-12-25` | none named |
| TF-PROV-1 | **A shared module configures no provider and no backend.** Root modules do; a shared module states only its minimum provider versions in `required_providers`. | must | [`reusable-modules.md#Don't configure providers or backends`](../../third_party/google-cloud-terraform-best-practices/reusable-modules.md#dont-configure-providers-or-backends) retrieved `2026-12-25` | none named |
| TF-PROV-2 | **A configuration with several instances of a provider defines the default one first, all in one file, and gives each other one its `alias` as its first argument.** | must | [`style.mdx#Provider aliasing`](../../docs/work/80/spec.md#provider-aliasing) at `9327005` | none named |
| TF-VER-1 | **A root module pins each provider to a minor version, `~> 6.3.0`, so only patch releases come in; a shared module gives only a minimum, `>= 6.3.0`.** | recommended | [`root-modules.md#Pin to minor provider versions`](../../third_party/google-cloud-terraform-best-practices/root-modules.md#pin-to-minor-provider-versions) retrieved `2026-12-25`, why [`reusable-modules.md#Don't configure providers or backends`](../../third_party/google-cloud-terraform-best-practices/reusable-modules.md#dont-configure-providers-or-backends) retrieved `2026-12-25` | the repo pins another way (RMP: `~> 6.0` in roots) |
| TF-MOD-1 | **Moving resources into a submodule, or renaming them, comes with `moved` blocks,** or Terraform destroys and recreates them. | recommended | [`reusable-modules.md#Use inline submodules for complex logic`](../../third_party/google-cloud-terraform-best-practices/reusable-modules.md#use-inline-submodules-for-complex-logic) retrieved `2026-12-25` | the resources are new, with nothing in state to keep |
| TF-MOD-2 | **A module that turns on Google APIs lets the caller turn that off, with an `enable_apis` variable that defaults to `true`, and sets `disable_services_on_destroy = false`.** Destroying one instance of the module must not turn off an API another uses. | must | [`reusable-modules.md#Activate required APIs in modules`](../../third_party/google-cloud-terraform-best-practices/reusable-modules.md#activate-required-apis-in-modules) retrieved `2026-12-25` | none named |
| TF-DEP-1 | **Order resources through references; `depends_on` only as a last resort,** for a dependency no reference can express. An explicit dependency makes Terraform's plans more conservative. | recommended | [`dependency-management.md#Favor implicit dependencies over explicit dependencies`](../../third_party/google-cloud-terraform-best-practices/dependency-management.md#favor-implicit-dependencies-over-explicit-dependencies) retrieved `2026-12-25` | none named |
| TF-DEP-2 | **An explicit `depends_on` has a comment that says why it is needed.** | must | [`dependency-management.md#Reference output attributes from dependent resources`](../../third_party/google-cloud-terraform-best-practices/dependency-management.md#reference-output-attributes-from-dependent-resources) retrieved `2026-12-25` | none named |
| TF-RES-1 | **A stateful resource, such as a database, has deletion protection on.** | must | [`general-style-structure.md#Protect stateful resources`](../../third_party/google-cloud-terraform-best-practices/general-style-structure.md#protect-stateful-resources) retrieved `2026-12-25` | the repo records an exception (RMP: its deploy-and-destroy lab, ADR-021) |
| TF-RES-2 | **Create a resource conditionally with `count`, but don't compute `count` from a value another resource sets,** such as a project ID passed in: Terraform can't plan "value of count cannot be computed". Use a separate `enable_x` boolean. | recommended | [`general-style-structure.md#Use count for conditional values`](../../third_party/google-cloud-terraform-best-practices/general-style-structure.md#use-count-for-conditional-values) retrieved `2026-12-25` | none named |
| TF-RES-3 | **Use `count` only for copies that are almost the same; when the copies need values an index can't give, use `for_each`.** | recommended | [`style.mdx#Dynamic resource count`](../../docs/work/80/spec.md#dynamic-resource-count) at `9327005`, why [`general-style-structure.md#Use for_each for iterated resources`](../../third_party/google-cloud-terraform-best-practices/general-style-structure.md#use-for_each-for-iterated-resources) retrieved `2026-12-25` | none named |
| TF-RES-4 | **A custom script, run by a provisioner such as `local-exec`, only when no resource does the job, with its reason written down.** Terraform doesn't track what a script creates. | must | [`general-style-structure.md#Limit the use of custom scripts`](../../third_party/google-cloud-terraform-best-practices/general-style-structure.md#limit-the-use-of-custom-scripts) retrieved `2026-12-25`, why [`working-with-resources.md#Bake virtual machine images`](../../third_party/google-cloud-terraform-best-practices/working-with-resources.md#bake-virtual-machine-images) retrieved `2026-12-25` | none named |
| TF-IAM-1 | **Grant IAM roles with `google_*_iam_member`, not the authoritative `google_*_iam_policy` or `google_*_iam_binding`.** Those overwrite every grant made outside Terraform, Google's own service roles among them. | recommended | [`working-with-resources.md#Manage Identity and Access Management`](../../third_party/google-cloud-terraform-best-practices/working-with-resources.md#manage-identity-and-access-management) retrieved `2026-12-25` | the resource is wholly managed by this configuration, and no role on it is managed by Google |
| TF-SEC-1 | **Never commit a secret, in a `.tf` file or a `.tfvars` file.** Keep it in Secret Manager and read it with a data source. A secret scanner, where the repo runs one, catches some literals (gitleaks' `hashicorp-tf-password` rule); one it misses is still the finding. | must | [`version-control.md#Never commit secrets`](../../third_party/google-cloud-terraform-best-practices/version-control.md#never-commit-secrets) retrieved `2026-12-25` | none named |
| TF-SEC-2 | **Avoid resources and data sources that keep a secret in state in plain text,** such as `google_service_account_key`, `tls_private_key`, `vault_generic_secret` or `google_client_config`, where the configuration can do without the value. Reading a secret from Secret Manager with a data source, as TF-SEC-1 asks, is outside this rule: Google's two pages differ here (*Where the sources differ*). | recommended | [`security.md#Don't store secrets in state`](../../third_party/google-cloud-terraform-best-practices/security.md#dont-store-secrets-in-state) retrieved `2026-12-25` | a Secret Manager read with a data source, which still lands in state; elsewhere, where it can't be avoided, a departure with its reason |
| TF-ROOT-1 | **An environment's root module uses only the default workspace:** no `terraform.workspace` switches. One directory per environment instead. | must | [`root-modules.md#Use environment directories`](../../third_party/google-cloud-terraform-best-practices/root-modules.md#use-environment-directories) retrieved `2026-12-25` | none named |

## Checked by

A check enforces these, so they are not in the Rules table: `terraform fmt`, `terraform validate`, or a rule of the Terraform ruleset that tflint v0.63.1 builds in (v0.15.0). The config line says what turns the check on; with no `plugin "terraform"` block, tflint runs that ruleset's `recommended` preset. A check covers the part of a rule it can see: a breach it misses is still a finding. trivy is not a row: none of these rules is one of its checks, and it stays the repo's security scan. A departure from a tflint row is that rule's `# tflint-ignore: <rule> # <reason>`.

| ID | Rule | Kind | Check | Config line | Source | Doesn't apply when |
|---|---|---|---|---|---|---|
| TF-NAME-4 | **Names use underscores between words,** in `snake_case`. | recommended | `tflint` rule `terraform_naming_convention` | `rule "terraform_naming_convention" { enabled = true }`, not in `recommended` | [`style.mdx#Resource naming`](../../docs/work/80/spec.md#resource-naming) at `9327005`, why [`general-style-structure.md#Adopt a naming convention`](../../third_party/google-cloud-terraform-best-practices/general-style-structure.md#adopt-a-naming-convention) retrieved `2026-12-25` | the `name` argument of a cloud resource, which takes the cloud's own naming |
| TF-VAR-4 | **Every variable has a `description`.** | must | `tflint` rule `terraform_documented_variables` | `rule "terraform_documented_variables" { enabled = true }`, not in `recommended` | [`style.mdx#Variables`](../../docs/work/80/spec.md#variables) at `9327005`, why [`general-style-structure.md#Use variables carefully`](../../third_party/google-cloud-terraform-best-practices/general-style-structure.md#use-variables-carefully) retrieved `2026-12-25` | none named |
| TF-VAR-5 | **Every variable has a `type`.** | recommended | `tflint` rule `terraform_typed_variables` | the `recommended` preset | [`style.mdx#Variables`](../../docs/work/80/spec.md#variables) at `9327005`, why [`general-style-structure.md#Use variables carefully`](../../third_party/google-cloud-terraform-best-practices/general-style-structure.md#use-variables-carefully) retrieved `2026-12-25` | none named |
| TF-OUT-4 | **Every output has a `description`.** | recommended | `tflint` rule `terraform_documented_outputs` | `rule "terraform_documented_outputs" { enabled = true }`, not in `recommended` | [`style.mdx#Outputs`](../../docs/work/80/spec.md#outputs) at `9327005`, why [`general-style-structure.md#Expose outputs`](../../third_party/google-cloud-terraform-best-practices/general-style-structure.md#expose-outputs) retrieved `2026-12-25` | none named |
| TF-FILE-3 | **A module follows the standard module structure:** `main.tf`, `variables.tf`, `outputs.tf`. | must | `tflint` rule `terraform_standard_module_structure` | `rule "terraform_standard_module_structure" { enabled = true }`, not in `recommended` | [`general-style-structure.md#Follow a standard module structure`](../../third_party/google-cloud-terraform-best-practices/general-style-structure.md#follow-a-standard-module-structure) retrieved `2026-12-25` | none named |
| TF-FMT-1 | **The code is as `terraform fmt` writes it:** two-space indents, aligned `=`. `fmt` does a subset of the guide's layout; the rest is TF-ORDER-1 and TF-VAR-3. | must | `terraform fmt` | the repo's CI or Makefile runs `terraform fmt -check -recursive` | [`style.mdx#Code formatting`](../../docs/work/80/spec.md#code-formatting) at `9327005`, why [`general-style-structure.md#Use built-in formatting`](../../third_party/google-cloud-terraform-best-practices/general-style-structure.md#use-built-in-formatting) retrieved `2026-12-25` | none named |
| TF-FMT-2 | **Comments use `#`,** not `//` or `/* */`. | recommended | `tflint` rule `terraform_comment_syntax` | `rule "terraform_comment_syntax" { enabled = true }`, not in `recommended` | [`style.mdx#Comments`](../../docs/work/80/spec.md#comments) at `9327005` | none named |
| TF-VALID-1 | **The configuration is valid and internally consistent.** | recommended | `terraform validate` | the repo's CI or Makefile runs `terraform validate` | [`style.mdx#Code validation`](../../docs/work/80/spec.md#code-validation) at `9327005`, why [`testing.md#Use less expensive test methods first`](../../third_party/google-cloud-terraform-best-practices/testing.md#use-less-expensive-test-methods-first) retrieved `2026-12-25` | none named |
| TF-VER-2 | **The `terraform` block sets a minimum `required_version`.** | recommended | `tflint` rule `terraform_required_version` | the `recommended` preset | [`style.mdx#Version pinning`](../../docs/work/80/spec.md#version-pinning) at `9327005` | none named |
| TF-VER-3 | **Every provider has a version constraint in `required_providers`.** How tight it is, is TF-VER-1. | recommended | `tflint` rule `terraform_required_providers` | the `recommended` preset | [`style.mdx#Version pinning`](../../docs/work/80/spec.md#version-pinning) at `9327005` | none named |
| TF-VER-4 | **A module from a registry has a `version`.** | recommended | `tflint` rule `terraform_module_version` | the `recommended` preset | [`style.mdx#Version pinning`](../../docs/work/80/spec.md#version-pinning) at `9327005` | a local module: Terraform ignores `version` for it |

## Where the sources differ

The repo wins over both guides; where the guides differ from each other, this skill makes no rule and follows the repo. RMP's column is its [`docs/standards/TERRAFORM.md`](https://github.com/ae-lexs/realtime-messaging-platform/blob/359b3ea/docs/standards/TERRAFORM.md) at `359b3ea`.

| Topic | HashiCorp | Google Cloud | RMP | Here |
|---|---|---|---|---|
| The file for `required_version` and `required_providers` | `terraform.tf` ([File names](../../docs/work/80/spec.md#file-names)) | `versions.tf` ([Pin to minor provider versions](../../third_party/google-cloud-terraform-best-practices/root-modules.md#pin-to-minor-provider-versions)) | `versions.tf` | no rule: the repo's name |
| How tight a registry module's `version` is | major and minor ([Version pinning](../../docs/work/80/spec.md#version-pinning)) | major ([Release tagged versions](../../third_party/google-cloud-terraform-best-practices/reusable-modules.md#release-tagged-versions)) | always a `version`; its own modules by path | no rule beyond TF-VER-4 |
| Reading another configuration's values | avoid sharing state; query the provider with data sources ([State sharing](../../docs/work/80/spec.md#state-sharing)) | remote state; no data sources on resources another configuration manages ([Cross-configuration communication](../../third_party/google-cloud-terraform-best-practices/cross-config-communication.md)) | `terraform_remote_state`, data sources for simple lookups | no rule: the repo's way |
| Order in `variables.tf` | alphabetical (TF-FILE-1) | not stated | required, then optional | RMP's order, in RMP |
| A root module's provider pin | an exact version in the example ([Version pinning](../../docs/work/80/spec.md#version-pinning)) | minor (TF-VER-1) | `~> 6.0`, a major pin | RMP's pin, in RMP |
| Variable values for a root module | not stated | a committed `terraform.tfvars`, no `-var-file` ([Store variables in a tfvars file](../../third_party/google-cloud-terraform-best-practices/root-modules.md#store-variables-in-a-tfvars-file)) | no `terraform.tfvars` committed; `terraform.tfvars.example`, `TF_VAR_*` or `-var-file` from CI | no rule: the repo's way |
| A secret read with a data source | not stated | two pages differ: avoid storing secrets in state, "resources and data providers" alike ([Don't store secrets in state](../../third_party/google-cloud-terraform-best-practices/security.md#dont-store-secrets-in-state)); keep secrets in Secret Manager "and reference them by using data sources", though they "might still end up in the state file" ([Never commit secrets](../../third_party/google-cloud-terraform-best-practices/version-control.md#never-commit-secrets)) | values from Secret Manager; state encrypted at rest and access-restricted | the data source read is outside TF-SEC-2, as TF-SEC-1 asks for it |
| Deletion protection | not stated | always on stateful resources (TF-RES-1) | `prevent_destroy` on persistent ones; the lab's GKE cluster sets `deletion_protection = false` (ADR-021) | RMP's exception, in RMP |

**Not taken:** Google's "Reference output attributes from dependent resources" says a reference to a resource's known argument creates no dependency. HashiCorp's language reference says any reference to a managed resource does. #80's spec gives both ([The rule not taken](../../docs/work/80/spec.md#the-rule-not-taken)); TF-DEP-2 keeps the same section's comment rule.

## Common rationalizations

| Excuse | Reality |
|---|---|
| "I know Terraform; I don't need the guides." | A rule from memory has no source and drifts. Cite the ID; the ID has the source. |
| "The guide is better than the repo's rule here." | The repo wins. Follow its rule and name it; propose a change to the repo separately. |
| "fmt, tflint and trivy pass, so the Terraform is fine." | They cover the rows under *Checked by*, and only where the repo turns them on. The 30 rules are yours to walk. |
| "This departure is obvious, it needs no note." | The unexplained departure is the finding. One line with the ID and the reason settles it. |
| "`_iam_binding` is the same as `_iam_member` here." | A binding owns the whole role: it removes every member Terraform didn't add (TF-IAM-1). |
| "I'll add `depends_on` to be safe." | It makes every plan more conservative. Reference the attribute instead; keep `depends_on` for what no reference can say, with its comment (TF-DEP-1, TF-DEP-2). |
| "It's only moving the resources into a module." | Without `moved` blocks, that is a destroy and a create (TF-MOD-1). |

## Red flags

- `_iam_policy` or `_iam_binding` on a project, a folder or a service account.
- `depends_on` with no comment above it.
- A `provider` or `backend` block in a shared module.
- `terraform.workspace` in an expression.
- A database with no deletion protection.
- An output whose `value` is `var.<name>`.
- A `count` set from a value another resource produces.
- Two `?` in one line.
- A resource name that repeats its type, or a lone resource not named `main`.
- A numeric variable with no unit in its name.
- `google_service_account_key` or `tls_private_key`.
- A `terraform-skill:` line with no reason, or a `tflint-ignore` with none.
- A finding that names no rule ID, or that ignores the repo's own rule.

## Verification

- The repo's checks pass: fmt, validate, tflint and its security scan, through its own targets.
- Every rule that applies to the diff was walked, and every departure has its `terraform-skill:` line.
- Where the repo's rule won, the work names it.
- For a change to this skill: `make go` passes. Its test ([`internal/skillcheck`](../../internal/skillcheck/terraform_test.go)) refuses a rule with no source, a page or heading that isn't there, a quote that isn't under the heading it cites, a kind that isn't the one its quotes give, a source at another pin, a shared ID, and a *Checked by* row whose tflint rule isn't in the pinned ruleset or whose config line doesn't match that rule's preset.

**Moving a pin** is a change to this skill: for Google, every page is fetched again ([SOURCE.md](../../third_party/google-cloud-terraform-best-practices/SOURCE.md#moving-the-pin)) and every `retrieved` date moves; for HashiCorp, the excerpts in a new spec, the commit in every source, and the test's pins. Each gets its own changelog row.

## Further reading

Not rules here: they are about the workflow around the code, not the code a diff holds.

- HashiCorp, *Style Guide*: the sections *.gitignore*, *Workflow style*, *Module repository names*, *Repository structure*, *Branching strategy*, *Multiple environments*, *Secrets management*, *Integration and unit testing* and *Policy*, at [`9327005`](https://github.com/hashicorp/web-unified-docs/blob/9327005dd778fa4541973b72a8fc9d79b8ff4adb/content/terraform/v1.17.x/docs/language/style.mdx).
- Google Cloud, in the vendored pages: [`version-control.md`](../../third_party/google-cloud-terraform-best-practices/version-control.md), [`operations.md`](../../third_party/google-cloud-terraform-best-practices/operations.md), [`testing.md`](../../third_party/google-cloud-terraform-best-practices/testing.md), and the parts of [`security.md`](../../third_party/google-cloud-terraform-best-practices/security.md) and [`root-modules.md`](../../third_party/google-cloud-terraform-best-practices/root-modules.md) that are about state and directories.

## Changelog

| Date | Change |
|---|---|
| 2026-12-26 | v0.3, review 2 of #80: TF-VAR-4 and TF-FMT-1 are *must*, as Google's pages say ("Variables must have descriptions", "All Terraform files must conform to the standards of `terraform fmt`"); a second quote under another cited source can set the kind. |
| 2026-12-26 | v0.2, review 1 of #80: each rule's kind follows the sentence it rests on (TF-VAR-1, TF-DEP-2, TF-FILE-2 and TF-PROV-2 to *must*; TF-VAR-4, TF-FMT-1 and TF-VALID-1 to *recommended*); TF-SEC-2 names data sources and leaves a Secret Manager read outside it, with a row under *Where the sources differ*. |
| 2026-12-26 | v0.1. Created (#80): 41 rules from HashiCorp's style guide at `9327005` and Google Cloud's best practices retrieved `2026-12-25`, 30 in the Rules table and 11 under *Checked by*; where the sources differ; the review process behind lens L5. |
