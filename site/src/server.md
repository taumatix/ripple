## Commands

| Command | What it does |
|---|---|
| `ripple serve` | Run the server. |
| `ripple config validate [FILE]` | Check a repository file. Exit 1 if invalid. |
| `ripple config validate --server` | Check the environment. |
| `ripple config example` | Print a valid repository file. |
| `ripple events list` | Show webhook events ripple gave up on. |
| `ripple events requeue ID` or `--all` | Try them again; a running server notices within 30 seconds. |
| `ripple events purge [AGE]` | Delete dead events older than `AGE` (default 30d, `0` for all). |
| `ripple events jobs REPO` | List the failed updates of a repository. |
| `ripple events requeue-job KEY` | Make a failed update pending again. |
| `ripple dynamodb check-counts`, `recount`, `backfill-failed-jobs` | Maintenance of a DynamoDB table. |
| `ripple version` | Print the version. |

The `events` and `dynamodb` commands read the database directly, so run them with the server's
store variables. Without `RIPPLE_STORE` they look at an empty in-memory store and report
`no dead events`.

## Required variables

| Variable | Meaning |
|---|---|
| `RIPPLE_GITHUB_APP_ID` | The App's id. |
| `RIPPLE_GITHUB_KEY_FILE` | Path to its private key. |
| `RIPPLE_WEBHOOK_SECRET` | Its webhook secret. |

All three are required even if you only use another code host. Every other variable is optional.
`ripple config validate --server` prints the whole list when something is wrong.

## Limits for all repositories

| Variable | Default | Meaning |
|---|---|---|
| `RIPPLE_MINIMUM_RELEASE_AGE` | `3d` | Shortest cooldown. A repository can only raise it. |
| `RIPPLE_OPEN_PR_LIMIT` | `5` | Open pull requests per repository. A repository can only lower it. |
| `RIPPLE_ALLOW_AUTOMERGE` | `true` | `false` forbids auto-merge everywhere. |
| `RIPPLE_MAX_FILES` | `100000` | A larger repository is skipped with a warning. |
| `RIPPLE_MAX_DEPENDENCIES` | `5000` | As above, for dependencies. |
| `RIPPLE_MAX_BACKFILL` | `10` | Updates one scan creates for newly seen dependencies; the rest wait for the next scan. |
| `RIPPLE_WORKERS` | `4` | Repositories updated at once. |

## Sources

