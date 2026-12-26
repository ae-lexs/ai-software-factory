# modules/pubsub-grants/main.tf, in a module that the environments' root modules call.
# This file holds all of the module's resources and data sources.

resource "google_project_iam_member" "token_creator" {
  project = var.project_id
  role    = "roles/iam.serviceAccountTokenCreator"
  member  = "serviceAccount:service-${data.google_project.main.number}@gcp-sa-pubsub.iam.gserviceaccount.com"
}

resource "google_project_iam_member" "publisher" {
  project = var.project_id
  role    = "roles/pubsub.publisher"
  member  = "serviceAccount:${var.publisher_email}"
}

data "google_project" "main" {
  project_id = var.project_id
}
