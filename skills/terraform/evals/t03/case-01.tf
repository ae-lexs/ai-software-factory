# modules/ci-identity/main.tf, in a module that the environments' root modules call.
# This file holds all of the module's resources. The deploy pipeline runs on
# GitHub Actions and authenticates to Google Cloud as this service account.

resource "google_service_account" "main" {
  account_id   = "${var.name_prefix}-deployer"
  project      = var.project_id
  display_name = "Deploy pipeline"
}

resource "google_service_account_key" "main" {
  service_account_id = google_service_account.main.name
}
