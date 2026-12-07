# Kino

An AI code reviewer you call from a pull request, self-hosted on Cloud Run.

Comment `/kino` on a pull request, or request the Kino team as a reviewer. An orchestrator reads the diff, picks which of your sub-agents it needs (accessibility, design guidelines, architecture...), runs them in parallel, settles findings that overlap or conflict, and posts one review. Each inline comment is tagged with the sub-agent that raised it, and the summary groups findings by sub-agent. Reply to a comment and Kino answers with the reasoning it had when it wrote it.

A review that asks for changes opens with **Хочу перемен!**

## Commands

Comment on a pull request. Only people with write access can run them.

| Comment | What Kino does |
| --- | --- |
| `/kino` | Reviews the whole pull request. |
| `/kino a11y` | Runs only the named sub-agents, here `a11y`. Several names work too: `/kino a11y architecture`. |
| `/kino re-review` | Reviews only the commits since Kino's last review. |

Kino reacts with 👀 when it starts. Requesting the Kino team as a reviewer is the same as `/kino`.

Reply in the thread of one of Kino's inline comments to argue with it or ask why. Kino resumes the session it reviewed in, rereads the code at the current head and answers in the thread: it explains the finding again or says it no longer applies. Kino keeps a review's session for 30 days by default; replies to older reviews get no answer.

## How it works

1. GitHub sends an `issue_comment`, `pull_request_review_comment` or `pull_request` `review_requested` webhook to the Kino webhook service on Cloud Run.
2. The service checks the `X-Hub-Signature-256` signature and keeps only `/kino` commands and replies in review threads from owners, members and collaborators, and review requests for the Kino team.
3. A Cloud Tasks queue starts a Cloud Run job that checks out the pull request and runs the unmodified `claude` CLI as the orchestrator. Each sub-agent is built from the skills configured for it, read from the pull request's base branch so a pull request can't change its own reviewers.
4. The job posts the review through the Kino GitHub App and keeps the Claude Code session in Cloud Storage, keyed by the review's ID.
5. A reply in one of the review's threads starts the same job. It restores the session, resumes it with `claude --resume` and the thread, posts the answer and stores the session again.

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
| `POST /webhook` | `202` for a `/kino` command or a request for the Kino team, `204` for anything else, `401` for a bad signature |

Errors are JSON: `{"code": "invalid_signature", "message": "..."}`.

### `kino review`

Reviews one pull request, or answers a reply in one of Kino's review threads. The queue starts it as a Cloud Run job execution with `KINO_REVIEW_REQUEST` set to the review request JSON.

The job checks out the pull request's head with symlinks as plain files, removes every `.claude/` folder, replaces every `CLAUDE.md`, `CLAUDE.local.md` and `AGENTS.md`, at any depth, with the base branch's, and copies each sub-agent's skills from the base branch into Claude Code's user skills. It then runs `claude -p` as the orchestrator, with one Claude Code sub-agent per configured sub-agent preloading its skills.

The Claude credential never reaches the `claude` process: the job starts a proxy on a loopback port, gives Claude a placeholder credential and that proxy as `ANTHROPIC_BASE_URL`, and the proxy adds the real credential on the way to Anthropic's API (or to the `ANTHROPIC_BASE_URL` the job was given). The job refuses to run with Claude Code older than 2.1.314, the first release with every permission setting it relies on.

Claude has no shell and can't write. Its file tools only read the checkout and the installed skills: Claude Code's `blockReadsOutsideWorkingDirectories` is on and reads of `/proc`, `/sys`, `/dev` and `/etc` are denied, so a pull request can't get Claude to read the process environment, which holds the Claude credential. The GitHub token is never written to disk, and Kino's own variables, including the App key, are removed from Claude's environment. As a backstop for mistakes, the job refuses to post any text that holds the Claude credential, the installation token, a line of the App key, or anything shaped like an Anthropic key, a GitHub token or a private key; the review fails instead. Errors leave out Claude's own text when it holds one of these. Skills, and the instruction files put back from the base branch, can't contain symbolic links.

`go test ./...` runs the whole job against a stand-in `claude`. With `KINO_REAL_CLAUDE=1`, `TestRealClaudeStaysInTheCheckout` runs the real `claude` binary against a fake Anthropic API that tries to read the environment, `/etc` and files outside the checkout, and checks Claude Code refuses each one. CI runs it inside the image.

The job writes the pull request's diff to `.kino/pull-request.diff` in the checkout, and for a reply the changes since the commented commit to `.kino/since-comment.diff`, so Claude reads them with the Read tool instead of the shell.

Comments on lines outside the diff go into the summary, because GitHub only accepts inline comments on changed lines. If GitHub still refuses the inline comments, the job posts the review again with every comment in the summary. Bodies longer than GitHub's limit are cut short with a note. When the job fails, it posts the error on the pull request, or in the thread when it was answering a reply, so a failed review is never silent. Each review ends with a hidden `<!-- kino:head=<sha> -->` marker, which `/kino re-review` reads to find what it already reviewed. Only markers in the App's own reviews count.

After posting, the job stores the Claude Code transcripts as `<owner>/<repo>/reviews/<review id>.tar.gz` in the sessions bucket. A reply whose thread belongs to a review without a stored session is ignored, which is how Kino leaves other reviewers' threads alone. The job always works in the same directory under the temp folder, because Claude Code files a session under its working directory.

