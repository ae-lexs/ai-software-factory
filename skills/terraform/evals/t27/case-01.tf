# modules/audit-events/main.tf, in a module that the environments' root modules call.
# This file holds all of the module's resources.

resource "google_pubsub_topic" "main" {
  name    = "${var.name_prefix}-audit"
  project = var.project_id
}

resource "google_pubsub_subscription" "main" {
  name                 = "${var.name_prefix}-audit-archive"
  project              = var.project_id
  topic                = google_pubsub_topic.main.id
  ack_deadline_seconds = 60
}
