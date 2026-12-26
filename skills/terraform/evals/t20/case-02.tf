# modules/worker-queue/main.tf, in a module that the environments' root modules call.
# This file holds all of the module's resources.

resource "google_pubsub_topic" "main" {
  name    = "${var.name_prefix}-jobs"
  project = var.project_id
}

resource "google_pubsub_subscription" "main" {
  name                 = "${var.name_prefix}-jobs-worker"
  project              = var.project_id
  topic                = "projects/${var.project_id}/topics/${var.name_prefix}-jobs"
  ack_deadline_seconds = var.ack_deadline_seconds

  # The subscription can only be created once its topic exists.
  depends_on = [google_pubsub_topic.main]
}
