# modules/token-signing/outputs.tf, in a module that the environments' root modules call.
# The module's main.tf reads the key the API signs its tokens with from Secret Manager,
# with data.google_secret_manager_secret_version.signing_key.

output "signing_key" {
  type        = string
  description = "The key the API signs its tokens with, for the service module that mounts it."
  value       = data.google_secret_manager_secret_version.signing_key.secret_data
  sensitive   = true
}

output "signing_key_version" {
  type        = string
  description = "The Secret Manager version the key was read from."
  value       = data.google_secret_manager_secret_version.signing_key.version
}
