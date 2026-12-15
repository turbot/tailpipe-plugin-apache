# Threat model

This file says what the Tailpipe Apache plugin protects, where untrusted input or authority crosses into it,
and the control that holds at each crossing. A change that moves a boundary should change the control named
here in the same pull request, so a reviewer has something written to check it against. A test
(`threat_model_test.go`) fails when this file loses a boundary or when a control it names stops being true in the code.

## What the plugin is

A Tailpipe plugin: a Go binary that `tailpipe` starts as a local child process. It reads Apache access log
lines that `tailpipe` hands it, turns each into a row and hands the rows back. It makes no network call, runs no
shell command and holds no credential.

## Assets

| Asset | Why it matters |
| --- | --- |
| The published plugin binaries and the OCI image on GHCR | Users run them on their own machines with the rights of their own `tailpipe`. A tampered release runs as the user. |
| The release App's private key, and the other named secrets of the shared release workflows | They let a workflow cut a tag, a GitHub Release and a publish. The repo's workflows read them as secrets without a protected environment, so any workflow in the repo can be handed them; the release call names the ones it takes (see boundary 4). |
| Users' log data | Access logs hold client IP addresses, usernames, request URIs, referers and user agents. The plugin must not send them anywhere or let a line change what the plugin does. |

## Boundaries and their controls

### 1. Access log fields, shaped by HTTP clients

**Boundary.** Anyone who can send an HTTP request to the Apache server chooses the request line, the referer, the
user agent and the user name that end up in a log line. Apache escapes quotes and control characters in these
fields, but the plugin does not rely on that for its own safety.

**Controls.**

