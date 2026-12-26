# modules/api-service/outputs.tf, in a module that the environments' root modules call.
# The module's main.tf creates google_service_account.main and google_cloud_run_v2_service.main.

output "service_account_email" {
  type        = string
  description = "The email of the service's own service account, for the grants other modules give it."
  value       = google_service_account.main.email
}

output "service_uri" {
  type        = string
  description = "The URI the service is reached at."
  value       = google_cloud_run_v2_service.main.uri
}
