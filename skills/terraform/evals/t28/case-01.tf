# modules/network/versions.tf, in a module that the environments' root modules call.

terraform {
  required_version = ">= 1.9.0"

  required_providers {
    google = {
      source  = "hashicorp/google"
      version = ">= 6.3.0"
    }
  }
}

provider "google" {
  project = var.project_id
  region  = var.region
}
