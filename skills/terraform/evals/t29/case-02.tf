# modules/egress/main.tf, in a module that the environments' root modules call.
# This file holds all of the module's resources.

resource "google_compute_router" "main" {
  name    = "${var.name_prefix}-router"
  project = var.project_id
  region  = var.region
  network = var.network_id
}

resource "google_compute_router_nat" "main" {
  name                               = "${var.name_prefix}-nat"
  project                            = var.project_id
  region                             = var.region
  router                             = google_compute_router.main.name
  nat_ip_allocate_option             = "AUTO_ONLY"
  source_subnetwork_ip_ranges_to_nat = "ALL_SUBNETWORKS_ALL_IP_RANGES"

  count = var.enable_nat ? 1 : 0

  log_config {
    enable = true
    filter = "ERRORS_ONLY"
  }
}
