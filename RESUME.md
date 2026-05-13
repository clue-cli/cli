# clue-cli — Session Resume Doc

> **For future-you or a fresh Claude Code window.** Self-contained. Read top to bottom and you'll know exactly what's done, what's next, and how to proceed.

**Date of this snapshot:** 2026-05-13 (Wed)
**Status:** Implementation 100% complete. Verified locally end-to-end including a fake-tap `brew install`. Real GitHub publish + real `brew install` is the only step left, blocked on one interactive command from the user (`gh auth login`).

---

## TL;DR — what this is

`clue` — a Go CLI + MCP server for the CLUE public API at `https://public.getclue.com/v1`. One binary, two modes:

- **CLI:** `clue assets list`, `clue daily-calculations --from ... --to ...`, etc. — for terminals, scripts, and CI.
- **MCP:** `clue mcp` — Model Context Protocol server over stdio. Exposes every API endpoint as a structured tool to Claude Code / Claude Desktop. **NOTE: user explicitly disabled the MCP registration on 2026-05-13 because MCP connections drop frequently in their experience. Current integration path: Claude calls `clue` via the Bash tool, not MCP. The MCP code is still in the binary and works fine if re-enabled later.**

The canonical use case driving the design: a CLUE customer has monthly toll-transponder billing + a fleet of equipment and wants to attribute each toll charge to the job (project) the equipment was working on. `clue daily-calculations` + `clue projects list` returns exactly the lookup needed.

---

## Where things live

| Path | What |
|---|---|
| `~/Code/clue-cli/` | **Master branch, fast-forwarded to all v1 work.** Has all the code, 9 commits. Working tree clean. No remote configured yet. |
| `/tmp/clue-cli-v1/` | Git worktree on branch `feature/v1-bootstrap`. Same commits as master. **Volatile — `/tmp` clears on reboot.** Treat as a build scratch space, not source of truth. |
| `/tmp/clue-cli-v1/bin/clue` | Compiled binary (last build was via `make build`). |
| `/tmp/clue-cli-v1/dist/` | GoReleaser snapshot output: tarballs for darwin/linux × amd64/arm64, checksums, and a generated Formula at `dist/homebrew/Formula/clue.rb`. |
| `/opt/homebrew/bin/clue` | **Currently installed binary** (a plain `cp` from the worktree, not via brew). Conflicts with future real `brew install` — `rm` it first. |
| `/tmp/clue-cli-homebrew-tap-local/` | Local fake brew tap used earlier today to prove `brew install` works end-to-end. **Now untapped and uninstalled.** Safe to delete the directory. |
| `~/.claude/plans/iridescent-snuggling-charm.md` | Original approved plan from earlier today. Reference doc. |
| `~/.claude/projects/-Users-odedran-Code/memory/project_clue_cli.md` | Cross-session memory note. |
| `~/.claude/projects/-Users-odedran-Code/memory/reference_clue_cli_tool.md` | Memory note telling future Claude sessions to call `clue` via Bash, not MCP. |

---

## Decisions locked in (don't relitigate)

| Topic | Decision | Why |
|---|---|---|
| Language | **Go** | Single static binary, trivial `brew install`, mature MCP SDK, oapi-codegen for typed clients. |
| Module path | `github.com/clue-cli/cli` | User chose to ship from their existing `clue-cli` GitHub user account (not `getclue` org, not `Clue-Insights` dormant account). |
| Binary name | `clue` | Short, brand-perfect. |
| Brew install command | `brew install clue-cli/tap/clue` (or `brew tap clue-cli/tap && brew install clue` after first tap) | Tap-first. **Do not** chase `brew install clue` raw on homebrew-core right now — they reject generic 4-letter names + require ≥75 stars notability. Revisit post-traction as `clue-cli`. |
| Auth | **OS keychain only** via `zalando/go-keyring`. Env-var override `CLUE_API_USER` + `CLUE_API_PASS`. **No plaintext fallback** — user was explicit about security. | "If lost, someone can really mess up their environment." |
| Output formats | `table` (default on TTY) / `json` / `ndjson` / `csv`. Curated CSV columns for `assets list`, `daily-calculations`, `projects list` (the toll-critical three). Other 11 resource groups are JSON-only — add curation on demand. | Toll workflow is the canonical demo. |
| Mutations | Every POST/PATCH command requires `--confirm`. | Safety. |
| MCP | Code lives in `internal/mcp/server.go`. Auto-derives one tool per leaf cobra command. **Currently NOT registered with Claude Code.** User dislikes MCP connection-drop behavior. Use Bash + CLI instead. | User preference (2026-05-13). |
| Repo visibility | `clue-cli/cli` → **public** (required for anonymous brew install). `clue-cli/homebrew-tap` → **public** (required for `brew tap`). | Anonymous downloadability. |
| Version for first release | `v0.0.1` | Pre-1.0, signals "real but early." Promote to v1.0.0 after some real usage. |

