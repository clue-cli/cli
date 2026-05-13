# `clue` CLI reference

Auto-generated from the cobra command tree by `tools/docgen`. Do not edit by hand — run `make docs` to regenerate.

## Global flags

- `--base-url` (string): Override API base URL (default: https://public.getclue.com/v1)
- `--output` (string): Output format: table | json | ndjson | csv (default: table on TTY, ndjson when piped)
- `--profile` (string): Credentials profile in the keychain — default `default`
- `--verbose` (bool): Verbose request/response logging to stderr

## Commands

### `clue assets`

Work with equipment / asset records

#### `clue assets bulk-pm-history`

PM items across many assets at once

```
clue assets bulk-pm-history [flags]
```

Flags:

- `--by-current-status` (string): Comma-separated statuses (OVERDUE, UPCOMING, GOOD_STANDING)
- `--group-by-asset` (bool): Group response by equipment
- `--page` (int): Page number
- `--page-size` (int): Items per page

#### `clue assets create`

Create a new asset (POST)

```
clue assets create --from-file FILE.json [flags]
```

Flags:

- `--confirm` (bool): Explicitly confirm the write
- `--from-file` (string): Path to a JSON file (or - for stdin)

#### `clue assets fuel-report`

Submit fuel reports for one or more assets

Reads a JSON payload from --from-file (or - for stdin) and POSTs it to /assets/fuel_report. Requires --confirm.

```
clue assets fuel-report --from-file FILE.json [flags]
```

Flags:

- `--confirm` (bool): Explicitly confirm the write
- `--from-file` (string): Path to a JSON file (or - for stdin)

#### `clue assets list`

List equipment / assets

Lists assets from /assets. Output columns are curated for spreadsheet
import in --output csv mode. Use --output json for the full response with
all available fields.

```
clue assets list [flags]
```

Flags:

- `--end-time-utc` (string): Only assets updated at or before this UTC timestamp
- `--id` (string): Comma-separated list of equipment IDs to filter on
- `--page` (int): Page number (default 1)
- `--page-size` (int): Items per page (default 100, max 1000)
- `--start-time-utc` (string): Only assets updated at or after this UTC timestamp

#### `clue assets pm-history`

PM items with status and reset history for a single asset

```
clue assets pm-history <idEquipment>
```

#### `clue assets properties`

Show equipment-properties for a single asset

```
clue assets properties <idEquipment>
```

#### `clue assets update`

Update fields on a single asset (PATCH)

```
clue assets update <idEquipment> --from-file FILE.json [flags]
```

Flags:

- `--confirm` (bool): Explicitly confirm the write
- `--from-file` (string): Path to a JSON file (or - for stdin)

### `clue auth`

Manage CLUE API credentials in your OS keychain

#### `clue auth login`

Log in to CLUE and store credentials in your OS keychain

Prompts for username and password, verifies them against the CLUE API
(via a low-impact GET request), then stores them in the OS keychain under the
named profile (default: "default"). The password is never written to disk in
plaintext.

For CI or sandboxed environments, set CLUE_API_USER and CLUE_API_PASS env
vars instead. Env vars take precedence over keychain entries.

```
clue auth login
```

#### `clue auth logout`

Remove stored CLUE credentials from your OS keychain

```
clue auth logout
```

#### `clue auth status`

Check that stored credentials can reach the API

```
clue auth status
```

#### `clue auth whoami`

Show which CLUE identity is currently active

```
clue auth whoami
```

### `clue daily-calculations`

Per-asset per-day calculation records (operating hours, idle, fuel, project assignment)

Returns daily aggregated records for each asset: which project it was
assigned to, how many operating/idle hours it ran, fuel use, and meters.

This is the table you want for workflows like "attribute toll charges to jobs":
for each (idEquipment, date) you get the idProject the asset was working on.

Defaults: last 7 days, all assets. Max date range: 90 days per request.

```
clue daily-calculations [flags]
```

Flags:

- `--exclude-multi-days` (bool): Exclude multi-day records
- `--from` (string): Start date YYYY-MM-DD (default: 7 days ago)
- `--id` (string): Comma-separated equipment IDs (e.g. 123,456)
- `--min-operating-hours` (float32): Only records with at least this many operating hours
- `--page` (int): Page number
- `--page-size` (int): Items per page (max 1000)
- `--to` (string): End date YYYY-MM-DD (default: today)

### `clue dispatch-requests`

List dispatch requests (GET /dispatchrequests)

```
clue dispatch-requests [flags]
```

Flags:

- `--end-time-request-utc` (string): ISO 8601 upper bound on request time
- `--page` (int): Page number
- `--page-size` (int): Items per page
- `--resource-type` (string): asset | people | material_truck
- `--start-time-request-utc` (string): ISO 8601 lower bound on request time

### `clue faultcodes`

Fault codes grouped by equipment (GET /faultcodes)

```
clue faultcodes [flags]
```

Flags:

- `--end-time-utc` (string): ISO 8601 upper bound
- `--id` (string): Comma-separated equipment IDs
- `--page` (int): Page number
- `--page-size` (int): Items per page
- `--start-time-utc` (string): ISO 8601 lower bound

### `clue fleet`

Legacy Fleet endpoints (consider `clue assets` for newer data)

#### `clue fleet list`

GET /Fleet

```
clue fleet list [flags]
```

Flags:

- `--filter` (string): Search term to filter equipment by alias
- `--page` (int): Page number
- `--page-size` (int): Items per page (max 500)

#### `clue fleet page`

GET /Fleet/page/{page_number}

```
clue fleet page <pageNumber>
```

#### `clue fleet single`

GET /Fleet/single/{asset_id}

```
clue fleet single <assetId>
```

### `clue inspections`

List inspections (GET /inspections)

```
clue inspections [flags]
```

Flags:

- `--end-time-utc` (string): ISO 8601 upper bound
- `--id` (string): Comma-separated equipment IDs
- `--only-open-issues` (bool): Only inspections with open issues
- `--page` (int): Page number
- `--page-size` (int): Items per page
- `--start-time-utc` (string): ISO 8601 lower bound

### `clue mcp`

Run as an MCP server over stdio (for Claude Code, Claude Desktop, etc.)

Starts a Model Context Protocol server speaking over stdio. Every CLUE
API operation is exposed as a structured MCP tool that Claude can call directly.

Add to Claude Code with: claude mcp add clue -- clue mcp

Credentials are read from your OS keychain by default; set CLUE_API_USER and
CLUE_API_PASS env vars to override (recommended for portable MCP configs).

```
clue mcp
```

### `clue part-orders`

Part-order operations

#### `clue part-orders update`

Update part-order status (PATCH /partOrder/{id_part_order})

```
clue part-orders update <idPartOrder> --from-file FILE.json [flags]
```

Flags:

- `--confirm` (bool): Explicitly confirm the write
- `--from-file` (string): Path to a JSON file (or - for stdin)

### `clue projects`

Work with project / job records

#### `clue projects by-phase`

Look up projects by phase codes (POST /phase_projects)

```
clue projects by-phase --from-file FILE.json [flags]
```

Flags:

- `--from-file` (string): Path to a JSON file (or - for stdin)

#### `clue projects list`

List projects / jobs

```
clue projects list [flags]
```

Flags:

- `--end-time-utc` (string): Only projects updated at or before this ISO 8601 timestamp
- `--page` (int): Page number
- `--page-size` (int): Items per page
- `--start-time-utc` (string): Only projects updated at or after this ISO 8601 timestamp

#### `clue projects sync`

Bulk-create or bulk-update projects (POST /projects)

```
clue projects sync --from-file FILE.json [flags]
```

Flags:

- `--confirm` (bool): Explicitly confirm the write
- `--from-file` (string): Path to a JSON file (or - for stdin)

### `clue rental-contracts`

Rental contracts + calculations (GET /rentalcontracts)

```
clue rental-contracts [flags]
```

Flags:

- `--end-time-request-utc` (string): ISO 8601 upper bound on contract request time
- `--id` (string): Comma-separated rental contract IDs
- `--page` (int): Page number
- `--page-size` (int): Items per page
- `--start-time-request-utc` (string): ISO 8601 lower bound on contract request time

### `clue timecards`

List timecards (GET /timecards)

```
clue timecards [flags]
```

Flags:

- `--end-time-utc` (string): ISO 8601 upper bound
- `--id-user` (string): Comma-separated user IDs
- `--id-work-order` (string): Comma-separated work order IDs
- `--page` (int): Page number
- `--page-size` (int): Items per page
- `--start-time-utc` (string): ISO 8601 lower bound
- `--status` (string): Comma-separated statuses (PENDING, APPROVED, …)

### `clue users`

Work with user records

#### `clue users list`

GET /users

```
clue users list [flags]
```

Flags:

- `--page` (int): Page number
- `--page-size` (int): Items per page (max 1000)

#### `clue users sync`

Bulk-create or update users (POST /users)

```
clue users sync --from-file FILE.json [flags]
```

Flags:

- `--confirm` (bool): Explicitly confirm the write
- `--from-file` (string): Path to a JSON file (or - for stdin)

### `clue vendors`

List vendors (GET /vendors)

```
clue vendors [flags]
```

Flags:

- `--page` (int): Page number
- `--page-size` (int): Items per page

### `clue version`

Print the clue CLI version

```
clue version
```

### `clue workorders`

Work with work-order records

#### `clue workorders invoices`

List vendor invoices for a work order (GET /workorders/{id_wo}/invoices)

```
clue workorders invoices <idWo>
```

#### `clue workorders list`

GET /workorders

```
clue workorders list [flags]
```

Flags:

- `--end-time-utc` (string): ISO 8601 upper bound
- `--id` (string): Comma-separated equipment IDs
- `--page` (int): Page number
- `--page-size` (int): Items per page (max 1000)
- `--start-time-utc` (string): ISO 8601 lower bound

#### `clue workorders parts`

List part orders for a work order (GET /workorders/{id_wo}/parts)

```
clue workorders parts <idWo>
```

