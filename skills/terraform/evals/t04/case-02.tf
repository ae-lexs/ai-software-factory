# modules/network/outputs.tf, in a module that the environments' root modules call.
# The module's main.tf creates google_compute_network.main, named after var.network_name.

output "network_id" {
  type        = string
  description = "The ID of the network, for the subnetworks and firewalls other modules add."
  value       = google_compute_network.main.id
}

output "network_name" {
  type        = string
  description = "The name of the network, for the services that attach to it."
  value       = google_compute_network.main.name
}
