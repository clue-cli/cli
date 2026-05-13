# clue v1 — Session Resume Doc

> Self-contained context. Read top to bottom and you'll know exactly what v1 is, what's done, what's pending, and how to continue.

**Snapshot date:** 2026-05-13
**Status:** v1 rewrite complete on `v1-rewrite` branch. Local builds + tests pass on darwin/linux/windows × amd64/arm64. NOT yet pushed to `clue-cli/cli`; not yet tagged. Server-side user-api PRs live on a local feature branch; not yet pushed. cli-auth.getclue.com infra not yet provisioned.

---

## TL;DR — what changed from v0.0.1

v0.0.1 was a service-account CLI: HTTP Basic auth → `public.getclue.com/v1`. One shared identity per CLUE org.

v1 is a **per-user** CLI: OAuth 2.1 PKCE (or device-code flow for headless) → Cognito → `api.getclue.com/v3/user/cli/v1/*`. Every command runs as you, inherits your webapp permissions exactly, audits to a dedicated CLI audit trail.

The MCP server is removed (was disabled in v0.0.1 anyway).

---

## Architecture

```
                                       ┌─────────────────────────────┐
                                       │  cli-auth.getclue.com (SPA) │
                                       │  Cognito Hosted UI redirect │
                                       └──────────────┬──────────────┘
                                                      │ idToken/refresh
                                                      ▼
   clue CLI                                       user-api
   ┌─────────────────┐                              ┌────────────────────┐
   │ cmd/clue        │                              │ /cli/device/code   │  ← PR 1
   │  login          │ ───── PKCE (browser) ─────►  │ /cli/device/poll   │
   │  login --headless│ ── device flow ────────────►│ /cli/device/verify │
   │  me, assets, start                             │                    │
   │                 │                              │ /cli/v1/me         │  ← PR 3
   │ pkg/clueauth    │ ─── Bearer idToken ────────► │ /cli/v1/assets     │
   │  Authenticator  │                              │ /cli/v1/openapi.json
   │  Transport      │                              │                    │
   │  Storage (kc+file)                             │ + audits to        │
   │                 │                              │   CliApiCallLog     │ ← PR 2
   │ pkg/cluesdk     │                              └────────────────────┘
   │  typed client   │
   │  retry transport│
   └─────────────────┘
```

---

## Locked-in identifiers

| Item | Value |
|---|---|
| Cognito User Pool | `us-east-1_qvch4ui2z` (custom domain `auth.getclue.com`) |
| CLI App Client ID | `1m59c4kk9jvo16tj6pq87h5oeo` (PKCE, public client, 30d refresh) |
| API base (prod) | `https://api.getclue.com/v3/user` |
| Stable contract | `/cli/v1/*` — see `docs/cli-v1-openapi.yaml` |
| Loopback ports | 8585–8589 (matched on Cognito App Client callbacks) |

---

## Repo layout

```
clue-cli/
├── cmd/clue/main.go                    # 20-line entry point
├── pkg/
│   ├── clueauth/                       # PUBLIC importable lib
│   │   ├── doc.go
│   │   ├── config.go                   # endpoints + env overrides
│   │   ├── session.go                  # on-keychain format (versioned JSON)
│   │   ├── jwt.go                      # unverified claim extraction
│   │   ├── storage.go                  # keychain + 0600-file fallback
│   │   ├── pkce.go                     # browser flow (PKCE)
│   │   ├── device.go                   # /cli/device/* polling
│   │   ├── refresh.go                  # refresh_token grant
│   │   ├── transport.go                # Authenticator + http.RoundTripper
│   │   └── session_test.go
│   └── cluesdk/                        # PUBLIC importable lib
│       ├── doc.go
│       ├── types.go                    # envelopes + domain types + APIError
│       ├── client.go                   # GetMe, ListAssets
│       ├── retry.go                    # retrying RoundTripper (GET-only)
│       └── retry_test.go
├── internal/
│   ├── cli/
│   │   ├── root.go                     # cobra root + persistent flags
│   │   ├── login.go                    # browser + --headless
│   │   ├── logout.go
│   │   ├── me.go
│   │   ├── assets.go                   # list with curated columns
│   │   ├── start.go                    # AI copilot bootstrap
│   │   └── runner.go                   # shared helpers
│   ├── output/                         # table/json/ndjson/csv writers + curated column helper
│   └── buildinfo/                      # version stamping (via -ldflags)
├── docs/
│   └── cli-v1-openapi.yaml             # vendored copy of the user-api-served spec
├── tools/docgen/                       # `make docs` regenerates CLI reference (TODO: regenerate)
├── .goreleaser.yaml                    # 6 binaries: {darwin,linux,windows} × {amd64,arm64}
├── .github/workflows/{ci,release}.yml
├── Makefile
├── go.mod / go.sum
├── README.md
└── LICENSE
```

---

## What's done

### Server side (in `/Users/rodrigomendez/Documents/CLUE/SOURCE/USER-API`, branch `feature/CLUE-CLI-V1-cli-surface`)

3 commits, ~1100 lines:

1. **Foundation**: 2 schema migrations (`CliDeviceCode`, `CliApiCallLog`), 3 toolkits (`CliV1Tokens`, `CliV1Response`, `CliV1Auth`), 2 models (`CliDeviceCode`, `CliApiCallLog`).
2. **Device endpoints**: `POST /cli/device/code`, `GET /cli/device/poll`, `POST /cli/device/verify` + Controller + Route.
3. **`/cli/v1` surface**: `GET /cli/v1/me`, `GET /cli/v1/assets`, `GET /cli/v1/openapi.json` + `docs/cli-v1-openapi.yaml` + Controller + Route + app.py wiring.

