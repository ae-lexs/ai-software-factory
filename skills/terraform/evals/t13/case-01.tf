# modules/api-service/main.tf, in a module that the dev, staging and prod root modules call.
# This file holds all of the module's resources. No other file of the module uses its local values.

locals {
  max_instance_counts = {
    dev     = 1
    staging = 3
    prod    = 10
  }
  max_instance_count = local.max_instance_counts[var.environment]
}

resource "google_cloud_run_v2_service" "main" {
  name     = "${var.name_prefix}-api"
  project  = var.project_id
  location = var.region

  template {
    service_account = var.service_account_email

    scaling {
      max_instance_count = local.max_instance_count
    }

    containers {
      image = var.image
    }
  }
}
