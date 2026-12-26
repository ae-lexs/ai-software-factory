# environments/staging/main.tf: the root module of the staging environment.
# This file holds all of the root module's module calls and data sources.

data "google_secret_manager_secret_version" "database_password" {
  project = var.project_id
  secret  = "messaging-staging-database-password"
}

module "database" {
  source = "../../modules/database"

  project_id        = var.project_id
  region            = var.region
  name_prefix       = "messaging-staging"
  database_password = data.google_secret_manager_secret_version.database_password.secret_data
}
