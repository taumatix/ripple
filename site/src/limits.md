## Known bugs in v0.5.0

**DynamoDB counts dependents short** when many repositories register the same package for the
first time at once (36 of 150 on DynamoDB Local). The index itself is complete, but the counter
shards grow late until `ripple dynamodb recount` repairs the counts.

**`from-pseudo-versions` can propose a release that lacks your commit.** It compares publish
times only. The pull request says to check, and is never auto-merged.

**NuGet central package management:** when a project file's `PackageVersion Update` overrides a
version in `Directory.Packages.props`, ripple still edits the overridden line, which changes
nothing.

## Not tested against the real service

- **github.com.** Reading Action tags has run against it. Everything that needs an App token
  (opening pull requests, labels, issues, auto-merge, receiving webhooks, head polling) has only
  run against a stand-in written from GitHub's documentation.
- **GitHub Enterprise Server, Bitbucket Cloud, Bitbucket Data Center, Azure DevOps and AWS
  CodeCommit.**

Gitea, Forgejo, GitLab, Gerrit and SCM-Manager run against real servers in ripple's CI; each
host's page under [docs](https://github.com/taumatix/ripple/tree/v0.5.0/docs) lists what that
does not cover.

Try it on a repository where a wrong pull request costs you little.

## Updates you might expect and will not get

- **The first scan proposes only the newest release.** If `m/v2` exists and you are on `m` v1.0,
  you get the major bump and no pull request for v1.2. If that repository ignores majors, you get
  nothing until v1 releases again.
- **A dependency pinned to a commit** (a pseudo-version) is left alone unless you opt in.
- **Prereleases** are not proposed to a dependency on a release.
- **A missed push webhook** on Bitbucket or Azure DevOps leaves the index stale until another
  push. The other hosts are also polled for moved default branches.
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
