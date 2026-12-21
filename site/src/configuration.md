## The file

`.ripple.yaml` at the repository root. It is optional: without it, or with an empty one, ripple
updates the Go modules of the whole repository using the server's limits. Unknown keys are errors
that name the key and line.

v0.1.0 read `.github/ripple.yml`. That path still works and logs a deprecation warning; if both
files exist, `.ripple.yaml` is used and the other is ignored.

## Top level

| Key | Default | Meaning |
|---|---|---|
| `version` | `1` | Schema version. Only `1` exists. |
| `open-pull-requests-limit` | server's (5) | Most ripple pull requests open at once. Can only lower the server's. |
| `close-superseded-pull-requests` | `true` | Close ripple's own untouched pull request when a newer version gets one. |
| `backfill-new-dependencies` | `true` | When a scan finds a new Go dependency, propose the newest release without waiting for the next one. Up to 0.5.0, a newer major hides the update inside your current one. |
| `dependency-dashboard` | `false` | Keep an issue listing pending, deferred and failed updates. GitHub only. |
| `updates` | one `gomod` entry | What to update. |

## Every `updates` entry

| Key | Default | Meaning |
|---|---|---|
| `ecosystem` | required | `gomod`, `github-actions`, `docker`, `npm`, `cargo`, `pip`, `helm`, `bundler`, `composer`, `nuget`, `maven`, `terraform` or `regex`. |
| `directory` | `/` | This directory and everything below. The deepest matching entry wins. Not for `regex`. |
| `cooldown` | server's (`3d`) | Wait after a release: `3d`, `12h`, `90m`, `1d12h`. Can only be longer than the server's. |
| `schedule.days` | every day | Any of `mon` to `sun`. |
| `schedule.from`, `schedule.to` | all day | `"HH:MM"`, quoted. Set both or neither. |
| `schedule.timezone` | UTC | IANA name such as `Europe/Paris`. |
| `ignore[].dependency` | | Name or `*` pattern to leave alone. |
| `ignore[].update-types` | all | Ignore only these: `major`, `minor`, `patch`. |
| `groups.<name>.patterns` | | Dependencies that share one pull request. |
| `groups.<name>.update-types` | all | Group only these. |
| `automerge` | never | `patch`, `minor` or `major`. |

## `gomod` only

| Key | Default | Meaning |
|---|---|---|
| `go-toolchain` | off | `toolchain` keeps the `toolchain` line on supported patches; `directive` also raises the `go` line once its release is unsupported. [Details](https://github.com/taumatix/ripple/blob/v0.5.1/docs/go-toolchain.md). |
| `tidy` | `go mod tidy` output | `minimal` keeps existing `go.mod` requirements and `go.sum` lines and adds only what the update needs. |
| `directives` | plain `go run <pkg>` | `extended` also rewrites `go run pkg@version`, `go tool pkg` and `mockgen` import paths on a major bump. |
| `cgo` | `false` | Build with a C compiler during verification. |
| `private-modules` | none | Patterns (such as `example.com/team/*`) kept out of the public checksum database. At most 20; each must name a host. |
| `security-pseudo-versions` | `false` | Propose a commit when an advisory has no release that fixes it. |
| `security-from-pseudo-versions` | `false` | Move a dependency pinned to a commit onto the release that fixes its advisory. |
| `from-pseudo-versions` | `false` | Move a dependency pinned to a commit onto the first release made after it. |
| `security-bypass` | `[]` | What a security pull request may skip besides the cooldown: `open-pull-requests-limit`, `schedule`. |
| `security-bypass-severity` | any | Bypass only for `low`, `moderate`, `high` or `critical` advisories as listed. |
| `security-bypass-limit-per-advisory` | `0` (no cap) | Most pull requests one advisory may open over the limit. |

## `regex` only

| Key | Meaning |
|---|---|
| `files` | Glob patterns of files to read. Required. |
| `patterns` | RE2 expressions with a `(?P<version>...)` group. Required. |
| `package` | Go module path, when a pattern has no `(?P<name>...)` group. |

## `ripple config example`

The command prints a valid file to start from. In v0.5.1 it does not show every key, though its
comment lists all twelve managers and `regex`; the tables above are complete.
