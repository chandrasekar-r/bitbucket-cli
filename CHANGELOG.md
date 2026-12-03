# Changelog

All notable changes to `bb` are documented here. Dates are UTC. Versions follow [Semantic Versioning](https://semver.org).

---

## [Unreleased]

### Fixed

- **Authenticated HTTPS clones work on Windows.** `bb repo clone` handed credentials to git through a generated `#!/bin/sh` askpass helper. Git for Windows reduces a shebang to the interpreter's base name and then looks *that* name up on `PATH` — and a default Git for Windows install puts only `Git\cmd` on `PATH`, while `sh.exe` lives in `Git\bin` and `Git\usr\bin`, which are not on it. The helper could therefore not be executed, and the clone failed to authenticate outside Git Bash. The `bb` binary now serves as its own askpass helper, so the mechanism behaves identically on every platform. The access token still never reaches git's command line or the cloned repository's `.git/config`.

---

## [2.2.2] — 2026-12-03

### Security

- **A `config.yaml` in the working directory no longer hijacks bb's settings.** `bb` used to search the current directory for `config.yaml`; any repository you happened to be standing in could therefore override bb's configuration. The per-repository override is now the explicitly named `.bb.yaml`, and it may only set `default_workspace` and `git_protocol` — it can no longer redirect API traffic (and with it your access token) to another host.
- **The access token is no longer written into `.git/config` or into git's command line.** `bb repo clone` embedded the token in the clone URL, so git stored it in plaintext in the cloned repository's `.git/config` (which routinely gets committed or synced) and exposed it in `ps` output. Credentials are now supplied through `GIT_ASKPASS`.
- **AppleScript notifications no longer break out of their string literal.** The escape helper did not escape backslashes, so a backslash before a quote could terminate the literal early and turn the rest of the text into executable AppleScript.
- **`bb browse` no longer lets `cmd.exe` split the URL on Windows.** The URL was passed to `cmd /c start`, where an `&` in a branch name started a second command.

### Fixed

- **Account handles are read from Bitbucket's `nickname` field.** Bitbucket's account object has no `username` field, so every author, assignee, reporter and owner was rendered blank — and `bb status` classified *every* pull request as yours, because both sides of the comparison were empty. Existing token stores are backfilled automatically on the next `bb auth status`, `bb auth logout` or `bb auth switch`.
- **`bb workspace list` and `bb auth login` use the real endpoint.** `/2.0/workspaces` does not exist and answered 404; the workspace list lives under `/2.0/user/workspaces`.
- **`bb repo clone --ssh` and `bb repo create --clone` work.** The clone URL validator rejected Git's scp-like `git@host:path` syntax, so every SSH clone failed with `invalid clone URL`.
- **A rate-limited request with a body is retried.** The request body was streamed through a pipe that could only be read once, so a 429 on a POST or PUT failed with `io: read/write on closed pipe` instead of being retried.
- **`bb pr diff` reports failures instead of printing them.** A 404 response body was printed as if it were the diff, and the command exited successfully.
- **`bb pr review --request-changes` no longer destroys your approval.** The approval was removed before the review body was validated, so a missing `--body` deleted the approval without posting a review. Removing an approval that does not exist is now tolerated.
- **`bb pipeline list --branch` no longer hides runs.** The branch filter was applied after the `--limit` truncation, so a repository whose newest pipelines were on another branch reported no runs at all.
- **`bb batch` reports failures.** Per-repository errors are now attached to their repository and the command exits non-zero when any repository failed. Note that per-repository errors moved from stderr to stdout, so they stay with their repository in the report — redirect them separately only if you relied on the old split. The `{repo}` placeholder is now resolved from `BITBUCKET_REPO`, which `bb batch` sets but nothing read.
- **A refresh response without a refresh token no longer ends your session.** The stored refresh token was overwritten with an empty value, which made the next refresh impossible.
- **A corrupt `tokens.json` no longer locks you out.** `bb auth login` now repairs the file instead of failing on every write.
- **`bb auth logout` really logs you out.** It used to activate a randomly chosen remaining account.
- **`bb auth token` refuses to print an expired token**, and `bb auth status` and `bb auth token` now recognise `BITBUCKET_USERNAME` / `BITBUCKET_TOKEN` instead of reporting "not logged in".
- **`bb status --json` emits `[]` instead of `null`** for empty sections — `jq '.my_prs[]'` no longer fails — and its output order is now stable across runs.
- **`bb webhook update` and `bb project update` can clear a field** with an explicitly empty value, and `bb project create --private=false` creates a public project.
- **An alias can no longer shadow a built-in command**, and alias names keep their case between runs.
- **`bb snippet edit` no longer edits a random file** of a multi-file snippet, and `$EDITOR` set to whitespace no longer panics.
- **`bb pr create` no longer creates a pull request with an empty source branch**, and its fork prompt now names the actual upstream repository and acts on the answer correctly.
- **`bb pr checkout` reports the fetch failure** instead of checking out a stale local branch.
- **`bb pr merge --strategy` is validated**, and `bb pr view 0` is rejected instead of querying pull request 0.
- **API filter values are escaped**, so a quote in a branch name or search term can no longer break or inject a filter term.
- **Pagination stops on a repeating `next` link** instead of looping forever, API requests have a timeout, and `bb api --paginate` no longer drops `--header`.

---

## [2.2.1] — 2026-12-03

### Fixed

- **Bitbucket Cloud moved Git over SSH to `ssh.bitbucket.org`.** `bb` now understands the new hostname, and rewrites any clone URL that still points at the legacy `bitbucket.org` SSH host.
  - Workspace and repository are resolved from `git@ssh.bitbucket.org:workspace/repo.git` and `ssh://git@ssh.bitbucket.org/workspace/repo.git` remotes. Before this fix, every repo cloned with the new hostname failed with `no workspace found`.
  - `bb repo clone --ssh` and `bb repo view` report clone URLs on `ssh.bitbucket.org`.
  - Legacy `git@bitbucket.org:...` remotes keep working, so existing clones are not broken.
- **`bb repo clone --ssh` works again.** The clone URL validator rejected Git's scp-like SSH syntax (`git@host:path`), so every SSH clone failed with `invalid clone URL "...": first path segment in URL cannot contain colon`. The scheme allowlist still rejects unsafe schemes such as `ext::` and `file://`.

### Upgrade notes

Bitbucket refuses SSH connections to `bitbucket.org` after **December 10, 2026**, and brownouts that temporarily block the old host are already running. Point existing clones at the new host:

```bash
git remote set-url origin git@ssh.bitbucket.org:<workspace>/<repo>.git
```

HTTPS remotes are unaffected — they stay on `bitbucket.org`.

---

## [2.2.0] — 2026-06-14

### New commands

- **`bb pr checks`** — show commit/build statuses (pipelines, Jenkins, Sonar, etc.) for a pull request's source commit. Supports `--json`/`--jq` and a colored TTY table.
- **`bb search`** — search code (`bb search code <query>`) and repositories (`bb search repos <query>`) in the active workspace. Surfaces a friendly message when code search is disabled.
- **`bb status` v2** — dashboard now includes issues assigned to you and pipeline failures from the last 24 hours (in addition to open PRs and pending reviews).
- **`bb pr comment`** — now a subgroup: `add`, `list`, `reply`. Use `bb pr comment add` instead of `bb pr comment`.
- **`bb pr unapprove`** — remove your approval from a pull request.
- **`bb pr review`** — approve (`--approve`) or request changes (`--request-changes` with optional `--body`).
- **`bb browse`** — top-level context-aware browser opener (`--pr`, `--issue`, `--branch`, `--pipeline`, `--settings`, `--commits`).
- **`bb config`** — `get`, `set`, `list`, `edit` for CLI settings.
- **`bb alias`** — `set`, `list`, `delete` command shortcuts (expanded before Cobra parses args).
- **`bb variable`** — pipeline variables at workspace, repo, and deployment scopes; `env list`/`env create` for deployment environments.
- **`bb deploy-key`** — repository deploy key `list`, `add`, `view`, `delete`.
- **`bb ssh-key`** — user SSH key `list`, `add`, `delete`.

### Breaking changes

- **`bb pr comment`** is now `bb pr comment add` (subgroup). Update scripts accordingly.

### Upgrade notes

Pipeline variable and deploy-key commands may require additional OAuth scopes. Run `bb auth login` after upgrading if you see 403 errors.

---

## [0.4.0] — 2026-04-17

### New commands

- **`bb webhook`** — manage repository and workspace webhooks. Supports `list`, `view`, `create`, `update`, `delete`; defaults to repo scope via git context, `--workspace-only` for workspace-level hooks. The `--event` flag is repeatable and accepts comma-separated values (`--event repo:push,pullrequest:created`).
- **`bb runner`** — manage self-hosted Bitbucket Pipelines runners. Supports `list`, `view`, `create`, `disable`, `enable`, `delete`. Defaults to workspace scope, `--repo` for repo-level runners. `create` prints the one-time OAuth client credentials Bitbucket returns; these are shown **only once** — store them before closing the terminal.
- **`bb project`** — manage Bitbucket workspace projects (the container that holds repositories). Supports `list`, `view`, `create`, `update`, `delete`.
- **`bb auth switch [account]`** — switch between multiple stored Bitbucket accounts without running `bb auth logout` + `bb auth login`. Running with no argument lists the stored accounts with the active one marked.

### Enhancements

- **OAuth scope update** — the consent flow now requests `project:write`, `webhook`, `runner`, and `runner:write` in addition to the existing scopes. **After upgrading, run `bb auth login` once to pick up the new scopes** — tokens issued by earlier versions will return 403 on the new commands.
- **Account- and scope-aware error hint** — on a 403/404 response, `bb` now prints a targeted suggestion:
  - Multiple accounts stored → "Hint: you are signed in as `X`. If another account has access, try: `bb auth switch <other>`".
  - Single account + 403 → "Hint: this token may be missing a required scope. Run: `bb auth login`".
- **Typed HTTP errors** — `pkg/api` now returns `*api.HTTPError{StatusCode, Message}` from non-2xx responses, so commands and future tooling can branch on status code without string matching.

### Upgrade notes

Run `bb auth login` after upgrading so your token carries the new scopes. If you maintain multiple Bitbucket accounts, `bb auth status` will list both and you can flip between them with `bb auth switch <account>`.

---

## [0.3.0] — 2026-04-09

### New commands

- **`bb pr edit`** — edit a PR's title, description, base branch, or reviewers after it has been created. Accepts `--title`, `--body`, `--base`, and `--add-reviewer` flags; runs an interactive form when no flags are given.
- **`bb branch tidy`** — cross-references local branches against Bitbucket PRs and deletes the ones whose PRs are merged or declined. Supports `--dry-run` and `--force`.
- **`bb status`** — personal cross-repo dashboard. Shows your open PRs (with approval counts) and PRs awaiting your review, across all repos in the workspace.
- **`bb api`** — raw authenticated API proxy. Sends any request to the Bitbucket REST API with auth, placeholder substitution (`{workspace}`, `{repo}`), `--paginate`, `--jq` filtering, and nested `-f key=value` body fields.
- **`bb batch`** — runs any `bb` command across all (or glob-filtered) repos in a workspace, with configurable concurrency.
- **`bb extension`** (`bb ext`) — install, list, and remove CLI plugins from git repositories. Installed extensions become top-level `bb` subcommands.

### Enhancements

- **Smart PR descriptions** — `bb pr create` now auto-generates the PR body from `git log`, a `.bitbucket/PULL_REQUEST_TEMPLATE.md` template if present, and appends a `Related:` link when the branch name contains a Jira key (e.g. `feat/PROJ-123-my-feature`).
- **Interactive picker** — PR and branch commands (`view`, `merge`, `approve`, `decline`, `checkout`, `comment`, `diff`, `browse`, `edit`, `delete`, `rename`) now show a filterable interactive list when the number/name argument is omitted. Type to filter, Enter to select.
- **Dynamic shell completions** — Tab-completing PR numbers, branch names, and repo slugs now queries the Bitbucket API in real time. Completions include a description column (PR title, repo description).
- **Pipeline desktop notifications** — `bb pipeline watch --notify` fires a native OS notification (macOS `osascript`, Linux `notify-send`, Windows PowerShell) when the pipeline completes, so you can switch to other work while it runs.

### Bug fixes

- `bb branch tidy`: fixed a critical bug where `ListPRsForBranch` only returned OPEN PRs regardless of the requested state. The Bitbucket API requires state as a dedicated query parameter; passing it via the `q` filter has no effect. The command now correctly fetches MERGED and DECLINED PRs.
- `bb api`: HTTP method is now uppercased before the request is sent. Lowercase methods (e.g. `-X get`) were silently rejected by some servers.
- `bb api`: `--input -` now reads from stdin. Previously it tried to open a literal file named `-`.
- `bb api`: 4xx responses no longer print the error twice (once from the command, once from the Execute handler).
- `bb extension remove`: added path-traversal guard on the extension name argument; now returns a clear error for non-installed extensions instead of silently succeeding.
- `bb extension install`: fixed binary discovery fallback — the secondary path was computing the same filename as the primary path, making it a no-op.
- `bb status`: added a goroutine semaphore (concurrency 5) to avoid firing one API request per repo simultaneously and hitting the Bitbucket rate limit.
- `bb status`: summary stats now go to stdout, not stderr.
- `bb pr create`: Jira `Related:` link no longer starts the PR description with `\n\nRelated:` when the body is empty.
- `pkg/notify`: Windows PowerShell notification now escapes single quotes in the title and message to prevent script injection.

---

## [0.2.0] — 2026-03-14

### Bug fixes

- `bb repo clone`: OAuth token is now injected into the HTTPS clone URL to avoid interactive password prompts.
- Security audit fixes: command injection via `$EDITOR`, git branch flag injection, dangerous clone URL schemes, and temp file path traversal.
- `bb pipeline watch`, `bb pipeline list`: `--limit 0` now fetches all results (documented as 0 = all).
- Install script: auto-elevates with `sudo` when the target directory requires it; extracts all tar contents correctly.

---

## [0.1.0] — 2026-02-15

Initial release.

### Commands

- `bb auth login / logout / status / token` — OAuth 2.0 browser flow and API token authentication; transparent token refresh with file locking.
- `bb workspace list / use / view` — workspace management.
- `bb repo list / view / create / clone / fork / delete / rename / browse` — repository operations.
- `bb branch list / create / delete / rename / protect` — branch management.
- `bb pr list / view / create / merge / approve / decline / checkout / comment / diff / browse` — full pull request lifecycle.
- `bb pipeline list / view / run / cancel / watch` — CI/CD pipeline management with live log polling and exit codes.
- `bb issue list / view / create / close / reopen / comment` — issue tracking.
- `bb snippet list / view / create / edit / delete / clone` — snippet management.
- `bb completion bash / zsh / fish / powershell` — shell completions.
- `bb version` — version info with `--json` output.
- Global `--json` / `--jq` flags on all list/view commands.
- Global `--workspace` / `--no-tty` persistent flags.
- Distributed via Homebrew, Scoop, apt/rpm, and curl installer.

[2.2.0]: https://github.com/chandrasekar-r/bitbucket-cli/compare/v2.1.0...v2.2.0
[0.3.0]: https://github.com/chandrasekar-r/bitbucket-cli/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/chandrasekar-r/bitbucket-cli/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/chandrasekar-r/bitbucket-cli/releases/tag/v0.1.0