| Variable | Default |
|---|---|
| `RIPPLE_FEED_URL` | `https://index.golang.org` |
| `RIPPLE_FEED_INTERVAL` | `1m` |
| `RIPPLE_GOPROXY` | `https://proxy.golang.org` |
| `RIPPLE_GOPROXY_USER`, `RIPPLE_GOPROXY_TOKEN` | none; for a private proxy over https |
| `RIPPLE_GOSUMDB` | the `go` command's own |
| `RIPPLE_REGISTRY_AUTH_FILE` | none; a Docker `config.json` for private image registries |
| `RIPPLE_OSV` | `false`; see [security updates](/guides/#get-security-updates-sooner) |

Configured URLs must be `https`. Plain `http` is accepted for loopback addresses only.
Repository files cannot set any URL.

## Store

| `RIPPLE_STORE` | Needs | Use |
|---|---|---|
| `memory` (default) | nothing | Trials. A restart forgets everything. |
| `postgres` | `RIPPLE_POSTGRES_DSN` | Tables are created at start. |
| `dynamodb` | AWS credentials and region; `RIPPLE_DYNAMODB_TABLE` (default `ripple`) | The table is created at start. |

Several servers can share a Postgres or DynamoDB store. One of them polls each source, and a
lease keeps two from working on the same repository. Set `RIPPLE_REPLICA` to name them in logs;
see [docs/replicas.md](https://github.com/taumatix/ripple/blob/v0.5.0/docs/replicas.md).

## Isolating builds

`RIPPLE_SANDBOX` confines the `go` and `git` commands that touch a checkout. The default is
`none`.

| Value | Platform | Notes |
|---|---|---|
| `docker`, `podman` | Linux, macOS | Needs `RIPPLE_CONTAINER_IMAGE`, an image with `go` and `git`. |
| `container` | macOS 26, Apple silicon | Apple's runtime; needs the image too. |
| `seatbelt` | macOS | Uses `sandbox-exec`. |
| `bwrap`, and `auto` on Linux | Linux | Needs bubblewrap and permission to create user namespaces. The container image does not include it. |

What each confines is described in
[docs/sandbox.md](https://github.com/taumatix/ripple/blob/v0.5.0/docs/sandbox.md).

## Other code hosts

A host is off until its variables are set. Its webhooks go to `/webhook/<name>`, and its
repositories are stored as `<name>:path`. Gitea, Forgejo, GitLab, Gerrit and SCM-Manager run
against real servers in ripple's CI. **GitHub Enterprise Server, Bitbucket Cloud, Bitbucket Data
Center, Azure DevOps and CodeCommit have not been run against the real service.** Read a host's
page before relying on it.

| Host | `<name>` | Turned on by | Auto-merge |
|---|---|---|---|
| [GitHub Enterprise Server](https://github.com/taumatix/ripple/blob/v0.5.0/docs/platform-github-enterprise.md) as the only GitHub | none | `RIPPLE_GITHUB_ENTERPRISE_URL` | where it has it |
| A second GitHub | `ghes` | `RIPPLE_GHES_URL` and App settings | where it has it |
| [GitLab](https://github.com/taumatix/ripple/blob/v0.5.0/docs/platform-gitlab.md) | `gitlab` | `RIPPLE_GITLAB_TOKEN` | yes |
| [Gitea, Forgejo](https://github.com/taumatix/ripple/blob/v0.5.0/docs/platform-gitea.md) | `gitea` | `RIPPLE_GITEA_URL` | yes |
| [Bitbucket Cloud](https://github.com/taumatix/ripple/blob/v0.5.0/docs/platform-bitbucket.md) | `bitbucket` | `RIPPLE_BITBUCKET_TOKEN` | only with a merge queue |
| [Bitbucket Data Center](https://github.com/taumatix/ripple/blob/v0.5.0/docs/platform-bitbucketserver.md) | `bitbucket-server` | `RIPPLE_BITBUCKET_SERVER_URL` | yes |
| [Azure DevOps](https://github.com/taumatix/ripple/blob/v0.5.0/docs/platform-azuredevops.md) | `azuredevops` | `RIPPLE_AZUREDEVOPS_ORG`, `_PAT` | yes |
| [Gerrit](https://github.com/taumatix/ripple/blob/v0.5.0/docs/platform-gerrit.md) | `gerrit` | `RIPPLE_GERRIT_URL` | no |
| [AWS CodeCommit](https://github.com/taumatix/ripple/blob/v0.5.0/docs/platform-codecommit.md) | `codecommit` | `RIPPLE_CODECOMMIT_REGIONS` | no |
| [SCM-Manager](https://github.com/taumatix/ripple/blob/v0.5.0/docs/platform-scmmanager.md) | `scm-manager` | `RIPPLE_SCMMANAGER_TOKEN` | no |

## HTTP endpoints

| Path | Answers |
|---|---|
| `POST /webhook`, `POST /webhook/<name>` | 202 when stored, 401 for a bad signature, 503 when the backlog is full. |
| `GET /healthz` | 200. |
| `GET /replica` | JSON: replica name, which sources it polls, dead event count. No authentication, so do not expose it. |
| `GET /metrics` | Prometheus text, only with `RIPPLE_METRICS=true`. `RIPPLE_METRICS_TOKEN` requires a bearer token. |

Proxy only the webhook paths to the internet.

## When something fails

- **A webhook event** is tried 3 times, then kept as dead for 30 days. See `ripple events list`.
- **An update** is tried 5 times with growing delays, then marked failed. See
  `ripple events jobs REPO`. A rate limit from the host does not count as an attempt.
- **An unsafe checkout** fails at once: a `go.mod`, `go.sum`, `go.work` or `.go` file that is a
  symbolic link, or a `replace` pointing outside the repository.
- **A full backlog** (`RIPPLE_EVENT_BACKLOG`, 10000, or 1000 per installation) answers 503.
  GitHub does not retry by itself; redeliver from the App's *Recent Deliveries* page.
