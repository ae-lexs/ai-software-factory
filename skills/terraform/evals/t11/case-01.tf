# modules/network/main.tf, in a module that the environments' root modules call.
# This file holds all of the module's resources.

resource "google_compute_network" "main" {
  name                    = var.network_name
  project                 = var.project_id
  auto_create_subnetworks = false
}

resource "google_compute_subnetwork" "public_subnetwork" {
  name          = "${var.network_name}-public"
  project       = var.project_id
  region        = var.region
  network       = google_compute_network.main.id
  ip_cidr_range = var.public_cidr_range
}

resource "google_compute_subnetwork" "private_subnetwork" {
  name                     = "${var.network_name}-private"
  project                  = var.project_id
  region                   = var.region
  network                  = google_compute_network.main.id
  ip_cidr_range            = var.private_cidr_range
  private_ip_google_access = true
}