- Every line is parsed by a Go regular expression (RE2): it runs in time linear in the line, so no crafted line
  makes parsing slow, and a line that does not match is an error for that line (the SDK's regex mapper), never a guess.
- The default and the `common` and `combined` layouts are anchored at the start of the line, and the default
  layout at both ends. Fields are cut with character classes (`[^ ]*`) or Apache's own quoting rule
  (`(?:\\.|[^"\\])*`), so one field cannot run into the next.
- The captured values are data. They are held as strings in the row, typed by the table schema, and used for
  nothing else: the plugin never evaluates them, builds a command, a path or a query from them, or fetches a URL
  from them.
- `EnrichRow` skips an address, user name or timestamp that is `-` (Apache's empty value), and a timestamp that
  does not parse fails that row alone.

**Residual risk.** Log lines are stored as the clients sent them (within Apache's escaping). Whatever later
reads the data, such as a dashboard, must treat the columns as untrusted text.

### 2. The operator's custom layout

**Boundary.** A user can write their own `format` with a `layout` in their local Tailpipe configuration. The
plugin turns that layout (Apache `LogFormat` tokens and an optional strftime time format) into a regular
expression. The layout comes from the user's own machine, so it is trusted as configuration but still must not
be able to break the parser or the process.

**Controls.**

- Literal text in the layout is quoted with `regexp.QuoteMeta`, so a dot, a bracket or a star in the layout
  matches itself and is never a pattern.
- Only the tokens in the plugin's token table are accepted. A token the layout parser recognises (a `%` followed by a
  letter, or `%<`, `%>` or `%{...}` and a letter) that is not in the table is refused with an error
  (`unsupported token in format`) before any line is read. Any other text stays quoted literal text.
- The converted layout is anchored at the start of the line, and the result is compiled by Go's RE2 engine, which
  rejects a pattern it cannot compile.

**Residual risk.** The text inside `%{...}t` is a strftime time format and is turned into a pattern by its own
table, not quoted. It comes from the same local configuration, so it is trusted to the same degree as the rest of
the file.

### 3. The go-plugin channel to `tailpipe`

**Boundary.** `tailpipe` starts the plugin and talks to it over HashiCorp go-plugin gRPC, on a local socket the SDK
sets up.

**Controls.**

- The channel is local to the machine and to the user who runs `tailpipe`. The plugin's own code opens no
  listening port and makes no outbound connection. (The SDK's profiling mode, switched on only by the
  `TAILPIPE_PPROF` variable, listens on `localhost`.)
- The plugin reads only the artifacts (files) `tailpipe` gives it, as the user's own configuration says.
- The wire format and the handshake belong to the Tailpipe plugin SDK, which the plugin pins in `go.mod`;
  dependency updates, including security fixes, come through pull requests.

**Residual risk.** A process that can already run as the same user can talk to the socket. That is outside what
the plugin defends: such a process can read the same logs directly.

### 4. The tag-triggered publish and the shared Shipyard release workflows

**Boundary.** A pushed `v*` tag publishes the plugin to GHCR. The release itself (the gate, the tag, the GitHub
Release and the merge-back) runs centrally in the Shipyard release workflows, as the hub's release App.

**Controls.**

- The publish workflow (`.github/workflows/registry-publish.yml`) calls the shared workflow pinned to a commit
  of `turbot/steampipe-workflows`, not a moving branch, so it runs reviewed code. It passes no secret: it uses
  only the job's own `GITHUB_TOKEN` with `contents: read` and `packages: write`.
- The tag is made by the release App, and the Shipyard release workflow runs a push or a dispatch only for named
  actor ids or a non-bot actor, and only when the triggering actor is the actor or not a bot. It starts with
  `permissions: {}` and grants each job only the rights it needs.
- The release workflow passes its secrets by name (`RELEASE_APP_PRIVATE_KEY` and the other names listed in the
  file), never by `secrets: inherit`. The plugin holds no key and no `release` environment of its own.
- Pull requests run the `test-pr` workflow, with `contents: read`, no secret, `persist-credentials: false` and
  actions pinned to a full commit. The candidate test of a release branch also uses no secret and no
  environment, and publishes nothing.
- `shipyard-pr.yml` runs on `pull_request_target` and on a slash comment on a pull request, so it does start for any
  pull request. Its rights are the ones listed in the file (`pull-requests`, `issues`, `statuses` and `actions`
  write, `id-token` write); what the shared workflow it calls does with them is decided in that repository, not here.
- `.goreleaser.yml` builds with cgo off, and `test-pr` and the candidate test check that the Linux binaries are
  static and built with the Go version that `go.mod` pins.
- `shipyard-release.yml` and `shipyard-pr.yml` are identical in every repo and are not edited here.

**Residual risk.**

- `add-issue-to-project.yml`, `sync-labels.yml` and `stale.yml` call shared workflows from
  `turbot/steampipe-workflows` at `@main`, so they follow whatever `main` of that repository becomes. The first
  also passes `secrets: inherit`, which hands that workflow every secret the repo can read, the release App key
  included, on each opened issue. They run on issue events and on a schedule, never on code from a pull request.
- `shipyard-pr.yml` and `shipyard-release.yml` call `turbot/shipyard-workflows` at the `@v0` tag, which moves, and the
  release call hands its named secrets to that code. `shipyard-pr.yml` has no actor gate on any trigger, and
  `shipyard-release.yml` gates only its push and dispatch runs.

### 5. Agent runs

**Boundary.** Automated agents (the fleet) work issues and pull requests in this repo. They read issue text and
log samples, which are untrusted, and they hold the rights of their own token.

**Controls.**

- Guard hooks in `.claude/settings.json` stop a run from removing a human hold label and, when `FLEET_CHECKOUT` is
  set, from editing outside its own checkout. They act only where the fleet's scripts are installed.
- The gate manifest (`.claude/fleet/gates.yml`) lists commands a run may never run (`never_run`): releases and
  tags, `goreleaser`, `make`, `tailpipe collect` and the plugin install commands, the web server's own binaries and
  `go clean`.
- A run never pushes to a base branch and never merges. The paths in `merge.personPaths`
  (`.github/**`, `.claude/**`, `CLAUDE.md`, the epic design files and `.goreleaser.yml`) are merged only by a person,
  so a change to a workflow, a hook, a manifest or the release config is always read by one.
- A pull request needs the `test-pr` check to pass before it merges to `develop`.

## What counts as moving a boundary

Review a change against this file when it does any of the following, and update this file in the same pull request:

- loosens a layout so it stops being anchored, or replaces a character class with `.*`;
- adds an Apache token, or lets an unknown token through;
- starts to use a log value to make a command, a path, a query or a request;
- adds a network call, a listening port or a credential to the plugin;
- adds a secret to a workflow, uses `secrets: inherit`, widens a workflow's `permissions`, or points a shared
  workflow at a branch instead of a commit;
- removes a `never_run` line or a path from `merge.personPaths`.
