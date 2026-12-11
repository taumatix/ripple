## From a repository to the index

When the App is installed, or a push to the default branch changes a file ripple reads, it clones
the repository and records which file requires which package at which version. That table,
read backwards, answers the one question a release raises: who uses this?

A webhook can get lost, so ripple also polls default branch heads (on github.com and GHES every
10 minutes) and scans a repository whose head moved. Bitbucket and Azure DevOps are not polled.

A Go module is indexed by its path without the major suffix, so a release of `.../v3` finds
repositories still on `.../v2`.

## From a release to a pull request

```text
GitHub webhook  ->  scan the repository  ->  index: repository, file, package, version
index.golang.org -> who imports it?      ->  one job per repository, package and version
                                         ->  cooldown, schedule, ignore, limit
                                         ->  clone, edit, tidy, build, vet, push, open
```

The feed is read from where ripple last stopped. On the very first start it begins at the current
time and does not replay history. Releases of packages nobody uses are not stored.

Jobs are keyed on repository, package and version, so seeing a release twice does not open two
pull requests. A job waiting for its cooldown or window stays queued and shows on the dashboard.

## Catching up on what the feed already passed

A repository that starts using a module hears nothing about releases made before. So when a scan
finds a new Go dependency, ripple looks for the newest version it has stored, including the next
three major versions, and asks the module proxy for modules it has never seen (at most 20 requests
per scan).

## What verification runs

For each module it edits, ripple runs `go mod tidy`, `go build ./...` and `go vet ./...` with an
emptied environment, toolchain downloads off, cgo off and modules fetched only from
`RIPPLE_GOPROXY`. It does not run your tests. Your CI on the pull request does that.

If the build fails the pull request opens as a draft with the output. Other ecosystems are edited
as text and not built.
