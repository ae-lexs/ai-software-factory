# main.tf: the platform's one root module. Its dev, staging and prod environments
# are three workspaces of this directory, each with its own state.

module "api_service" {
  source = "./modules/api-service"

  project_id  = var.project_id
  region      = var.region
  name_prefix = "messaging-${terraform.workspace}"
  image       = var.image
}
