# Kino

An AI code reviewer you request like a teammate, self-hosted on Cloud Run.

Request the Kino team as a reviewer on a pull request. An orchestrator reads the diff, picks which of your sub-agents it needs (accessibility, design guidelines, architecture...), runs them in parallel, settles findings that overlap or conflict, and posts one review. Each inline comment is tagged with the sub-agent that raised it, and the summary groups findings by sub-agent. Reply to a comment and Kino answers with the reasoning it had when it wrote it.

A review that asks for changes opens with **Хочу перемен!**

## How it works

1. GitHub sends a `pull_request` `review_requested` webhook to the Kino webhook service on Cloud Run.
2. The service checks the `X-Hub-Signature-256` signature and keeps only requests for the Kino team.
3. A Cloud Tasks queue starts a Cloud Run job that checks out the pull request and runs the unmodified `claude` CLI as the orchestrator. Each sub-agent is built from the skills configured for it, read from the pull request's base branch so a pull request can't change its own reviewers.
4. The job posts the review through the Kino GitHub App and keeps the Claude Code session in Cloud Storage, so a reply to a comment resumes it.

Steps 1 to 3 exist so far, but the job only logs the request instead of reviewing it.

## Running it

Kino is one image, `ghcr.io/o2ba/kino:<version>`, published for every `v*` tag. It holds the `kino` binary, the `claude` CLI from Anthropic's signed apt repository, and git.

It needs a Cloud Tasks queue and a Cloud Run job to start reviews, so deploy it with the Terraform module below.

### `kino serve`

Receives GitHub webhook deliveries.

| Variable | Meaning |
| --- | --- |
| `KINO_WEBHOOK_SECRET` | The webhook secret set on the GitHub App. Required. |
| `KINO_REVIEW_TEAM` | Slug of the team that stands for Kino. Required. |
| `KINO_SUBAGENTS` | JSON object of sub-agents keyed by name: `{"<name>": {"skills": ["<dir>", ...]}}`. Required. |
| `KINO_QUEUE` | Cloud Tasks queue, `projects/<p>/locations/<r>/queues/<q>`. Required. |
| `KINO_REVIEW_JOB` | Cloud Run job that reviews, `projects/<p>/locations/<r>/jobs/<j>`. Required. |
| `KINO_INVOKER_SERVICE_ACCOUNT` | Service account each task starts the job as. Required. |
| `PORT` | Port to listen on. Defaults to `8080`. |

| Route | Response |
| --- | --- |
| `GET /healthz` | `204` |
| `POST /webhook` | `202` when the Kino team was requested, `204` for anything else, `401` for a bad signature |

Errors are JSON: `{"code": "invalid_signature", "message": "..."}`.

### `kino review`

Reviews one pull request. The queue starts it as a Cloud Run job execution with `KINO_REVIEW_REQUEST` set to the review request JSON, plus `KINO_SUBAGENTS` from the job.

## Deploying to Google Cloud

The Terraform module in `terraform/` deploys the webhook service to Cloud Run and pulls the image of its own version through an Artifact Registry mirror of GHCR. A module ref and an image tag always match.

1. Store the GitHub App's webhook secret in Secret Manager. The module only reads it, so the value never enters Terraform state.

   ```sh
   openssl rand -hex 32 | gcloud secrets create kino-webhook-secret --data-file=- --project my-project
   ```

2. Add the module and apply.

   ```hcl
   module "kino" {
     source = "github.com/o2ba/kino//terraform?ref=v0.1.0"

     project           = "my-project"
     webhook_secret_id = "kino-webhook-secret"

     subagents = {
       a11y = {
         skills = [
           ".claude/skills/accessibility-voiceover-specialist",
           ".claude/skills/accessibility-dynamic-type-specialist",
         ]
       }
       architecture = {
         skills = [".claude/skills/architecture-audit"]
       }
     }
   }
   ```

3. Set the GitHub App's webhook URL to the `webhook_url` output, and its secret to the value from step 1.

| Input | Default | Meaning |
| --- | --- | --- |
| `project` | | Google Cloud project. |
| `webhook_secret_id` | | Secret Manager secret holding the webhook secret. |
| `subagents` | | Map of sub-agent name to `{ skills }`. Skills are skill directories in your repository, read from the pull request's base branch. |
| `review_team` | `kino` | Slug of the team that stands for Kino. A GitHub App can't be requested as a reviewer, so a team does it. |
| `region` | `us-east4` | Region for Cloud Run and the image mirror. |
| `name` | `kino` | Prefix for every resource name. |
| `labels` | `{}` | Labels added to every resource. |
| `image` | this version of `ghcr.io/o2ba/kino` | Full image reference, to pin or use a fork. |
| `job` | `{ cpu = "2", memory = "4Gi", timeout = "1800s" }` | Resources and time limit for each review. |
| `max_instances` | `2` | Most webhook instances Cloud Run may start. |

Outputs: `webhook_url`, `image`, `service_account_emails`.

## Claude authentication

Kino runs Claude Code as published by Anthropic and accepts either credential:

| Credential | Variable | Get it with |
| --- | --- | --- |
| Claude subscription token | `CLAUDE_CODE_OAUTH_TOKEN` | `claude setup-token` |
| Anthropic API key | `ANTHROPIC_API_KEY` | [Claude Console](https://platform.claude.com/) |

A subscription token is for your own use on your own repositories. Teams and organizations should use an API key. See Anthropic's [authentication rules](https://code.claude.com/docs/en/legal-and-compliance#authentication-and-credential-use).