---

## What's done (the 9 commits on master / feature/v1-bootstrap)

```
7411b1f feat: clue --version flag alias
d6f1747 chore: rename module to github.com/clue-cli/cli
5794348 docs: auto-generated cli reference
bbb6952 polish: tests, MCP annotations, --verbose request logging
dadddee feat(m4+m5): GoReleaser, CI, toll-charges recipe
1141453 feat(m3): MCP server auto-derived from cobra command tree
7042d87 feat(m1+m2): typed API client + all 14 resource-group CLI commands
a6dfe75 feat(m0+m1): cobra skeleton + keychain auth
11bf2cd chore: bootstrap repo
```

- 38 files, ~2700 lines of Go, ~700 lines of docs
- All 23 OpenAPI endpoints reachable via CLI commands AND via MCP tools (auto-derived)
- 14 resource groups: assets, daily-calculations, projects, fleet, timecards, users, inspections, dispatch-requests, faultcodes, vendors, rental-contracts, workorders, part-orders, auth, mcp, version
- Unit tests pass: `auth/source`, `output/format`, `cli/runner`
- `go vet ./...` clean
- `goreleaser build --snapshot --clean` builds all 4 target platforms
- `goreleaser release --snapshot --clean --skip=publish,validate` produces real tarballs + Formula at `/tmp/clue-cli-v1/dist/`
- Verified locally: a fake brew tap with file:// URLs installed clue via `brew install clue-cli/tap/clue`. Worked end-to-end. Now uninstalled.
- Currently `/opt/homebrew/bin/clue` is a manual `cp` of the binary, **NOT brew-managed.** Remove before real brew install.

---

## How to use `clue` RIGHT NOW (today, without publishing anything)

The binary is already on PATH. You only need to provide credentials.

```sh
clue auth login                    # interactive; stores creds in macOS Keychain
clue auth whoami                   # confirm
clue assets list --page-size 5
clue daily-calculations --from 2026-05-01 --to 2026-05-07 --output csv
```

**From any Claude Code window**, just ask things like:

> "Use clue to list 10 assets and show them as a table."
> "Use clue daily-calculations to find which projects equipment 12345 worked on last week."
> "Use clue to pull all open work orders and group them by status."

Claude reads the memory note at `~/.claude/projects/-Users-odedran-Code/memory/reference_clue_cli_tool.md` and knows to call `clue` via Bash. No MCP, no connection issues.

---

## The one remaining step: real GitHub publish + real `brew install`

**Why we paused:** I need you authenticated as the `clue-cli` GitHub user before I can create the public repos via `gh repo create`. That's the only interactive thing.

### What you do (in your second iTerm2 window, ~1 minute)

```sh
gh auth login
```

Prompts:
- GitHub.com
- HTTPS
- Yes (authenticate Git with your GitHub credentials)
- Login with a web browser
- Press Enter → browser opens → **sign in as `clue-cli`** → paste code → authorize

Verify:
```sh
gh api user --jq .login
# Should print: clue-cli
```

Reply "done" in the Claude session.

### What Claude does after you confirm (autonomous, ~5 min)

