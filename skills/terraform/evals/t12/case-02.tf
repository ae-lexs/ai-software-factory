# environments/dev/versions.tf: the root module of the dev environment.

terraform {
  required_version = ">= 1.9.0"

  required_providers {
    google = {
      source  = "hashicorp/google"
      version = ">= 6.3.0"
    }
  }
}
