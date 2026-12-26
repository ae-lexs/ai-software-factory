# environments/staging/main.tf: the root module of the staging environment.
# This file holds all of the root module's module calls.

module "database" {
  source = "../../modules/database"

  project_id        = var.project_id
  region            = var.region
  name_prefix       = "messaging-staging"
  database_password = "Larch-Copper-2291"
}
