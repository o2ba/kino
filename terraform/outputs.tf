output "webhook_url" {
  description = "Payload URL to set on each GitHub App."
  value       = "${google_cloud_run_v2_service.webhook.uri}/webhook"
}

output "image" {
  description = "Image the service runs."
  value       = local.image
}

output "service_account_emails" {
  description = "Service accounts Kino runs as."
  value = {
    webhook = google_service_account.webhook.email
    invoker = google_service_account.invoker.email
    review  = google_service_account.review.email
  }
}
