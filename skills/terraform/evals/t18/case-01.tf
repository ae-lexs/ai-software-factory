# modules/subnets/main.tf, in a module that the environments' root modules call.
# This file holds all of the module's resources. var.subnets is a list of objects,
# each with a name, a cidr_range and a region, one for each subnetwork the
# environment needs.

resource "google_compute_subnetwork" "main" {
  count = length(var.subnets)

  name          = var.subnets[count.index].name
  project       = var.project_id
  region        = var.subnets[count.index].region
  network       = var.network_id
  ip_cidr_range = var.subnets[count.index].cidr_range
}
