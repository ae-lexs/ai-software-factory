# environments/staging/variables.tf: the root module of the staging environment.

variable "environment" {
  type        = string
  description = "The environment this root module deploys."

  validation {
    condition     = contains(["dev", "staging", "prod"], var.environment)
    error_message = "The environment is one of dev, staging and prod."
  }
}

variable "log_retention_days" {
  type        = number
  description = "How many days the services' logs are kept."
  default     = 30
}

variable "project_id" {
  type        = string
  description = "The project the environment is deployed in."
}
