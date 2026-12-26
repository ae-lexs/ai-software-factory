# modules/ci-identity/main.tf, in a module that the environments' root modules call.
# This file holds all of the module's resources. The deploy pipeline runs on
# GitHub Actions and authenticates to Google Cloud as this service account.

resource "google_service_account" "main" {
  account_id   = "${var.name_prefix}-deployer"
  project      = var.project_id
  display_name = "Deploy pipeline"
}

resource "google_service_account_iam_member" "main" {
  service_account_id = google_service_account.main.name
  role               = "roles/iam.workloadIdentityUser"
  member             = "principalSet://iam.googleapis.com/${var.workload_identity_pool_name}/attribute.repository/${var.github_repository}"
}
