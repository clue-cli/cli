# clue

Official command-line interface and Model Context Protocol (MCP) server for the [CLUE](https://getclue.com) public API.

One binary, two surfaces:

- **CLI** — run `clue assets list`, `clue daily-calculations --from 2026-05-01 --to 2026-05-31`, etc. from your terminal or scripts.
- **MCP server** — run `clue mcp` to expose every API endpoint as a structured tool inside Claude Code, Claude Desktop, or any MCP client. Ask the model to do multi-step work over your CLUE data and it calls the API directly.

## Install

```sh
brew install getclue/tap/clue
```

After the tap is added once, future installs and upgrades work as `brew install clue` / `brew upgrade clue`.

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
