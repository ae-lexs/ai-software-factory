# modules/api-dashboard/main.tf, in a module that the environments' root modules call.
# This file holds all of the module's resources. The dashboard's layout is
# modules/api-dashboard/files/dashboard.json.

resource "google_monitoring_dashboard" "main" {
  project        = var.project_id
  dashboard_json = file("${path.module}/files/dashboard.json")
}
