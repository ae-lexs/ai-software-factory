# modules/events/main.tf, in a module that the environments' root modules call.
# This file holds all of the module's resources. No other file of the module uses its local values.

locals {
  topic_name = "${var.name_prefix}-events"
  labels     = merge(var.labels, { component = "events" })
}

resource "google_pubsub_topic" "main" {
  name    = local.topic_name
  project = var.project_id
  labels  = local.labels
}

resource "google_pubsub_subscription" "push" {
  name    = "${local.topic_name}-push"
  project = var.project_id
  topic   = google_pubsub_topic.main.id
  labels  = local.labels

  push_config {
    push_endpoint = var.push_endpoint
  }
}

resource "google_pubsub_subscription" "pull" {
  name    = "${local.topic_name}-pull"
  project = var.project_id
  topic   = google_pubsub_topic.main.id
  labels  = local.labels
}
