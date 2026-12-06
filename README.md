# Kino

AI code reviewers you request like teammates, self-hosted on Cloud Run.

Each reviewer is a GitHub team backed by its own GitHub App and a skill file in your repository. Request the team as a reviewer on a pull request and Kino runs Claude Code with that reviewer's skill, then posts one review as that reviewer. Reply to one of its comments and it answers with the reasoning it had when it wrote it.

A review that asks for changes opens with **Хочу перемен!**

## How it works

1. GitHub sends a `pull_request` `review_requested` webhook to the Kino webhook service on Cloud Run.
2. The service checks the `X-Hub-Signature-256` signature and reads which team was requested.
3. A Cloud Tasks queue starts a Cloud Run job that checks out the pull request and runs the unmodified `claude` CLI with the reviewer's skill.
4. The job posts the review through the reviewer's GitHub App and keeps the Claude Code session in Cloud Storage, so a reply to a comment resumes it.

Only steps 1 and 2 exist so far.

## Running it

Kino is one image, `ghcr.io/o2ba/kino:<version>`, published for every `v*` tag. It holds the `kino` binary, the `claude` CLI from Anthropic's signed apt repository, and git.

```sh
docker run -p 8080:8080 -e KINO_WEBHOOK_SECRET=... ghcr.io/o2ba/kino:v0.1.0 serve
```

Without Docker:

```sh
KINO_WEBHOOK_SECRET=... go run ./cmd/kino serve
```

### `kino serve`

Receives GitHub webhook deliveries.

| Variable | Meaning |
| --- | --- |
| `KINO_WEBHOOK_SECRET` | The webhook secret set on the GitHub App. Required. |
| `PORT` | Port to listen on. Defaults to `8080`. |

| Route | Response |
| --- | --- |
| `GET /healthz` | `204` |
| `POST /webhook` | `202` when a team review was requested, `204` for any other event, `401` for a bad signature |

Errors are JSON: `{"code": "invalid_signature", "message": "..."}`.

## Claude authentication

Kino runs Claude Code as published by Anthropic and accepts either credential:

| Credential | Variable | Get it with |
| --- | --- | --- |
| Claude subscription token | `CLAUDE_CODE_OAUTH_TOKEN` | `claude setup-token` |
| Anthropic API key | `ANTHROPIC_API_KEY` | [Claude Console](https://platform.claude.com/) |

A subscription token is for your own use on your own repositories. Teams and organizations should use an API key. See Anthropic's [authentication rules](https://code.claude.com/docs/en/legal-and-compliance#authentication-and-credential-use).
