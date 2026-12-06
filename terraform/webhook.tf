resource "google_service_account" "webhook" {
  project      = var.project
  account_id   = "${var.name}-webhook"
  display_name = "Kino webhook"
}

resource "google_secret_manager_secret_iam_member" "webhook_secret" {
  project   = var.project
  secret_id = var.webhook_secret_id
  role      = "roles/secretmanager.secretAccessor"
  member    = google_service_account.webhook.member
}

resource "google_cloud_run_v2_service" "webhook" {
  project  = var.project
  location = var.region
  name     = "${var.name}-webhook"
  labels   = var.labels
  ingress  = "INGRESS_TRAFFIC_ALL"

  # GitHub cannot send Google credentials; the service checks each delivery's signature instead.
  invoker_iam_disabled = true

  template {
    service_account = google_service_account.webhook.email
    labels          = var.labels

    scaling {
      min_instance_count = 0
      max_instance_count = var.max_instances
    }

    containers {
      image = local.image
      args  = ["serve"]

      env {
        name  = "KINO_REVIEW_TEAM"
        value = var.review_team
      }

      env {
        name  = "KINO_SUBAGENTS"
        value = jsonencode(var.subagents)
      }

      env {
        name  = "KINO_QUEUE"
        value = google_cloud_tasks_queue.reviews.id
      }

      env {
        name  = "KINO_REVIEW_JOB"
        value = google_cloud_run_v2_job.review.id
      }

      env {
        name  = "KINO_INVOKER_SERVICE_ACCOUNT"
        value = google_service_account.invoker.email
      }

      env {
        name = "KINO_WEBHOOK_SECRET"
        value_source {
          secret_key_ref {
            secret  = var.webhook_secret_id
            version = "latest"
          }
        }
      }

      resources {
        cpu_idle = true
        limits = {
          cpu    = "1"
          memory = "256Mi"
        }
      }

      startup_probe {
        http_get {
          path = "/healthz"
        }
      }
    }
  }

  depends_on = [
    google_secret_manager_secret_iam_member.webhook_secret,
    google_cloud_tasks_queue_iam_member.webhook_enqueuer,
    google_service_account_iam_member.webhook_acts_as_invoker,
  ]
}
