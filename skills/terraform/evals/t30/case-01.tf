# modules/messaging-project/main.tf, in a module that the environments' root modules call.
# This file holds all of the module's resources and module calls. The module's
# variables.tf declares enable_apis, a bool that defaults to true.

module "project_services" {
  source  = "terraform-google-modules/project-factory/google//modules/project_services"
  version = "~> 18.0"

  project_id  = var.project_id
  enable_apis = var.enable_apis

  activate_apis = [
    "pubsub.googleapis.com",
    "run.googleapis.com",
    "secretmanager.googleapis.com",
  ]
  disable_services_on_destroy = false
}
