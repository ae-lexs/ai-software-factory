# environments/prod/variables.tf: the root module of the prod environment.
# CI sets every value through TF_VAR_ environment variables, read from Secret Manager.

variable "database_password" {
  type        = string
  description = "The password of the application's database user."
  sensitive   = true
}

variable "project_id" {
  type        = string
  description = "The project the environment is deployed in."
}

variable "region" {
  type        = string
  description = "The region the environment is deployed in."
}
