# modules/events/main.tf, in a module that the environments' root modules call.
# This file holds all of the module's resources.

resource "google_pubsub_topic" "events" {
  name    = "${var.name_prefix}-events"
  project = var.project_id
  labels  = var.labels
}

resource "google_pubsub_subscription" "push" {
  name                 = "${var.name_prefix}-events-push"
  project              = var.project_id
  topic                = google_pubsub_topic.events.id
  ack_deadline_seconds = var.ack_deadline_seconds

  push_config {
    push_endpoint = var.push_endpoint
  }
}

resource "google_pubsub_subscription" "pull" {
  name                 = "${var.name_prefix}-events-pull"
  project              = var.project_id
  topic                = google_pubsub_topic.events.id
  ack_deadline_seconds = var.ack_deadline_seconds
}
