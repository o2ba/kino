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

variable "reviewers" {
  type = map(object({
    app_id = number
    skills = list(string)
  }))
  description = "Reviewers keyed by GitHub team slug. Each runs as its GitHub App and loads every skill directory listed, read from the pull request's base branch."

  validation {
    condition     = length(var.reviewers) > 0 && alltrue([for r in values(var.reviewers) : length(r.skills) > 0])
    error_message = "Give at least one reviewer, each with at least one skill."
  }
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
