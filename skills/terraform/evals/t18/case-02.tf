# modules/subnets/main.tf, in a module that the environments' root modules call.
# This file holds all of the module's resources. var.subnets is a list of objects,
# each with a name, a cidr_range and a region, one for each subnetwork the
# environment needs.

resource "google_compute_subnetwork" "main" {
  for_each = { for subnet in var.subnets : subnet.name => subnet }

  name          = each.value.name
  project       = var.project_id
  region        = each.value.region
  network       = var.network_id
  ip_cidr_range = each.value.cidr_range
}
