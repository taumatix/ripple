## One feed, then only the repositories that need it

A scheduled updater visits every repository and asks a registry about every dependency, whether
or not anything was released. ripple works from the release. It reads the Go module index once,
looks up which of your repositories import the module that just came out, and clones and updates
those. A release nobody imports costs nothing beyond reading its line in the feed.

You run it as one server, installed on your repositories as a GitHub App. Each Go update is
checked with `go mod tidy`, `go build ./...` and `go vet ./...` before the pull request opens.

## What a pull request looks like

This one is a major version bump whose new API broke the build, so ripple opened it as a draft,
labelled `major` and `breaking`. It came from ripple v0.4.0 running against a local stand-in for
GitHub with a made-up module:

````markdown
[major] Update example.com/lib/v2 to v2.0.0

| Package | From | To | Released | File |
|---|---|---|---|---|
| `example.com/lib` | `v1.0.0` | `v2.0.0` | 2026-01-01 00:00 UTC | `go.mod` |

**Breaking: major version update.** `example.com/lib` moves to `example.com/lib/v2`; go.mod and the import paths in the Go files were rewritten. Release notes: https://pkg.go.dev/example.com/lib/v2@v2.0.0

Opened by [ripple](https://github.com/taumatix/ripple) when the new version appeared in the module index. Configure it in `.ripple.yaml`.

## Verification failed

The import rewrite was applied but the module does not build. This pull request is a draft; it needs a human.

```
$ go build ./...   (in .)
# example.com/api
./app.go:5:37: undefined: lib.Hello

go build ./...: exit status 1
```
````

A repository needs no file to be updated. To change when and how, it adds a `.ripple.yaml`:

```yaml include=site/examples/first.ripple.yaml
```

## What it does not do

- It is not a hosted service. You run the server and give it an HTTPS address GitHub can reach.
- A repository's file cannot loosen the server's limits, and there are no shared presets or rule
  precedence.
- It has **not yet run against real github.com** with an App token. Its tests use a stand-in
  written from GitHub's documentation.
- In v0.4.0, a repository whose only package is `package main` gets the compiled binary committed
  into its Go update pull requests. [Add it to `.gitignore`](/limits/#known-bugs-in-v040) first.

[Getting started](/getting-started/) takes you from nothing to a first pull request.
