## Check a file before you push it

```sh
ripple config validate            # reads .ripple.yaml in the current directory
```

```text
invalid .ripple.yaml:
  - line 4: unknown key "automerg" in updates[0] (did you mean "automerge"?)
```

A file that does not parse stops all updates for that repository until it is fixed. The server
logs `invalid repo config; no updates until fixed`; an existing dependency dashboard also shows
the error.

## Slow updates down

```yaml include=site/examples/schedule.ripple.yaml
```

- `cooldown` counts from the release time. It can only be longer than the server's minimum.
- `schedule` is the window in which pull requests open. When `from` is later than `to` the window
  wraps past midnight, and `days` is matched against the date at that moment: the file above is
  open on Monday and Tuesday before 05:00 and from 22:00.
- `open-pull-requests-limit` can only be lower than the server's. Updates over the limit wait.

## Ignore, group and auto-merge

```yaml include=site/examples/filter.ripple.yaml
```

In `dependency` and `patterns`, `*` matches any characters, including `/`.

`automerge` takes `patch`, `minor` (which includes patch) or `major` (everything). It asks GitHub
to merge once the repository's own rules are met, so auto-merge has to be enabled in the
repository settings. If GitHub refuses, ripple logs a warning and leaves the pull request open. A
draft is never merged.

## Handle a major version

A Go major version is a new module path (`/v2`, `/v3`, `gopkg.in/x.v3`). ripple treats them as
one line, so a release of v3 reaches repositories still on v1 or v2. The pull request:

- rewrites `go.mod` and the import paths in Go files, including tests and build-tagged files;
  comments and string constants stay;
- runs `go mod tidy`, `go build ./...` and `go vet ./...`, and opens as a draft with the compiler
  output if any of them fails.

Code that no longer compiles against the new API is yours to fix on that branch. Once you commit
to it, ripple will not close it.

To refuse majors, ignore them:

```yaml
    ignore:
      - dependency: "*"
        update-types: [major]
```

Read [how that interacts with the first scan](/limits/#updates-you-might-expect-and-will-not-get)
before you do.

## Replace an older pull request

When a newer version of a module gets its own pull request, ripple closes the older one with a
comment that points to the new one. It leaves alone any pull request a person has committed to,
reviewed, commented on or renamed, and it never deletes the branch. Set
`close-superseded-pull-requests: false` to keep them all.

## See what is waiting

With `dependency-dashboard: true`, ripple keeps one issue labelled `ripple`:

```markdown
# Dependency dashboard

ripple keeps this issue up to date. It is a report: edits to it are undone, and it is rewritten when the lists below change.

## Deferred (2)

Waiting for a cooldown, a schedule window or a retry.

- `example.com/lib` `v1.1.0` until 2026-12-17 18:51 UTC
- `example.com/lib` `v1.2.0` until 2026-12-17 18:51 UTC
```

The App needs the Issues permission and the repository needs issues turned on.

## Get security updates sooner

Set `RIPPLE_OSV=true` on the server. ripple then reads Go advisories from
[OSV](https://osv.dev) every ten minutes. For a repository on an affected version it proposes the
fixed release without waiting for any cooldown, titled `[security] Update ...` and labelled
`security`. Ignore rules, schedule, groups and the open pull request limit still apply, unless
the repository says otherwise:

```yaml include=site/examples/security.ripple.yaml
```

Older advisories count too: when a scan meets a dependency it has not checked yet, ripple asks
OSV about that version. The full rules are in
[docs/osv.md](https://github.com/taumatix/ripple/blob/v0.4.0/docs/osv.md).

## Update more than Go modules

Without `updates`, a repository gets `gomod`. Once you write the list, only what is in it is
updated.

```yaml include=site/examples/ecosystems.ripple.yaml
```

| `ecosystem` | Reads | Details |
|---|---|---|
| `gomod` | `go.mod` | this page; [toolchain lines](https://github.com/taumatix/ripple/blob/v0.4.0/docs/go-toolchain.md) |
| `github-actions` | workflow and action files | [docs](https://github.com/taumatix/ripple/blob/v0.4.0/docs/github-actions.md) |
| `docker` | Dockerfiles, Compose, Kubernetes, Kustomize, Helm values | [docs](https://github.com/taumatix/ripple/blob/v0.4.0/docs/docker.md) |
| `npm` | `package.json` | [docs](https://github.com/taumatix/ripple/blob/v0.4.0/docs/npm.md) |
| `cargo` | `Cargo.toml` | [docs](https://github.com/taumatix/ripple/blob/v0.4.0/docs/cargo.md) |
| `pip` | requirements files, `pyproject.toml`, `Pipfile`, `setup.cfg` | [docs](https://github.com/taumatix/ripple/blob/v0.4.0/docs/pip.md) |
| `helm` | `Chart.yaml`, `requirements.yaml` | [docs](https://github.com/taumatix/ripple/blob/v0.4.0/docs/helm.md) |
| `bundler` | `Gemfile` | [docs](https://github.com/taumatix/ripple/blob/v0.4.0/docs/bundler.md) |
| `composer` | `composer.json` | [docs](https://github.com/taumatix/ripple/blob/v0.4.0/docs/composer.md) |
| `nuget` | project files, `Directory.Packages.props` | [docs](https://github.com/taumatix/ripple/blob/v0.4.0/docs/nuget.md) |
| `maven` | `pom.xml` | [docs](https://github.com/taumatix/ripple/blob/v0.4.0/docs/maven.md) |
| `terraform` | `*.tf` | [docs](https://github.com/taumatix/ripple/blob/v0.4.0/docs/terraform.md) |

Each reads only the version forms it can rewrite with certainty and skips the rest, so check the
linked page for your style of pinning. Only Go modules come from a release feed. The others are
found by polling their registry for the packages your repositories use. npm and Helm publish no
release date ripple can use, so their cooldown starts when it first sees a version.

## Track a Go module version in another file

A `regex` entry follows a Go module's releases and edits a version written anywhere:

```yaml include=site/examples/regex.ripple.yaml
```

Each pattern is RE2 with a `(?P<version>...)` group, and either a `(?P<name>...)` group or a fixed
`package`.
