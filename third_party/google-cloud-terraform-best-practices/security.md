# Best practices for security

This document provides guidelines and recommendations for securely using Terraform for Google Cloud. Terraform requires sensitive access to your cloud infrastructure to operate. Following security best practices can help to minimize the associated risks and improve your overall cloud security.

This guide is not an introduction to Terraform. For an introduction to using Terraform with Google Cloud, see [Get started with Terraform](/docs/terraform/get-started-with-terraform).

## Use remote state

For Google Cloud customers, we recommend using the <a href="https://www.terraform.io/docs/backends/types/gcs.html" class="external">Cloud Storage state backend</a>. This approach locks the state to allow for collaboration as a team. It also separates the state and all the potentially sensitive information from version control.

Make sure that only the build system and highly privileged administrators can access the bucket that is used for remote state.

To prevent accidentally committing development state to source control, use <a href="https://github.com/github/gitignore/blob/master/Terraform.gitignore" class="external">gitignore</a> for Terraform state files.

## Encrypt state

Though Google Cloud buckets are encrypted at rest, you can use [customer-supplied encryption keys](/storage/docs/encryption#customer-supplied) to provide an added layer of protection. Do this by using the `GOOGLE_ENCRYPTION_KEY` environment variable. Even though no secrets should be in the state file, always encrypt the state as an additional measure of defense.

## Don't store secrets in state

There are many resources and data providers in Terraform that store secret values in plaintext in the state file. Where possible, avoid storing secrets in state. Following are some examples of providers that store secrets in plaintext:

- <a href="https://registry.terraform.io/providers/hashicorp/vault/latest/docs/resources/generic_secret" class="external"><code translate="no" dir="ltr">vault_generic_secret</code></a>
- <a href="https://registry.terraform.io/providers/hashicorp/tls/latest/docs/resources/private_key" class="external"><code translate="no" dir="ltr">tls_private_key</code></a>
- <a href="https://registry.terraform.io/providers/hashicorp/google/latest/docs/resources/google_service_account_key" class="external"><code translate="no" dir="ltr">google_service_account_key</code></a>
- <a href="https://registry.terraform.io/providers/hashicorp/google/latest/docs/data-sources/client_config" class="external"><code translate="no" dir="ltr">google_client_config</code></a>

## Mark sensitive outputs

Instead of attempting to manually <a href="https://www.terraform.io/docs/extend/best-practices/sensitive-state.html" class="external">encrypt sensitive values</a>, rely on Terraform's built-in support for sensitive state management. When exporting sensitive values to output, make sure that the values are marked as <a href="https://www.terraform.io/docs/configuration/outputs.html#sensitive-suppressing-values-in-cli-output" class="external">sensitive</a>.

## Ensure separation of duties

If you can't run Terraform from an automated system where no users have access, adhere to a separation of duties by separating permissions and directories. For example, a network project would correspond with a network Terraform service account or user whose access is limited to this project.

## Run pre-apply checks

When running Terraform in an automated pipeline, use a tool like `gcloud terraform vet` to [check plan output against policies](/docs/terraform/policy-validation) before it is applied. Doing so can detect security regressions before they happen.

## Run continuous audits

After the `terraform apply` command has executed, run automated security checks. These checks can help to ensure that infrastructure doesn't drift into an insecure state. The following tools are valid choices for this type of check:

- [Security Health Analytics](/security-command-center/docs/how-to-use-security-health-analytics)
- <a href="https://inspec.io" class="external">InSpec</a>
- <a href="https://serverspec.org/" class="external">Serverspec</a>

## What's next

- Learn about [general style and structure best practices for Terraform on Google Cloud](/docs/terraform/best-practices/general-style-structure).
- Learn about [best practices when using Terraform root modules](/docs/terraform/best-practices/root-modules).

<div nosnippet="">

</div>