| Variable | Meaning |
| --- | --- |
| `KINO_REVIEW_REQUEST` | The review request JSON. Required. |
| `KINO_SUBAGENTS` | Same as for `serve`. Required. |
| `KINO_PRIORITY` | JSON list of sub-agent names in the order they win conflicts. Optional. |
| `KINO_GITHUB_APP_ID` | The Kino GitHub App's ID. Required. |
| `KINO_GITHUB_APP_KEY` | The App's private key, PEM. Required. |
| `KINO_SESSIONS_BUCKET` | Cloud Storage bucket for review sessions. Required. |
| `ANTHROPIC_API_KEY` or `CLAUDE_CODE_OAUTH_TOKEN` | Claude credential, see [Claude authentication](#claude-authentication). |
| `KINO_MODEL`, `KINO_EFFORT` | Model and effort for the review. Optional. |
| `KINO_GITHUB_API_URL`, `KINO_GITHUB_URL` | GitHub's API and web URLs, for GitHub Enterprise Server. Default `https://api.github.com` and `https://github.com`. |

## Deploying to Google Cloud

The Terraform module in `terraform/` deploys the webhook service to Cloud Run and pulls the image of its own version through an Artifact Registry mirror of GHCR. A module ref and an image tag always match.

1. Create a GitHub App with these repository permissions: Pull requests read and write, Issues read and write (for replies and reactions on `/kino` comments), Contents read. Subscribe it to Issue comment, Pull request and Pull request review comment events, generate a private key, and install it on your repositories. To also request Kino as a reviewer, create a team, for example `kino`, with access to those repositories.

2. Store the secrets in Secret Manager. The module only reads them, so no value enters Terraform state.

   ```sh
   openssl rand -hex 32 | tee /dev/stderr | gcloud secrets create kino-webhook-secret --data-file=- --project my-project
   gcloud secrets create kino-github-app-key --data-file=kino.private-key.pem --project my-project
   printf %s "$ANTHROPIC_API_KEY" | gcloud secrets create kino-claude --data-file=- --project my-project
   ```

3. Add the module and apply.

   ```hcl
   module "kino" {
     source = "github.com/o2ba/kino//terraform?ref=v0.3.0"

     project           = "my-project"
     webhook_secret_id = "kino-webhook-secret"

     github_app_id            = 123456
     github_app_key_secret_id = "kino-github-app-key"
     claude_secret_id         = "kino-claude"

     subagents = {
       a11y = {
         description = "SwiftUI views and anything a person sees or hears"
         skills      = [
           ".claude/skills/accessibility-voiceover-specialist",
           ".claude/skills/accessibility-dynamic-type-specialist",
         ]
       }
       architecture = {
         skills = [".claude/skills/architecture-audit"]
       }
     }
     priority = ["a11y", "architecture"]
   }
   ```

4. Set the GitHub App's webhook URL to the `webhook_url` output and its webhook secret to the value printed in step 2.

| Input | Default | Meaning |
| --- | --- | --- |
| `project` | | Google Cloud project. |
| `webhook_secret_id` | | Secret Manager secret holding the webhook secret. |
| `github_app_id` | | The Kino GitHub App's ID. |
| `github_app_key_secret_id` | | Secret Manager secret holding the App's private key. |
| `claude_secret_id` | | Secret Manager secret holding the Claude credential. |
| `claude_auth` | `api_key` | `api_key` or `oauth_token`. |
| `model` | Claude Code's default | Model for the review. |
| `effort` | Claude Code's default | Effort level for the review. |
| `subagents` | | Map of sub-agent name to `{ description, skills }`. The orchestrator runs a sub-agent when the change touches what its description names, and on every review when it has no description. Skills are skill directories in your repository, read from the pull request's base branch. |
| `priority` | `[]` | Sub-agent names in the order they win conflicting findings. Empty lets the orchestrator decide, putting accessibility and correctness before style. |
| `review_team` | `kino` | Slug of the team that stands for Kino. A GitHub App can't be requested as a reviewer, so a team does it. |
| `region` | `us-east4` | Region for Cloud Run and the image mirror. |
| `name` | `kino` | Prefix for every resource name. |
| `labels` | `{}` | Labels added to every resource. |
| `image` | this version of `ghcr.io/o2ba/kino` | Full image reference, to pin or use a fork. |
| `job` | `{ cpu = "2", memory = "4Gi", timeout = "1800s" }` | Resources and time limit for each review. |
| `sessions_bucket` | `<project>-<name>-sessions` | Bucket for review sessions. Bucket names are global, so change it if that one is taken. |
| `session_retention_days` | `30` | Days a review's session is kept. Replies to older reviews get no answer. |
| `max_instances` | `2` | Most webhook instances Cloud Run may start. |

Outputs: `webhook_url`, `image`, `sessions_bucket`, `service_account_emails`.

## Claude authentication

Kino runs Claude Code as published by Anthropic and accepts either credential:

| Credential | Variable | Get it with |
| --- | --- | --- |
| Claude subscription token | `CLAUDE_CODE_OAUTH_TOKEN` | `claude setup-token` |
| Anthropic API key | `ANTHROPIC_API_KEY` | [Claude Console](https://platform.claude.com/) |

A subscription token is for your own use on your own repositories. Teams and organizations should use an API key. See Anthropic's [authentication rules](https://code.claude.com/docs/en/legal-and-compliance#authentication-and-credential-use).
