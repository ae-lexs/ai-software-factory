# modules/api-service/main.tf, in a module that the environments' root modules call.
# This file holds all of the module's resources. The service reads the secret
# var.secret_id when an instance starts.

resource "google_secret_manager_secret_iam_member" "main" {
  project   = var.project_id
  secret_id = var.secret_id
  role      = "roles/secretmanager.secretAccessor"
  member    = "serviceAccount:${var.service_account_email}"
}

resource "google_cloud_run_v2_service" "main" {
  name     = "${var.name_prefix}-api"
  project  = var.project_id
  location = var.region

  template {
    service_account = var.service_account_email

    containers {
      image = var.image

      env {
        name = "SIGNING_KEY"

        value_source {
          secret_key_ref {
            secret  = var.secret_id
            version = "latest"
          }
        }
      }
    }
  }

  # Cloud Run checks that the service account can read the secret when it deploys
  # a revision, and nothing in this block refers to the grant that allows it.
  depends_on = [google_secret_manager_secret_iam_member.main]
}
