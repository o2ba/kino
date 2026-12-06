variable "project" {
  type        = string
  description = "Google Cloud project to deploy Kino into."
}

variable "region" {
  type        = string
  description = "Region for the Cloud Run service and the image mirror."
  default     = "us-east4"
}

variable "name" {
  type        = string
  description = "Prefix for every resource name."
  default     = "kino"
}

variable "labels" {
  type        = map(string)
  description = "Labels added to every resource."
  default     = {}
}

variable "image" {
  type        = string
  description = "Full image reference. Defaults to this module's version of ghcr.io/o2ba/kino, pulled through Artifact Registry."
  default     = null
}

variable "webhook_secret_id" {
  type        = string
  description = "Secret Manager secret ID, in this project, that holds the GitHub App webhook secret. It needs a version before the first apply."
}

variable "max_instances" {
  type        = number
  description = "Most webhook service instances Cloud Run may start."
  default     = 2
}
