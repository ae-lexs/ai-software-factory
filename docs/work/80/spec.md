---
type: spec
schema_version: 1
work_item: ae-lexs/ai-software-factory#80
created: 2026-12-26
---

# Spec: the Terraform skill, from HashiCorp's style guide and Google Cloud's best practices (factory#80)

**Issue:** [#80](https://github.com/ae-lexs/ai-software-factory/issues/80) · **Batch:** B11 · **Brief:** Alexis, 2026-12-25 (Session A)

## Problem

Agents writing or reviewing Terraform for the realtime messaging platform apply what they remember of HashiCorp's and Google Cloud's guidance. RMP's own [`docs/standards/TERRAFORM.md`](https://github.com/ae-lexs/realtime-messaging-platform/blob/359b3ea/docs/standards/TERRAFORM.md) draws on both guides, but none of its rules says which guide it came from, and CI checks only formatting, tflint, trivy and validate. Nothing says which of the guides' rules those tools already enforce.

## Done when

1. Both guides are in the repo, pinned and dated, in whatever form their licences allow (below), so a child that can't open a URL can read the text a rule rests on.
2. `skills/terraform/SKILL.md` has the layout of [`skills/go/SKILL.md`](../../../skills/go/SKILL.md): every rule has an ID, a kind and a source by page and heading; rules that `terraform fmt`, `terraform validate`, tflint or trivy already enforce are only under *Checked by*, with the check and the config that turns it on; no new tflint rule (Q8).
3. A citation test fails a rule with no source, a page or heading that isn't there, a quote that isn't under its heading, a source at another pin, and a *Checked by* row whose check isn't one the pinned tools have.
4. Evals: a pair of cases a judgement rule, neutral names in shuffled order, labels in `skill-labels/terraform/`, run on `claude-opus-5-6` with the skill and without it, three times; the headline is with minus without. The cases include rules that are the guides' own, not only common Terraform mistakes, and the result is given for those apart.
5. RMP's `standards:` block lists the skill, and review lens L5 walks it.
6. Where RMP's standard and a guide differ, or the two guides differ, the skill records it; the repo wins.

## Decision

| Concern | Decided in | Status |
|---|---|---|
| No new tflint rules; fmt, tflint, trivy and validate go in *Checked by* | Q8, [orchestrator on #80](https://github.com/ae-lexs/ai-software-factory/issues/80#issuecomment-7624659153), 2026-12-11 | decided |
| Vendor a source whose licence allows a copy; otherwise cited excerpts here | Alexis, 2026-12-25 (the brief) | decided |
| Google Cloud's pages: **vendored**. HashiCorp's style guide: **excerpts here** | this spec, below | decided by the session; Alexis may reverse the HashiCorp half |
| Google's "Reference output attributes from dependent resources" is **not a rule** | this spec, below | decided by the session |

### The licences

- **Google Cloud.** Each page ends: "Except as otherwise noted, the content of this page is licensed under the Creative Commons Attribution 4.0 License, and code samples are licensed under the Apache 2.0 License." [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) allows a copy and an adapted copy, with attribution and a note of the changes. The pages are vendored, turned into Markdown, in [`third_party/google-cloud-terraform-best-practices/`](../../../third_party/google-cloud-terraform-best-practices/SOURCE.md), with the attribution, the changes, the method and a checksum test.
- **HashiCorp.** The style guide's source, [`hashicorp/web-unified-docs`](https://github.com/hashicorp/web-unified-docs/blob/9327005dd778fa4541973b72a8fc9d79b8ff4adb/LICENSE), is under the Business Source License 1.1, Licensor IBM, with an Additional Use Grant; GitHub reports it as `NOASSERTION`. The licence grants copying and redistribution, but its terms are written for software ("production use", "Product means software"), and whether the factory's use of a copy of documentation is that kind of use isn't something this repo can settle. That is unclear, so by the brief: no copy. The rules cite the page by heading at a pinned commit, and the sentences they rest on are quoted below, each with its heading and the retrieval date.

### The rule not taken

Google's [dependency management page](../../../third_party/google-cloud-terraform-best-practices/dependency-management.md#reference-output-attributes-from-dependent-resources) says that a reference to a resource's known argument, such as a bucket's `name`, "doesn't create an implicit dependency". HashiCorp's own language reference says the opposite for resources: "an expression in a resource argument that refers to another managed resource creates an implicit dependency between the two resources" ([`expressions/references.mdx`, "Named Values and Dependencies"](https://github.com/hashicorp/web-unified-docs/blob/9327005dd778fa4541973b72a8fc9d79b8ff4adb/content/terraform/v1.17.x/docs/language/expressions/references.mdx), at the same commit). Terraform's own documentation outranks a guide about it, so the claim is not a rule. The same section's second example, a module that reads a file during plan, is real, and the skill keeps its lesson under TF-DEP-2: an explicit dependency carries a comment that says why.

## Sources and pins

| Source | Pin | Retrieved | In the repo |
|---|---|---|---|
| Google Cloud, *Best practices for using Terraform*, ten pages | the copy's sums; pages dated 2026-12-10, one 2026-12-17 | 2026-12-25 | vendored, [`third_party/google-cloud-terraform-best-practices/`](../../../third_party/google-cloud-terraform-best-practices/SOURCE.md) |
| HashiCorp, Terraform *Style Guide* (`content/terraform/v1.17.x/docs/language/style.mdx`, the version the site marks "latest") | [`hashicorp/web-unified-docs` at `9327005`](https://github.com/hashicorp/web-unified-docs/blob/9327005dd778fa4541973b72a8fc9d79b8ff4adb/content/terraform/v1.17.x/docs/language/style.mdx), the file's sha256 `dda75ff713e054541cb5d880b855491f14866d071432ff48dccfcafbe508dfa9`; its metadata says `last_modified: 2026-08-27` | 2026-12-25 | the excerpts below |
| tflint's bundled Terraform ruleset, the rules *Checked by* names | [`tflint-ruleset-terraform` v0.15.0](https://github.com/terraform-linters/tflint-ruleset-terraform/blob/v0.15.0/docs/rules/README.md), the one [tflint v0.63.1](https://github.com/terraform-linters/tflint/blob/v0.63.1/go.mod) builds in, the version RMP's CI runs | 2026-12-25 | the list in the citation test |

The style guide at `v1.16.x` and `v1.17.x` is the same file. The output block's `type` argument, which the guide's *Outputs* asks for, is in the language reference from `v1.15.x` on, and RMP's CI runs Terraform 1.15.8.

## HashiCorp excerpts

The sentences the skill's rules rest on, quoted from `style.mdx` at `9327005`, retrieved 2026-12-25. Each `###` is the page's own heading. The citation test (`internal/skillcheck`) reads this section: a rule that cites the style guide must cite one of these headings, and its quote must be under it.

### Code formatting

> Indent two spaces for each nesting level

> For blocks that contain both arguments and "meta-arguments" (as defined by the Terraform language semantics), list meta-arguments first and separate them from other arguments with one blank line.

> The `terraform fmt` command formats your Terraform configuration to a subset of the above recommendations.

### Code validation

> The `terraform validate` command checks that your configuration is syntactically valid and internally consistent.

### File names

> A `variables.tf` file that contains all variable blocks in alphabetical order.

> A `outputs.tf` file that contains all output blocks in alphabetical order.

> A `terraform.tf` file that contains a single `terraform` block which defines your `required_version` and `required_providers`.

### Comments

> Use `#` for both single- and multi-line comments.

### Resource naming

> For consistency and readability, use a descriptive noun and separate words with underscores. Do not include the resource type in the resource identifier since the resource address already includes it.

### Resource order

> For readability, your Terraform code should “build on itself” — you should define a data source before the resource that references it.

> We recommend following a consistent order for resource parameters:
>
> 1. If present, The `count` or `for_each` meta-argument.
> 1. Resource-specific non-block parameters.
> 1. Resource-specific block parameters.
> 1. If required, a `lifecycle` block.
> 1. If required, the `depends_on` parameter.

### Variables

> - Define a `type` and a `description` for every variable.
> - For sensitive variables, such as passwords and private keys, set the `sensitive` parameter to `true`.

> We recommend following a consistent order for variable parameters:
>
> 1. Type
> 1. Description
> 1. Default (optional)
> 1. Sensitive (optional)
> 1. [Validation blocks](/terraform/language/block/variable#validation)

### Outputs

> Like you would for variables, provide a `type` and `description` for each output.

> We recommend that you use the following order for your output parameters:
>
> 1. Type
> 1. Description
> 1. Value
> 1. Sensitive (optional)

### Local values

> - If you reference the local value in multiple files, define it in a file named `locals.tf`.
> - If the local value is specific to a file, define it at the top of that file.

### Provider aliasing

> - Always include a default provider configuration and define all of your providers in the same file.
> - If you define multiple instances of a provider, define the default first.
> - For non-default providers, define the `alias` as the first parameter of the `provider` block.

### Dynamic resource count

> If the resources are almost identical, use `count`. If some of the arguments need distinct values that you cannot derive from an integer, use `for_each`.

### Version pinning

> Specify provider versions using the [required_providers block](/terraform/language/providers/requirements#requiring-providers).

> Pin modules to a specific major and minor version as shown in the example below to ensure stability.

> We also recommend that you set a minimum required version of the Terraform binary using the `required_version` in your `terraform` block.

> The above example pins the version of the `hashicorp/aws` provider to version `5.34.0`, and requires that operators use Terraform `1.7` or newer.

> For modules sourced from a registry, use the `version` parameter in the `module` block to pin the version.

### State sharing

> Since your state contains sensitive information, avoid sharing full state files when possible.

> If you do not use HCP Terraform or Terraform Enterprise but still need to reference data about other infrastructure resources, use data sources to query the provider.

## Evals

- **Cases:** one pair a judgement rule of the skill, a file that breaks it and a file that breaks none, in folders with neutral names (`t01` to `t30`) whose order says nothing about the rule, and with the breaking file first in about half of them. The IDs are only in [`skill-labels/terraform/labels.txt`](../../../skill-labels/terraform/labels.txt), which `factory skill-eval run` walls the child off from. No file names a rule or says what it is for, and every file keeps every other rule, so that a reviewer with the skill has one thing to find. [`cases.md`](cases.md) lists them, and marks each rule **guide** (the guides' own: a strong model doesn't ask for it by default) or **common** (common Terraform practice), before the first run.
- **Model and runs:** `claude-opus-5-6`, the agents' model, through the agent command of #249. Three runs, set in advance, each with and without the skill. The headline is with minus without, the catch rate and the false flags, over all cases and over the guide rules alone. Every run is reported.
- **Bar:** `recall 0.85` and `false-flags 2`, with the skill. Set before the first run.

## Scope and class

The skill, its evals and labels, the vendored pages and their test, the citation test, lens L5, RMP's `skills:` entry and the documents that list skills. RMP's own files don't change. No new tflint rule. `threat_class`: `mistakes`. Appetite: 1 day.

## References

- HashiCorp, Terraform Style Guide: <https://developer.hashicorp.com/terraform/language/style>, source at [`9327005`](https://github.com/hashicorp/web-unified-docs/blob/9327005dd778fa4541973b72a8fc9d79b8ff4adb/content/terraform/v1.17.x/docs/language/style.mdx)
- Google Cloud, best practices for Terraform: <https://docs.cloud.google.com/docs/terraform/best-practices/general-style-structure>
- Creative Commons Attribution 4.0: <https://creativecommons.org/licenses/by/4.0/>
- Business Source License 1.1, as `hashicorp/web-unified-docs` gives it: [`LICENSE` at `9327005`](https://github.com/hashicorp/web-unified-docs/blob/9327005dd778fa4541973b72a8fc9d79b8ff4adb/LICENSE)
- tflint's Terraform ruleset: [rules at v0.15.0](https://github.com/terraform-linters/tflint-ruleset-terraform/blob/v0.15.0/docs/rules/README.md), [preset](https://github.com/terraform-linters/tflint-ruleset-terraform/blob/v0.15.0/docs/configuration.md)
- [#249](https://github.com/ae-lexs/ai-software-factory/issues/249): with minus without

## Changelog

| Date | Change |
|---|---|
| 2026-12-26 | Review 1: the output order and the pinning example added to the excerpts (F3). |
| 2026-12-26 | Created (Session A, B11). |
