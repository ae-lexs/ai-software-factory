# environments/prod/main.tf: the root module of the prod environment. dev and
# staging are the directories beside it, each with its own state.

module "api_service" {
  source = "../../modules/api-service"

  project_id  = var.project_id
  region      = var.region
  name_prefix = "messaging-prod"
  image       = var.image
}
