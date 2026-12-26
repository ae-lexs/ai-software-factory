# modules/database/main.tf, in a module that the prod root module calls for the
# platform's PostgreSQL database. This file holds all of the module's resources.

resource "google_sql_database_instance" "main" {
  name                = "${var.name_prefix}-postgres"
  project             = var.project_id
  region              = var.region
  database_version    = "POSTGRES_16"
  deletion_protection = false

  settings {
    tier              = var.tier
    availability_type = "REGIONAL"
    disk_size         = var.disk_size_gb

    backup_configuration {
      enabled                        = true
      point_in_time_recovery_enabled = true
    }
  }
}
