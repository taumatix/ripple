## What you need

- A host that GitHub can reach over HTTPS. ripple serves plain HTTP, so put a reverse proxy or
  load balancer in front of it to terminate TLS.
- To run the binary: `git` and `go` on its `PATH`. ripple needs Go to verify updates. The
  container image carries both.
- Permission to create a GitHub App on the account or organisation that owns the repositories.
- Postgres or DynamoDB, for anything beyond a trial.

ripple runs `go build` and `go vet` on the repositories it updates. Give it a machine or
container with nothing else on it worth reading, and see [security](/limits/#security).

## Install

```sh
go install github.com/taumatix/ripple/cmd/ripple@latest
ripple version
```

For v0.4.0 that prints `ripple v0.4.0`. The module asks for Go 1.27.1; an older `go` command
downloads it unless `GOTOOLCHAIN` is `local`.

There are two other ways to get the same release:

- the image `ghcr.io/taumatix/ripple:v0.4.0` (the tag has the `v`, and there is no `latest`);
- archives for Linux, macOS and Windows with `SHA256SUMS` on the
  [release page](https://github.com/taumatix/ripple/releases/tag/v0.4.0).

## Create the GitHub App

In GitHub, create an App with:

| Setting | Value |
|---|---|
| Webhook URL | `https://<your host>/webhook` |
| Webhook secret | a long random string, such as the output of `openssl rand -hex 32` |
| Repository permissions | Contents: read and write. Pull requests: read and write. Metadata: read |
| Events | Push and Repository |

GitHub sends installation events to every App without asking. The Repository event is how ripple
learns that a repository was renamed, archived, deleted or changed its default branch.

Two features need one more permission each: Issues (read and write) for the dependency
dashboard, and Workflows (read and write) for updating GitHub Actions.

Generate a private key and save the `.pem` file where only ripple can read it.

## Start the server

```sh
export RIPPLE_GITHUB_APP_ID=123456
export RIPPLE_GITHUB_KEY_FILE=/etc/ripple/app.pem
export RIPPLE_WEBHOOK_SECRET=...        # the secret you gave the App
export RIPPLE_STORE=postgres
export RIPPLE_POSTGRES_DSN='postgres://user:password@db:5432/ripple'

ripple config validate --server         # server configuration ok
ripple serve
```

ripple creates its tables at start and logs JSON to standard error, ending with a
`"msg":"listening"` line. It listens on `:8080` unless `RIPPLE_LISTEN` says otherwise.
`GET /healthz` answers 200. `config validate --server` checks the variables only; it does not
open the key file or the database.

With the container image:

```sh
docker run -p 8080:8080 \
  -v /etc/ripple/app.pem:/secrets/app.pem:ro \
  -e RIPPLE_GITHUB_APP_ID -e RIPPLE_WEBHOOK_SECRET \
  -e RIPPLE_STORE -e RIPPLE_POSTGRES_DSN \
  -e RIPPLE_GITHUB_KEY_FILE=/secrets/app.pem \
  ghcr.io/taumatix/ripple:v0.4.0
```

The container runs as user 10001, which has to be able to read the key file.

To try ripple without Postgres, leave out `RIPPLE_STORE`. State then lives in memory and a
restart forgets every repository until GitHub sends another event for it.

## Install the App on one repository

Start with one. Before installing, check whether its only package is `package main`. If so,
add the binary's name to `.gitignore`, because [v0.4.0 would commit it](/limits/#known-bugs-in-v040).

Install the App on that repository once the server is up. ripple clones it, reads its `go.mod`
files and asks the module proxy for newer versions, so you can get pull requests right away,
without waiting for a release. The log shows:

```json
{"level":"INFO","msg":"scanned","repo":"acme/api","dependencies":1}
{"level":"INFO","msg":"opened pull request","repo":"acme/api","pr":"https://github.example/acme/api/pull/1","jobs":1}
```

(Timestamps removed; the address is from a local stand-in for GitHub.)

If nothing opens, these are the usual reasons:

- the newest release is less than three days old, the server's default
  [minimum age](/server/#limits-for-all-repositories);
- everything is current;
- the delivery never arrived. Look under *Recent Deliveries* in the App settings, and redeliver
  it once the server answers.

Next, [control what gets proposed](/guides/).
