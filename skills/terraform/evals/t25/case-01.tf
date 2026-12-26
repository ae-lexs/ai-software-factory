# modules/worker-queue/variables.tf, in a module that the environments' root modules call.

variable "ack_deadline_seconds" {
  type        = number
  description = "How long a subscriber has to acknowledge a message before Pub/Sub sends it again."
  default     = 20
}

variable "project_id" {
  type        = string
  description = "The project the subscription is created in."
}

variable "topic_id" {
  type        = string
  description = "The ID of the topic the subscription reads from."
}
