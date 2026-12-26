# modules/audit-events/main.tf, in a module that the environments' root modules call.
# This file holds all of the module's resources.

resource "google_pubsub_topic" "main" {
  name    = "${var.name_prefix}-audit"
  project = var.project_id

  provisioner "local-exec" {
    command = "gcloud pubsub subscriptions create ${var.name_prefix}-audit-archive --topic=${self.name} --project=${var.project_id} --ack-deadline=60"
  }
}