Not yet pushed; review then push as `feature/CLUE-CLI-V1-cli-surface` against `development` and `testing` per the user-api workflow.

### Client side (in `/Users/rodrigomendez/Code/clue-cli`, branch `v1-rewrite`)

All v0 surface deleted. New tree above. Builds clean for all 6 target platforms. Tests pass.

Not yet committed locally. Not yet pushed. v0.0.1 tag still exists on `master` and in the brew tap; **kill before v1.0.0 tag**.

### AWS

`clue-cli` Cognito App Client created in pool `us-east-1_qvch4ui2z`. ID: `1m59c4kk9jvo16tj6pq87h5oeo`. PKCE-only, no secret, 30d refresh, callbacks for loopback 8585–8589 + `cli-auth.getclue.com/callback`.

---

## What's NOT yet done

### Infrastructure (needs explicit ack)

- **`cli-auth.getclue.com`**: S3 + CloudFront + ACM cert in us-east-1 + Route53 record. ~1 day of infra work. Until this exists, `clue login --headless` works server-side but the user has nowhere to go to authorize.
- **`cli-auth.getclue.com` SPA**: ~200 lines vanilla JS + Cognito SDK. Code can be drafted now and deployed when infra exists.

### Server side

- **PR 4**: remaining `/cli/v1/*` endpoints — `/projects`, `/work-orders`, `/inspections`, `/daily-calculations`. Same shape as `/assets`. ~3-4 days.
- **Push + review** of the three existing commits.
- **Apply migrations** to dev → testing → prod databases.

### Client side

- **Push to clue-cli/cli**: `v1-rewrite` branch needs review, then merge to `master`, then tag `v1.0.0`.
- **Tag + goreleaser run** for v1.0.0. Needs `HOMEBREW_TAP_GITHUB_TOKEN` secret set on the `clue-cli/cli` repo so GitHub Actions can push the formula update automatically. Currently only goreleaser-local works.
- **Regenerate `docs/cli-reference.md`** via `make docs`.
- **More tests**: PKCE + device flow happy-path E2E (against a fake auth server), keychain storage round-trip.

### Coordination

- **Pre-flight verify**: Microsoft Entra users in the Walsh pilot need a `phone_number` claim or the `User-Id` header mapping breaks. Confirm before any of those orgs try the CLI.
- **`v2_test` zappa stage** has the Cognito authorizer commented out — separate fix, not blocking but worth filing.

---

## How to keep iterating

### Build + smoke test locally

```sh
cd ~/Code/clue-cli
go build -o bin/clue ./cmd/clue
./bin/clue --help
./bin/clue version
```

Test the auth flow against a *running local* user-api with `CLUE_API_BASE_URL=http://localhost:5000/user/v2_test`. Use `CLUE_INSECURE_TLS=1` if needed for dev certs.

### Cross-compile spot-check

```sh
GOOS=windows GOARCH=amd64 go build -o /tmp/clue.exe ./cmd/clue
GOOS=linux   GOARCH=arm64 go build -o /tmp/clue.lin ./cmd/clue
GOOS=darwin  GOARCH=arm64 go build -o /tmp/clue.mac ./cmd/clue
```

### Run tests

```sh
go test ./...
go vet ./...
```

### Tag a release (when ready)

```sh
gh auth switch -u clue-cli                       # use the clue-cli account, not personal
git tag v1.0.0 -m "v1.0.0: per-user CLI on /cli/v1"
git push origin master --tags
# GitHub Actions runs goreleaser via .github/workflows/release.yml
```

---

## Decisions log (for future-Rodrigo or future-Claude)

| Decision | Reason |
|---|---|
| Wrap user-api, not extend public-API | Permission machinery already exists; re-implementing risks security bugs (cf. CLUE-33988). |
| `/cli/v1/*` route prefix inside user-api (not new service) | Inherits auth/permissions/rate-limit middleware; less ops surface. |
| OAuth 2.1 PKCE primary + custom device-code fallback | Cognito doesn't support RFC 8628 natively, but PKCE works with all Cognito auth methods (MFA, SSO). Device flow is a thin wrapper over our own `/cli/device/*` endpoints. |
| Separate `CliApiCallLog` table | "Separate trail" per project requirement; webapp `ApiCallLog` untouched. |
| Single-org per user | Matches CLUE data model (one `id_organization` per user record). |
| Same permissions as webapp | No scope negotiation; CLI inherits user's full role set. |
| 30-day refresh tokens | Set at the Cognito App Client level — change there, no CLI rebuild needed. |
| Multi-platform from day 1 | macOS + Linux + Windows × arm64 + amd64. Keychain has fallback for headless Linux. |
| Hand-written typed client (not oapi-codegen) | Only 2 endpoints today. Move to generation when surface grows past ~6. |
| Kill v0.0.1 from tap on v1.0.0 ship | Zero external v0 users, clean break. |

---

## If something breaks

- **`clue login` succeeds but `clue me` returns UNAUTHENTICATED**: Cognito authorizer at API Gateway level may not be passing the token through. Check zappa stage config + that the CLI app client is in the same pool the authorizer trusts.
- **`clue login --headless` prints the code but polling never succeeds**: cli-auth.getclue.com isn't deployed yet, OR the user-api's `/cli/device/verify` route isn't merged. Check both.
- **`clue assets list` returns INTERNAL with "asset_filter_tags"**: User's permission profile may be missing the new tag column; recent migration on a dev/test DB only. Check the user-api migration is applied to the env you're hitting.
- **Refresh-token loop**: cookies or stale local sessions. `clue logout && clue login` is the reset.
