# Recipe: attribute toll charges to jobs

**The problem.** Once a month, you get a billing file from your toll-transponder provider — one row per toll charge, each with a transponder ID and a date. You need to charge those tolls back to the job (project) the equipment was working on that day. Without CLUE this is a manual spreadsheet exercise.

**What CLUE knows.** For every asset, every day, which project (`idProject`) it was operating on. That's exactly the lookup you need.

**The shape of the join.**

```
tolls.xlsx               fleet.csv                  clue daily-calculations          clue projects list
─────────────────        ──────────────────         ──────────────────────────       ───────────────────
transponder,date,$   →   transponder,idEquipment ⨝ idEquipment,date,idProject,…  ⨝  idProject,name,code
                                                                                       │
                                                                                       ▼
                                                                          tolls × project (billable summary)
```

There are two ways to do this with the `clue` tool: inside Claude Code (MCP), or via a shell pipeline. Both work, pick whichever fits your team.

---

## Option A — Inside Claude Code (MCP)

Install the MCP server once per machine:

```sh
brew install clue-cli/tap/clue       # binary on $PATH
clue auth login                     # stores creds in OS keychain
claude mcp add clue -- clue mcp     # makes the tools available to Claude
```

Then in any Claude Code session, drop both files into the conversation and say:

> Here is our April toll-transponder billing (`tolls.xlsx`) and our transponder-to-equipment mapping (`fleet.csv`). For each toll charge, use CLUE to look up which project (`idProject`) the equipment was assigned to on that date, then produce a per-project summary of total toll costs for April.

Claude will:
1. Read the spreadsheets you provided.
2. Call `daily-calculations` with `--id <comma-separated idEquipment>` and `--from 2026-04-01 --to 2026-04-30`.
3. Call `projects.list` to resolve `idProject` → project name + code.
4. Join in memory, group by project, and hand you back a CSV / Markdown table.

No glue code on your side. The model orchestrates the calls; CLUE returns structured data; the output is whatever shape you asked for.

---

## Option B — Shell pipeline

If you'd rather script it yourself (or wire it into a cron / CI job), use the CLI directly:

```sh
# 1. Make a comma-separated list of the equipment IDs whose tolls you need to attribute.
ids=$(awk -F, 'NR>1 {print $2}' fleet.csv | paste -sd, -)

# 2. Pull the daily project assignment for all those assets in April.
clue daily-calculations \
  --id "$ids" \
  --from 2026-04-01 \
  --to 2026-04-30 \
  --output csv > april-locations.csv

# 3. Pull projects (so you can resolve idProject → human-readable name + code).
clue projects list --output csv > projects.csv
```

You now have three CSVs (`tolls.csv` or your exported `tolls.xlsx`, `april-locations.csv`, `projects.csv`) keyed on stable IDs. Join with any tool you like — DuckDB is the fastest path on macOS:

```sh
duckdb -c "
COPY (
  SELECT
    p.name AS project,
    p.code AS project_code,
    SUM(t.amount) AS total_toll_cost
  FROM read_csv_auto('tolls.csv') t
  JOIN read_csv_auto('fleet.csv') f
    ON t.transponder = f.transponder
  JOIN read_csv_auto('april-locations.csv') l
    ON f.idEquipment = l.idEquipment AND t.date = l.date
  JOIN read_csv_auto('projects.csv') p
    ON l.idProject = p.idProject
  GROUP BY p.name, p.code
  ORDER BY total_toll_cost DESC
) TO 'april-toll-summary.csv' (HEADER, DELIMITER ',');
"
```

Open `april-toll-summary.csv` in Excel and send it to AP.

---

## Notes & gotchas

- **Date range.** `clue daily-calculations` accepts at most a 90-day window per call. For multi-month billing, run it once per month and concatenate.
- **Multi-day records.** If you're attributing tolls to a *single* day, pass `--exclude-multi-days` so the result has exactly one row per (asset, date).
- **Assets that didn't move.** If an asset incurred a toll but has no `daily-calculations` row for that date (e.g. transponder fired while the asset was idle / not telematics-reporting), you'll get a NULL join. Decide in advance how to bill those — usually attributed to the last known project, or kicked to a "needs review" bucket.
- **Authentication.** Both CLI and MCP modes read credentials from the OS keychain populated by `clue auth login`. For CI runs, set `CLUE_API_USER` and `CLUE_API_PASS` env vars instead (they take precedence and aren't persisted).
