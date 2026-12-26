# environments/dev/main.tf: the root module of the dev environment, already applied.
# Until this change, this file declared google_compute_network.main and
# google_compute_subnetwork.private itself. This change moves both into the network
# module, which declares them under the same names.

module "network" {
  source = "../../modules/network"

  project_id         = var.project_id
  region             = var.region
  network_name       = "messaging-dev-vpc"
  private_cidr_range = "10.10.0.0/20"
}

moved {
  from = google_compute_network.main
  to   = module.network.google_compute_network.main
}

moved {
  from = google_compute_subnetwork.private
  to   = module.network.google_compute_subnetwork.private
}
