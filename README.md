# clue

Official command-line interface and Model Context Protocol (MCP) server for the [CLUE](https://getclue.com) public API.

One binary, two surfaces:

- **CLI** — run `clue assets list`, `clue daily-calculations --from 2026-05-01 --to 2026-05-31`, etc. from your terminal or scripts.
- **MCP server** — run `clue mcp` to expose every API endpoint as a structured tool inside Claude Code, Claude Desktop, or any MCP client. Ask the model to do multi-step work over your CLUE data and it calls the API directly.

## Install

```sh
brew install clue-cli/tap/clue
```

After Homebrew has added the tap once, future installs and upgrades work as `brew install clue` / `brew upgrade clue` from any machine that has tapped `clue-cli/tap`.

> **Why a tap, not raw `brew install clue`?** Submitting a generic four-letter name to `homebrew-core` requires meeting their notability bar (≥75 stars, sustained traction) *and* would almost certainly be renamed to `clue-cli` to satisfy their no-generic-names policy. The tap install works the same day this repo goes public and is the standard pattern (`stripe`, `flyctl`, `supabase`, `railway`, `vercel` all ship this way). We may submit `clue-cli` to homebrew-core later as a second install option.

## Authenticate

```sh
clue auth login
```

Credentials are stored in your OS keychain (macOS Keychain, Linux Secret Service, Windows Credential Manager). They are never written to disk in plaintext. For CI or sandboxed environments, set `CLUE_API_USER` and `CLUE_API_PASS` env vars instead — these take precedence over the keychain.

## Use as a CLI

```sh
clue assets list --output table
clue daily-calculations --from 2026-05-01 --to 2026-05-31 --output csv > may-locations.csv
clue workorders list --status open --output json | jq '.[] | .id_wo'
```

Every command supports `--output table|json|ndjson|csv`. Table is the default on a TTY; `ndjson` is the default when piped.

## Use as an MCP server

Add to Claude Code:

```sh
claude mcp add clue -- clue mcp
```

Then ask Claude things like:

> Here's our April toll-transponder billing (`tolls.xlsx`) and our fleet list. For each asset that incurred tolls, look up where it was working each day in April using CLUE, then produce a per-job breakdown of toll costs.

Claude calls the `assets.list`, `dailycalculations.get`, and related MCP tools directly and returns structured results.

## API access

You need API credentials from CLUE. Contact your account team or email `support@getclue.com` to request access.

## License

MIT — see [LICENSE](./LICENSE).
