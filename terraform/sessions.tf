resource "google_storage_bucket" "sessions" {
  project                     = var.project
  name                        = coalesce(var.sessions_bucket, "${var.project}-${var.name}-sessions")
  location                    = var.region
  labels                      = var.labels
  uniform_bucket_level_access = true
  public_access_prevention    = "enforced"

  soft_delete_policy {
    retention_duration_seconds = 0
  }

  lifecycle_rule {
    condition {
      age = var.session_retention_days
    }
    action {
      type = "Delete"
    }
  }

  depends_on = [google_project_service.kino]
}

resource "google_storage_bucket_iam_member" "review" {
  bucket = google_storage_bucket.sessions.name
  role   = "roles/storage.objectUser"
  member = google_service_account.review.member
}
