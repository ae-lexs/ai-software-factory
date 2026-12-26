# environments/prod/providers.tf: the root module of the prod environment.
# The second configuration is for the resources the prod environment keeps in its recovery region.

provider "google" {
  project = var.project_id
  region  = var.region
}

provider "google" {
  alias   = "recovery"
  project = var.project_id
  region  = var.recovery_region
}