1. `gh repo create clue-cli/cli --public --source ~/Code/clue-cli --push` — creates the repo and pushes master.
2. From `/tmp/clue-cli-v1`: `git push origin feature/v1-bootstrap` so the history is there too.
3. `gh repo create clue-cli/homebrew-tap --public --description "Homebrew tap for the clue CLI"` — empty repo for the formula.
4. Tag `v0.0.1` and push it.
5. From `/tmp/clue-cli-v1` (which is at the same commit as the tag):
   ```sh
   GITHUB_TOKEN=$(gh auth token) \
   HOMEBREW_TAP_GITHUB_TOKEN=$(gh auth token) \
     goreleaser release --clean
   ```
   This builds all 4 platform binaries, creates the GitHub Release at `github.com/clue-cli/cli/releases/v0.0.1`, uploads tarballs as release assets, computes SHA256s, and pushes `Formula/clue.rb` to `clue-cli/homebrew-tap` with real download URLs.
6. Verify both repos look right.

### What you do after (in any terminal, ~30 sec)

```sh
rm /opt/homebrew/bin/clue           # remove the manual copy
brew tap clue-cli/tap
brew install clue
clue --version                      # should print: clue 0.0.1
```

**That's the full real-world flow.** After this, anyone with brew on macOS/Linux can run those same three commands and have working `clue`.

---

## If you want to keep iterating without publishing (zero GitHub)

You can already do this. To rebuild and reinstall locally:

```sh
cd /tmp/clue-cli-v1
make build                          # produces bin/clue
cp bin/clue /opt/homebrew/bin/clue  # replace the on-PATH copy
```

To run the test suite:

```sh
cd /tmp/clue-cli-v1
go test ./...
```

To regenerate the typed API client (after the OpenAPI spec changes):

```sh
cd /tmp/clue-cli-v1
# Refresh the vendored spec first if needed:
curl -s https://public.getclue.com/v1/openapi.json > api/openapi.json
make gen
```

To regenerate the CLI reference doc:

```sh
make docs
```

---

## How the code is organized

```
~/Code/clue-cli/
├── cmd/clue/main.go                  # entrypoint; wires MCP serve fn into the cobra tree
├── internal/
│   ├── auth/                         # security-sensitive
│   │   ├── keyring.go                # zalando/go-keyring wrapper, service = "com.getclue.cli"
│   │   ├── transport.go              # http.RoundTripper that injects Basic auth + optional verbose dump
│   │   ├── source.go                 # Resolve(): env first, then keychain
│   │   └── login.go                  # Prompt() + Verify() against /users?limit=1
│   ├── apiclient/
│   │   ├── client.gen.go             # GENERATED by oapi-codegen, do not edit
│   │   ├── client.go                 # NewForProfile(profile, Options) wrapper
│   │   └── gen.go                    # //go:generate directive
│   ├── output/format.go              # table/json/ndjson/csv writers
│   ├── cli/
│   │   ├── root.go                   # cobra root, persistent flags, --version
│   │   ├── auth.go                   # login / logout / whoami / status
│   │   ├── mcp.go                    # mcp subcommand
│   │   ├── assets.go                 # 7 commands incl. list w/ curated columns
│   │   ├── dailycalculations.go      # toll-critical curated columns
│   │   ├── projects.go               # 3 commands incl. list w/ curated columns
│   │   ├── other_resources.go        # 11 remaining resource groups (JSON output only)
│   │   ├── runner.go                 # shared helpers: clientFromFlags, httpError, renderEnvelope, parseTimePtr, etc.
│   │   └── *_test.go
│   ├── mcp/server.go                 # walks cobra tree, registers one MCP tool per leaf
│   └── buildinfo/buildinfo.go        # populated via -ldflags
├── api/openapi.json                  # vendored spec from public.getclue.com/v1/openapi.json
├── docs/
│   ├── cli-reference.md              # auto-generated by tools/docgen
│   └── recipes/toll-charges.md       # canonical use case walkthrough
├── tools/docgen/main.go              # `make docs` regenerates the CLI reference
├── .goreleaser.yaml                  # build matrix + brews tap config
├── .github/workflows/
│   ├── ci.yml                        # go vet/build/test + stale-codegen check on PR
│   └── release.yml                   # tag-triggered goreleaser
├── Makefile                          # build / test / fmt / vet / tidy / gen / docs / run / clean / release-snapshot
├── go.mod / go.sum                   # module github.com/clue-cli/cli
├── README.md
├── LICENSE                           # MIT
└── RESUME.md                         # this file
```

