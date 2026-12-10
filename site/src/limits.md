## Known bugs in v0.4.0

**A compiled binary lands in the pull request.** When a repository's only package is
`package main`, the verification `go build ./...` writes the executable into the checkout, and
ripple commits it with the update. Add it to `.gitignore` before installing the App:

```text
/mytool
```

The fix is on `main` and not yet released.

**`RIPPLE_SANDBOX=bwrap` does not work,** and neither does `auto` on Linux, which picks it. Use
`docker` or `podman`. The fix is not yet released.

**On Gitea and Forgejo, labels that do not exist are dropped** rather than created. Fixed on
`main`, not yet released.

**`RIPPLE_REGISTRY_HUB_NEWEST` saves nothing.** It always falls back to the ordinary registry
list, with correct results. Fixed on `main`, not yet released.

## Not tested against the real service

- **github.com.** Reading Action tags has run against it. Everything that needs an App token
  (opening pull requests, labels, issues, auto-merge, receiving webhooks) has only run against a
  stand-in written from GitHub's documentation.
- **Every other code host,** as of v0.4.0.

Try it on a repository where a wrong pull request costs you little.

## Updates you might expect and will not get

- **The first scan proposes only the newest release.** If `m/v2` exists and you are on `m` v1.0,
  you get the major bump and no pull request for v1.2. If that repository ignores majors, you get
  nothing until v1 releases again.
- **A dependency pinned to a commit** (a pseudo-version) is left alone unless you opt in.
- **Prereleases** are not proposed to a dependency on a release.
- **A missed push webhook** leaves the index stale until another push. v0.4.0 does not poll
  GitHub for changes.
- **Other ecosystems** skip version forms they cannot rewrite with certainty, such as many ranges.
  `setup.py` is never read.

## Security

ripple runs `git` and `go` on repository content, and **by default there is no operating system
sandbox**. It scrubs the environment, keeps the installation token out of builds, and refuses
checkouts with symlinked Go files or `replace` paths that leave the repository. None of that
contains a malicious dependency or a toolchain bug.

Run it as an unprivileged user, in a container with a read-only root filesystem and a writable
work directory, with network access to your code host and the module services only, and no
credentials beyond its own. Or turn on [build isolation](/server/#isolating-builds).

## Versions

ripple is beta. Before 1.0 the command line may change in a minor release. Deprecated
configuration is announced in
[MIGRATION.md](https://github.com/taumatix/ripple/blob/main/MIGRATION.md) and warned about before
it is removed. The Go packages are all internal, so there is no library API.

## What it is built against

The module index format and the GitHub REST API version `2026-03-10`, along with each registry's
API, are pinned with the date they were last checked in
[UPSTREAM.md](https://github.com/taumatix/ripple/blob/main/UPSTREAM.md).
