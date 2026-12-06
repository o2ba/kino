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
    description = optional(string)
    skills      = list(string)
  }))
  description = "Sub-agents Kino's orchestrator can run, keyed by name. The orchestrator runs one when the change touches what its description names, or on every review when it has none. Each loads every skill directory listed, read from the pull request's base branch."

  validation {
    condition     = length(var.subagents) > 0 && alltrue([for s in values(var.subagents) : length(s.skills) > 0])
    error_message = "Give at least one sub-agent, each with at least one skill."
  }

  validation {
    condition     = alltrue([for name in keys(var.subagents) : can(regex("^[a-z0-9][a-z0-9-]*$", name))])
    error_message = "Sub-agent names use lowercase letters, digits and hyphens."
  }
}

variable "priority" {
  type        = list(string)
  description = "Sub-agent names in the order they win conflicting findings. Empty lets the orchestrator decide."
  default     = []

  validation {
    condition     = alltrue([for name in var.priority : contains(keys(var.subagents), name)]) && length(distinct(var.priority)) == length(var.priority)
    error_message = "priority lists each sub-agent at most once, by its name in subagents."
  }
}

variable "github_app_id" {
  type        = number
  description = "ID of the Kino GitHub App. Reviews are posted as this App."
}

variable "github_app_key_secret_id" {
  type        = string
  description = "Secret Manager secret ID, in this project, that holds the GitHub App's private key (PEM)."
}

variable "claude_auth" {
  type        = string
  description = "How Claude Code signs in: api_key (an Anthropic API key) or oauth_token (a subscription token from claude setup-token)."
  default     = "api_key"

  validation {
    condition     = contains(["api_key", "oauth_token"], var.claude_auth)
    error_message = "claude_auth is api_key or oauth_token."
  }
}

variable "claude_secret_id" {
  type        = string
  description = "Secret Manager secret ID, in this project, that holds the Anthropic API key or the Claude subscription token."
}

variable "model" {
  type        = string
  description = "Model for the orchestrator and its sub-agents, such as sonnet or a full model ID. Claude Code's default when null."
  default     = null
}

variable "effort" {
  type        = string
  description = "Effort level for the review, such as low, medium or high. Claude Code's default when null."
  default     = null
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

variable "sessions_bucket" {
  type        = string
  description = "Name of the bucket that keeps review sessions. Defaults to <project>-<name>-sessions."
  default     = null
}

variable "session_retention_days" {
  type        = number
  description = "Days Kino keeps a review's session. Replies to older reviews get no answer."
  default     = 30

  validation {
    condition     = var.session_retention_days >= 1
    error_message = "session_retention_days must be at least 1."
  }
}

variable "max_instances" {
  type        = number
  description = "Most webhook service instances Cloud Run may start."
  default     = 2
}