---

## Common commands cheatsheet

```sh
# Discovery
clue --help
clue --version
clue assets --help
clue daily-calculations --help

# Auth (do once)
clue auth login
clue auth whoami
clue auth status
clue auth logout
CLUE_API_USER=x CLUE_API_PASS=y clue assets list   # env override

# Reading data
clue assets list --page-size 50 --output csv > assets.csv
clue daily-calculations --from 2026-04-01 --to 2026-04-30 --output csv > april.csv
clue projects list --output json | jq '.data | length'
clue workorders list --start-time-utc 2026-05-01T00:00:00Z --output ndjson | wc -l

# Per-resource detail
clue assets properties 12345
clue assets pm-history 12345
clue workorders parts 678
clue workorders invoices 678

# Mutations (require --confirm)
clue assets create --from-file new-asset.json --confirm
clue assets update 12345 --from-file changes.json --confirm
clue users sync --from-file users.json --confirm

# Debug
clue --verbose assets list           # dumps request/response to stderr, Auth header masked

# MCP (if you ever want to re-enable it)
claude mcp add -s user clue /opt/homebrew/bin/clue mcp
claude mcp remove -s user clue
```

---

## If something breaks

**`clue: command not found`**
The binary's not on PATH or `/tmp/clue-cli-v1` got cleared on reboot. Rebuild and reinstall:
```sh
cd /tmp/clue-cli-v1 || git worktree add /tmp/clue-cli-v1 feature/v1-bootstrap   # if dir is gone
make build
cp /tmp/clue-cli-v1/bin/clue /opt/homebrew/bin/clue
```

**`Error: 401 unauthorized — run \`clue auth login\``**
Your keychain entry is missing or wrong. Re-login.

**`Error: no credentials in keychain`**
Same — run `clue auth login`. Or set env vars `CLUE_API_USER` and `CLUE_API_PASS` for one-off use.

**macOS Keychain pops up asking for permission**
Click Always Allow the first time. Subsequent reads from the same binary don't prompt.

**You want to redo the brew install dance**
```sh
brew uninstall clue 2>/dev/null
brew untap clue-cli/tap 2>/dev/null
rm -f /opt/homebrew/bin/clue
# now you have a clean slate
```

**The worktree at /tmp got cleared after a reboot**
The master branch at `~/Code/clue-cli/` has everything — recreate the worktree:
```sh
cd /Users/odedran/Code/clue-cli
git worktree add /tmp/clue-cli-v1 feature/v1-bootstrap
cd /tmp/clue-cli-v1
make build
```

---

## Tomorrow / future improvements (deferred, post-v1.0)

| Item | Notes |
|---|---|
| Curated CSV columns for the 11 non-toll resource groups | Currently JSON-only. Add as users demand them. |
| `--all` pagination flag (auto-iterate pages) | For >100-record fetches. Today: shell loop with `--page`. |
| Submit `clue-cli` to homebrew-core | Wait until ≥75 stars / sustained usage. They'll likely require the formula name to be `clue-cli` (not `clue`). Binary stays `clue`. |
| Integration tests against a staging CLUE API | Need credentials wired into CI. |
| `gh secret set HOMEBREW_TAP_GITHUB_TOKEN` with a real PAT | So future releases via GHA can auto-update the tap without local goreleaser runs. Defer until needed. |
| Make repo private later | After initial public release, switch with `gh repo edit clue-cli/cli --visibility private`. But this breaks anonymous brew install — only do this if you accept users will need a token. |

---

## Quick command for a fresh Claude window

If you open a new Claude Code window and want it to pick up: tell Claude something like:

> Read `~/Code/clue-cli/RESUME.md` and tell me the next step.

That doc (this one) has everything Claude needs.
