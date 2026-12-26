# modules/alerting/main.tf, in a module that the environments' root modules call.
# This file holds all of the module's resources. The root modules pass
# var.alerting_project_id from module.monitoring_project.project_id, a project the
# same apply creates, and var.enable_alerting, a bool, false where an environment
# has no alerting.

resource "google_monitoring_notification_channel" "main" {
  count = var.enable_alerting ? 1 : 0

  project      = var.alerting_project_id
  display_name = "${var.name_prefix} on-call"
  type         = "email"

  labels = {
    email_address = var.on_call_email
  }
}
