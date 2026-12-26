# modules/api-service/variables.tf, in a module that the dev, staging and prod root modules call.

variable "image" {
  type        = string
  description = "The container image the service runs, with its tag."
}

variable "memory_limit_mib" {
  type        = number
  description = "The memory limit of one instance of the service."
  default     = 512
}

variable "project_id" {
  type        = string
  description = "The project the service is deployed in."
  default     = "messaging-dev-4821"
}

variable "region" {
  type        = string
  description = "The region the service is deployed in."
}
