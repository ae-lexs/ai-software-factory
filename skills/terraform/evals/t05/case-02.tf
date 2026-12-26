# modules/event-grants/main.tf, in a module that the environments' root modules call.
# This file holds all of the module's resources. The project is shared with other
# teams' services, and Google manages some of its grants.

resource "google_project_iam_member" "publisher" {
  project = var.project_id
  role    = "roles/pubsub.publisher"
  member  = "serviceAccount:${var.api_service_account_email}"
}

resource "google_project_iam_member" "subscriber" {
  project = var.project_id
  role    = "roles/pubsub.subscriber"
  member  = "serviceAccount:${var.worker_service_account_email}"
}
