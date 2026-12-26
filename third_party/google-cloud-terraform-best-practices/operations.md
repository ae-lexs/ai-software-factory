# Best practices for Terraform operations

This document provides guidelines and recommendations for Terraform operations.

This guide is not an introduction to Terraform. For an introduction to using Terraform with Google Cloud, see [Get started with Terraform](/docs/terraform/get-started-with-terraform).

## Always plan first

Always generate a plan first for Terraform executions. <a href="https://learn.hashicorp.com/tutorials/terraform/automate-terraform" class="external">Save the plan to an output file</a>. After an infrastructure owner approves it, execute the plan. Even when developers are locally prototyping changes, they should generate a plan and review the resources to be added, modified, and destroyed before applying the plan.

## Implement an automated pipeline

To ensure consistent execution context, execute Terraform through automated tooling. If a build system (like Jenkins) is already in use and widely adopted, use it to run the `terraform plan` and `terraform apply` commands automatically. If no existing system is available, adopt either [Cloud Build](/docs/terraform/resource-management/managing-infrastructure-as-code) or <a href="https://cloud.hashicorp.com/products/terraform" class="external">Terraform Cloud</a>.

## Use service account credentials for continuous integration

When Terraform is executed from a machine in a CI/CD pipeline, it should inherit the service account credentials from the service executing the pipeline. Wherever possible, run CI pipelines on Google Cloud because Cloud Build, Google Kubernetes Engine, or Compute Engine inject credentials without downloading service account keys.

For pipelines that run outside of Google Cloud, prefer [workload identity federation](/iam/docs/using-workload-identity-federation) to obtain credentials without downloading service account keys.

**Note:** Service account keys are a security risk if not managed correctly. You should [choose a more secure alternative to service account keys](/docs/authentication#auth-decision-tree) whenever possible. If you must authenticate with a service account key, you are responsible for the security of the private key and for other operations described by [Best practices for managing service account keys](/iam/docs/best-practices-for-managing-service-account-keys). If you are prevented from creating a service account key, service account key creation might be disabled for your organization. For more information, see [Managing secure-by-default organization resources](/resource-manager/docs/secure-by-default-organizations).

If you acquired the service account key from an external source, you must validate it before use. For more information, see [Security requirements for externally sourced credentials](/docs/authentication/external/externally-sourced-credentials).

## Avoid importing existing resources

Where possible, avoid importing existing resources (using [`terraform import`](https://www.terraform.io/cli/import)), because doing so can make it challenging to fully understand the provenance and configuration of manually created resources. Instead, create new resources through Terraform and delete the old resources.

In cases where deleting old resources would create significant toil, use the `terraform import` command with explicit approval. After a resource is imported into Terraform, manage it exclusively with Terraform.

Google provides a tool that you can use to import your Google Cloud resources into Terraform state. For more information, see [Import your Google Cloud resources into Terraform state](/docs/terraform/resource-management/import).

## Don't modify Terraform state manually

The Terraform state file is critical for maintaining the mapping between Terraform configuration and Google Cloud resources. Corruption can lead to major infrastructure problems. When modifications to the Terraform state are necessary, use the <a href="https://www.terraform.io/cli/state" class="external"><code translate="no" dir="ltr">terraform state</code></a> command.

## Regularly review version pins

Pinning versions ensures stability but prevents bug fixes and other improvements from being incorporated into your configuration. Therefore, regularly review version pins for Terraform, Terraform providers, and modules.

To automate this process, use a tool such as <a href="https://docs.github.com/en/code-security/dependabot/dependabot-version-updates/about-dependabot-version-updates#supported-repositories-and-ecosystems" class="external">Dependabot</a>.

## Use application default credentials when running locally

When developers are locally iterating on Terraform configuration, they should authenticate by running [`gcloud auth application-default login`](https://cloud.google.com/sdk/gcloud/reference/auth/application-default/login) to generate application default credentials. Don't download service account keys, because downloaded keys are harder to manage and secure.

## Set aliases to Terraform

To make local development easier, you can add aliases to your command shell profile:

- `alias tf="terraform"`
- `alias terrafrom="terraform"`

## What's next

- Learn about [best practices to securely use Terraform](/docs/terraform/best-practices/security).
- Learn about [best practices for testing Terraform modules and configurations](/docs/terraform/best-practices/testing).

<div nosnippet="">

</div>
