# modules/alerting/main.tf, in a module that the environments' root modules call.
# This file holds all of the module's resources. The root modules pass
# var.alerting_project_id from module.monitoring_project.project_id, a project the
# same apply creates, or null where an environment has no alerting.

resource "google_monitoring_notification_channel" "main" {
  count = var.alerting_project_id == null ? 0 : 1

  project      = var.alerting_project_id
  display_name = "${var.name_prefix} on-call"
  type         = "email"

  labels = {
    email_address = var.on_call_email
  }
}
