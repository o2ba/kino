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

variable "review_team" {
  type        = string
  description = "Slug of the GitHub team that stands for Kino. Requesting it as a reviewer starts a review."
  default     = "kino"
}

variable "subagents" {
  type = map(object({
    skills = list(string)
  }))
  description = "Sub-agents Kino's orchestrator can run, keyed by name. Each loads every skill directory listed, read from the pull request's base branch."

  validation {
    condition     = length(var.subagents) > 0 && alltrue([for s in values(var.subagents) : length(s.skills) > 0])
    error_message = "Give at least one sub-agent, each with at least one skill."
  }

  validation {
    condition     = alltrue([for name in keys(var.subagents) : can(regex("^[a-z0-9][a-z0-9-]*$", name))])
    error_message = "Sub-agent names use lowercase letters, digits and hyphens."
  }
}

variable "webhook_secret_id" {
  type        = string
  description = "Secret Manager secret ID, in this project, that holds the GitHub App webhook secret. It needs a version before the first apply."
}

variable "job" {
  type = object({
    cpu     = optional(string, "2")
    memory  = optional(string, "4Gi")
    timeout = optional(string, "1800s")
  })
  description = "Resources and time limit for each review."
  default     = {}
}

variable "max_instances" {
  type        = number
  description = "Most webhook service instances Cloud Run may start."
  default     = 2
}
