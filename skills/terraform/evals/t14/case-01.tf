# modules/network/variables.tf, in a module that the environments' root modules call.

variable "project_id" {
  type        = string
  description = "The project the network is created in."
}

variable "region" {
  type        = string
  description = "The region the subnetwork is created in."
}

variable "subnet_cidr_range" {
  type        = string
  description = "The primary IPv4 range of the subnetwork, in CIDR notation."
}
