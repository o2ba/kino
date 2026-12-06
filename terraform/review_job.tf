resource "google_service_account" "review" {
  project      = var.project
  account_id   = "${var.name}-review"
  display_name = "Kino review"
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

        resources {
          limits = {
            cpu    = var.job.cpu
            memory = var.job.memory
          }
        }
      }
    }
  }

  depends_on = [google_project_service.kino]
}
