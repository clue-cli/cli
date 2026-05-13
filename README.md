# clue

Official command-line interface for the [CLUE](https://getclue.com) fleet management platform.

You authenticate as **yourself** with your CLUE account (password or SSO — same auth your webapp uses). Every command runs under your identity, scoped by the same roles and permissions you have in the webapp. There are no shared service-account secrets, no separate API keys to provision per user.

```sh
clue login                                    # browser flow (PKCE)
clue login --headless                         # SSH / containers / CI
clue me                                       # who am I?
clue assets list --output csv > assets.csv    # spreadsheet export
clue start                                    # AI copilot bootstrap
```

## Install

### macOS & Linux

```sh
brew install clue-cli/tap/clue
```

After the first tap, future installs/upgrades work as plain `brew install clue` / `brew upgrade clue` on any machine that has tapped `clue-cli/tap`.

### Windows

Download the latest `clue_<version>_windows_amd64.zip` (or `arm64`) from the [Releases](https://github.com/clue-cli/cli/releases) page, unzip, and put `clue.exe` somewhere on your `%PATH%`.

### Manual / other Unix

Binaries for `darwin/{amd64,arm64}`, `linux/{amd64,arm64}`, `windows/{amd64,arm64}` are attached to each [GitHub Release](https://github.com/clue-cli/cli/releases).

## Authenticate

The CLI uses CLUE's Cognito user pool, the same one the webapp uses. Two flows:

### Browser (desktop)

```sh
clue login
```

Opens `https://auth.getclue.com` in your default browser, catches the result on a loopback listener, and stores the session in your OS keychain (macOS Keychain, Windows Credential Manager, Linux Secret Service). Works with passwords, MFA, and federated SSO (e.g. Microsoft Entra) — whatever your organization has configured.

### Headless (SSH, containers, CI)

```sh
clue login --headless
```

Prints a short code. You go to `https://cli-auth.getclue.com` on any device, log in, enter the code — and the CLI continues. No browser required on the host running `clue`.

### Storage

Sessions live in your OS keychain when one is available, or in `$XDG_CONFIG_HOME/clue/<profile>.json` (mode `0600`) when there's no keyring daemon (typical for Linux containers). Use `--profile NAME` if you maintain multiple CLUE identities on one machine.

## Use

Every list endpoint supports `--output table|json|ndjson|csv`. Table is the default on a TTY; ndjson is the default when piped.

```sh
clue me
clue assets list
clue assets list --page-size 1000 --output csv > all-assets.csv
clue assets list --output json | jq '.data[] | select(.operationalStatus == "down") | .name'
```

Use `clue --help` or `clue <command> --help` for the full reference.

## AI copilot

```sh
clue start
```

Emits a context block — a snapshot of who you are, your organization, sampled fleet stats, and a documented command reference — designed to be pasted as the first message in a Claude Code session. Claude reads it and immediately starts answering plain-English fleet questions, calling `clue` via the Bash tool to fetch real data.

## API contract

The CLI calls `https://api.getclue.com/v3/user/cli/v1/*`. The full OpenAPI 3.1 spec is in [docs/cli-v1-openapi.yaml](docs/cli-v1-openapi.yaml). Pin against it if you're building your own agent in any language — the contract is stable.

Each response includes a `requestId` (also echoed in `X-Request-Id`) for support correlation. Every call your CLI makes is recorded in CLUE's CLI audit log against your user identity.

## Configuration

| Env var | Default | Purpose |
|---|---|---|
| `CLUE_PROFILE` | `default` | Keychain account / profile name |
| `CLUE_API_BASE_URL` | `https://api.getclue.com/v3/user` | Override for staging/dev pointing |
| `CLUE_AUTH_DOMAIN` | `auth.getclue.com` | Override the Cognito Hosted UI host |
| `CLUE_CLI_CLIENT_ID` | `1m59c4kk9jvo16tj6pq87h5oeo` | Override Cognito App Client ID |
| `CLUE_DEVICE_NAME` | hostname | What appears in CLUE's audit log for this device |
| `CLUE_INSECURE_TLS=1` | unset | Skip TLS verification (dev only) |

## Library use

The CLI is built on two public Go packages — import them directly if you're building a custom agent:

```go
import (
    "github.com/clue-cli/cli/pkg/clueauth"   // PKCE + device flow, keychain, refresh
    "github.com/clue-cli/cli/pkg/cluesdk"    // typed client for /cli/v1/*
)
```

## License

MIT — see [LICENSE](./LICENSE).
