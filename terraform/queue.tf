# Each task calls the Cloud Run Admin API to start one review job execution, as the invoker service account.
resource "google_cloud_tasks_queue" "reviews" {
  project  = var.project
  location = var.region
  name     = "${var.name}-reviews"

  retry_config {
    max_attempts  = 5
    min_backoff   = "10s"
    max_backoff   = "300s"
    max_doublings = 4
  }

  depends_on = [google_project_service.kino]
}

resource "google_service_account" "invoker" {
  project      = var.project
  account_id   = "${var.name}-invoker"
  display_name = "Kino review invoker"
}

resource "google_cloud_run_v2_job_iam_member" "invoker" {
  project  = var.project
  location = var.region
  name     = google_cloud_run_v2_job.review.name
  role     = "roles/run.jobsExecutorWithOverrides"
  member   = google_service_account.invoker.member
}

resource "google_cloud_tasks_queue_iam_member" "webhook_enqueuer" {
  project  = var.project
  location = var.region
  name     = google_cloud_tasks_queue.reviews.name
  role     = "roles/cloudtasks.enqueuer"
  member   = google_service_account.webhook.member
}

resource "google_service_account_iam_member" "webhook_acts_as_invoker" {
  service_account_id = google_service_account.invoker.name
  role               = "roles/iam.serviceAccountUser"
  member             = google_service_account.webhook.member
}
