# Kino

AI code reviewers you request like teammates, self-hosted on Cloud Run.

Each reviewer is a GitHub team backed by its own GitHub App and one or more skills in your repository. Request the team as a reviewer on a pull request and Kino runs Claude Code with that reviewer's skills, read from the pull request's base branch, then posts one review as that reviewer. Reply to one of its comments and it answers with the reasoning it had when it wrote it.

A review that asks for changes opens with **Хочу перемен!**

## How it works

1. GitHub sends a `pull_request` `review_requested` webhook to the Kino webhook service on Cloud Run.
2. The service checks the `X-Hub-Signature-256` signature, reads which team was requested, and ignores teams that aren't configured reviewers.
3. A Cloud Tasks queue starts a Cloud Run job that checks out the pull request and runs the unmodified `claude` CLI with the reviewer's skills.
4. The job posts the review through the reviewer's GitHub App and keeps the Claude Code session in Cloud Storage, so a reply to a comment resumes it.

Only steps 1 and 2 exist so far.

## Running it

Kino is one image, `ghcr.io/o2ba/kino:<version>`, published for every `v*` tag. It holds the `kino` binary, the `claude` CLI from Anthropic's signed apt repository, and git.

```sh
docker run -p 8080:8080 \
  -e KINO_WEBHOOK_SECRET=... \
  -e KINO_REVIEWERS='{"accessibility":{"app_id":123456,"skills":[".claude/skills/voiceover"]}}' \
  ghcr.io/o2ba/kino:v0.1.0 serve
```

Without Docker:

```sh
KINO_WEBHOOK_SECRET=... KINO_REVIEWERS='{...}' go run ./cmd/kino serve
```

### `kino serve`

Receives GitHub webhook deliveries.

| Variable | Meaning |
| --- | --- |
| `KINO_WEBHOOK_SECRET` | The webhook secret set on the GitHub App. Required. |
| `KINO_REVIEWERS` | JSON object of reviewers keyed by team slug: `{"<slug>": {"app_id": 123, "skills": ["<dir>", ...]}}`. Required. |
| `PORT` | Port to listen on. Defaults to `8080`. |

| Route | Response |
| --- | --- |
| `GET /healthz` | `204` |
| `POST /webhook` | `202` when a configured reviewer team was requested, `204` for anything else, `401` for a bad signature |

Errors are JSON: `{"code": "invalid_signature", "message": "..."}`.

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

     reviewers = {
       a11y-guard = {
         app_id = 123456
         skills = [
           ".claude/skills/accessibility-voiceover-specialist",
           ".claude/skills/accessibility-dynamic-type-specialist",
         ]
       }
     }
   }
   ```

3. Set the GitHub App's webhook URL to the `webhook_url` output, and its secret to the value from step 1.

| Input | Default | Meaning |
| --- | --- | --- |
| `project` | | Google Cloud project. |
| `webhook_secret_id` | | Secret Manager secret holding the webhook secret. |
| `reviewers` | | Map of team slug to `{ app_id, skills }`. Skills are skill directories in your repository, read from the pull request's base branch so a pull request can't change its own reviewer. |
| `region` | `us-east4` | Region for Cloud Run and the image mirror. |
| `name` | `kino` | Prefix for every resource name. |
| `labels` | `{}` | Labels added to every resource. |
| `image` | this version of `ghcr.io/o2ba/kino` | Full image reference, to pin or use a fork. |
| `max_instances` | `2` | Most webhook instances Cloud Run may start. |

Outputs: `webhook_url`, `image`, `service_account_emails`.

## Claude authentication

Kino runs Claude Code as published by Anthropic and accepts either credential:

| Credential | Variable | Get it with |
| --- | --- | --- |
| Claude subscription token | `CLAUDE_CODE_OAUTH_TOKEN` | `claude setup-token` |
| Anthropic API key | `ANTHROPIC_API_KEY` | [Claude Console](https://platform.claude.com/) |

A subscription token is for your own use on your own repositories. Teams and organizations should use an API key. See Anthropic's [authentication rules](https://code.claude.com/docs/en/legal-and-compliance#authentication-and-credential-use).
