resource "google_service_account" "review" {
  project      = var.project
  account_id   = "${var.name}-review"
  display_name = "Kino review"
}

locals {
  claude_env = var.claude_auth == "oauth_token" ? "CLAUDE_CODE_OAUTH_TOKEN" : "ANTHROPIC_API_KEY"
  claude_options = {
    KINO_MODEL  = var.model
    KINO_EFFORT = var.effort
  }
}

resource "google_secret_manager_secret_iam_member" "review" {
  for_each = toset([var.github_app_key_secret_id, var.claude_secret_id])

  project   = var.project
  secret_id = each.value
  role      = "roles/secretmanager.secretAccessor"
  member    = google_service_account.review.member
}

resource "google_cloud_run_v2_job" "review" {
  project  = var.project
  location = var.region
  name     = "${var.name}-review"
  labels   = var.labels

  template {
    labels     = var.labels
    task_count = 1

    template {
      service_account = google_service_account.review.email
      timeout         = var.job.timeout
      max_retries     = 0

      containers {
        image = local.image
        args  = ["review"]

        env {
          name  = "KINO_SUBAGENTS"
          value = jsonencode(var.subagents)
        }

        env {
          name  = "KINO_PRIORITY"
          value = jsonencode(var.priority)
        }

        env {
          name  = "KINO_SESSIONS_BUCKET"
          value = google_storage_bucket.sessions.name
        }

        env {
          name  = "KINO_GITHUB_APP_ID"
          value = tostring(var.github_app_id)
        }

        env {
          name = "KINO_GITHUB_APP_KEY"
          value_source {
            secret_key_ref {
              secret  = var.github_app_key_secret_id
              version = "latest"
            }
          }
        }

        env {
          name = local.claude_env
          value_source {
            secret_key_ref {
              secret  = var.claude_secret_id
              version = "latest"
            }
          }
        }

        dynamic "env" {
          for_each = { for k, v in local.claude_options : k => v if v != null }
          content {
            name  = env.key
            value = env.value
          }
        }

        resources {
          limits = {
            cpu    = var.job.cpu
            memory = var.job.memory
          }
        }
      }
    }
  }

  depends_on = [
    google_project_service.kino,
    google_secret_manager_secret_iam_member.review,
    google_storage_bucket_iam_member.review,
  ]
}
