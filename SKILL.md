---
name: pp-hospitable
description: "Every Hospitable feature, plus a local SQLite of every reservation, message Trigger phrases: `list my hospitable reservations`, `find guest messages about <topic>`, `show revenue across my hospitable properties`, `which hospitable reviews haven't been responded to`, `use hospitable`, `run hospitable`."
author: "DigiGrowthAgency"
license: "Apache-2.0"
argument-hint: "<command> [args] | install cli|mcp"
allowed-tools: "Read Bash"
metadata:
  openclaw:
    requires:
      bins:
        - hospitable-pp-cli
---

# Hospitable — Printing Press CLI

## Prerequisites: Install the CLI

This skill drives the `hospitable-pp-cli` binary. **You must verify the CLI is installed before invoking any command from this skill.** If it is missing, install it first:

1. Install via the Printing Press installer. It defaults binaries to `$HOME/.local/bin` on macOS/Linux and `%LOCALAPPDATA%\Programs\PrintingPress\bin` on Windows:
   ```bash
   npx -y @mvanhorn/printing-press-library install hospitable --cli-only
   ```
2. Verify: `hospitable-pp-cli --version`
3. Ensure the reported install directory is on `$PATH` for the agent/runtime that will invoke this skill.

If the `npx` install fails before this CLI has a public-library category, install Node or use the category-specific Go fallback after publish.

If `--version` reports "command not found" after install, the runtime cannot see the binary directory on `$PATH`. Do not proceed with skill commands until verification succeeds.

Drives the full Hospitable Public API v2 surface (properties, listings, reservations, messages, calendar, reviews, financials) with offline aggregation across every listing. Where Hospitable's MCP and SDKs read one entity at a time, this CLI syncs everything locally so agents can run revenue rollups, gap-night searches, channel comparisons, and message FTS that the API alone can't answer.

## When to Use This CLI

Reach for this CLI when an agent needs cross-listing answers Hospitable's UI doesn't expose: monthly revenue rollups, unanswered guest messages across all properties, gap-night discount candidates, rate drift detection, channel mix comparisons. The local SQLite store survives across runs so repeat queries are instant.

## Unique Capabilities

These capabilities aren't available in any other tool for this API.

### Local state that compounds
- **`revenue rollup`** — See monthly revenue across every property in one table without per-listing export and spreadsheet stitching.

  _Ops needs cross-listing revenue answers Hospitable's UI doesn't surface; agents reach for this instead of writing custom sync scripts._

  ```bash
  hospitable-pp-cli revenue rollup --by month --year 2026 --agent
  ```
- **`messages search`** — Search every guest message across every reservation in one query — find complaints, refund requests, or topic threads instantly.

  _When an ops manager needs to find every conversation about a topic across a year of bookings, this is the only way without exporting to spreadsheets._

  ```bash
  hospitable-pp-cli messages search 'broken AC' --since 2026-01-01 --agent
  ```
- **`calendar gaps`** — Find unbooked nights sandwiched between reservations — the discount-or-lose-it gaps every short-term rental ops team chases.

  _Direct revenue lever — agents can act on gaps with promo rules._

  ```bash
  hospitable-pp-cli calendar gaps --property <uuid> --min-nights 2 --max-nights 5 --agent
  ```
- **`calendar drift`** — Show how nightly rates have changed over a window for a property — catches accidental edits and dynamic pricing surprises.

  _Confirms whether a price-management script (PriceLabs, Beyond, Wheelhouse) behaved as expected._

  ```bash
  hospitable-pp-cli calendar drift --property <uuid> --window 30d --agent
  ```
- **`channels compare`** — Compare Airbnb vs Vrbo vs Booking.com vs Direct on bookings, revenue, and ADR — across all listings in one view.

  _Channel mix is a top business question for STR operators; agents can produce the answer directly._

  ```bash
  hospitable-pp-cli channels compare --year 2026 --agent
  ```

### Agent-native plumbing
- **`messages stale`** — Surface every reservation where the last guest message went unanswered for more than N hours — across all properties.

  _Guest-comms SLA enforcement; agents can route stale threads to on-call._

  ```bash
  hospitable-pp-cli messages stale --hours 6 --agent
  ```
- **`reviews coverage`** — Show every review that hasn't been responded to, by property and date — the back-office task always behind schedule.

  _Review response rate is an Airbnb superhost ranking factor; this surfaces the gap directly._

  ```bash
  hospitable-pp-cli reviews coverage --since 2026-01-01 --agent
  ```
- **`reservations funnel`** — Bucket bookings, check-ins, and cancellations by day/week/month to see lead-time and cancellation trends.

  _Forecasting and cancellation-rate watchpoints in one command._

  ```bash
  hospitable-pp-cli reservations funnel --window 90d --agent
  ```

## Command Reference

**properties** — Manage vacation rental properties

- `hospitable-pp-cli properties get` — Retrieve a specific property by its ID.
- `hospitable-pp-cli properties list` — Retrieve a list of properties associated with your account.
- `hospitable-pp-cli properties list-search` — Search for properties with availability and pricing for specific dates.

**reservations** — Manage bookings and reservations

- `hospitable-pp-cli reservations get` — Retrieve a specific reservation by its ID.
- `hospitable-pp-cli reservations list` — Retrieve a list of reservations.

**reviews** — Manage property reviews and ratings


**user** — User account and billing information

- `hospitable-pp-cli user` — Retrieve information about the authenticated user and their billing details


### Finding the right command

When you know what you want to do but not which command does it, ask the CLI directly:

```bash
hospitable-pp-cli which "<capability in your own words>"
```

`which` resolves a natural-language capability query to the best matching command from this CLI's curated feature index. Exit code `0` means at least one match; exit code `2` means no confident match — fall back to `--help` or use a narrower query.

## Recipes

### Find every unanswered guest message older than 6 hours

```bash
hospitable-pp-cli messages stale --hours 6 --agent --select reservation_uuid,property_name,last_inbound,body
```

Surfaces the SLA-violating threads for triage; pair with `--json | jq` to route to Slack.

### Search every guest message for a topic across the year

```bash
hospitable-pp-cli messages search 'broken AC' --since 2026-01-01 --agent --select reservation_uuid,timestamp,channel,body
```

Cross-reservation FTS over the local store; impossible against the API directly. Uses `--select` to keep the payload tight.

### Spot gap nights to discount this week

```bash
hospitable-pp-cli calendar gaps --min-nights 2 --max-nights 5 --within 14d --agent
```

Joins calendar + reservations to find unbooked sandwiches; agents can act on these with promo updates.

### Compare channel performance year-over-year

```bash
hospitable-pp-cli channels compare --year 2026 --compare-to 2025 --agent
```

Channel mix is a top STR business question; this answers it in one shot.

## Auth Setup

Hospitable uses Personal Access Tokens (`HOSPITABLE_TOKEN`) or OAuth2 client credentials. Run `hospitable-pp-cli auth set-token <pat>` once and the doctor surface will warn you when the PAT approaches its 1-year expiry.

Run `hospitable-pp-cli doctor` to verify setup.

## Agent Mode

Add `--agent` to any command. Expands to: `--json --compact --no-input --no-color --yes`.

- **Pipeable** — JSON on stdout, errors on stderr
- **Filterable** — `--select` keeps a subset of fields. Dotted paths descend into nested structures; arrays traverse element-wise. Critical for keeping context small on verbose APIs:

  ```bash
  hospitable-pp-cli properties list --agent --select id,name,status
  ```
- **Previewable** — `--dry-run` shows the request without sending
- **Offline-friendly** — sync/search commands can use the local SQLite store when available
- **Non-interactive** — never prompts, every input is a flag
- **Explicit retries** — use `--idempotent` only when an already-existing create should count as success

### Response envelope

Commands that read from the local store or the API wrap output in a provenance envelope:

```json
{
  "meta": {"source": "live" | "local", "synced_at": "...", "reason": "..."},
  "results": <data>
}
```

Parse `.results` for data and `.meta.source` to know whether it's live or local. A human-readable `N results (live)` summary is printed to stderr only when stdout is a terminal AND no machine-format flag (`--json`, `--csv`, `--compact`, `--quiet`, `--plain`, `--select`) is set — piped/agent consumers and explicit-format runs get pure JSON on stdout.

## Agent Feedback

When you (or the agent) notice something off about this CLI, record it:

```
hospitable-pp-cli feedback "the --since flag is inclusive but docs say exclusive"
hospitable-pp-cli feedback --stdin < notes.txt
hospitable-pp-cli feedback list --json --limit 10
```

Entries are stored locally at `~/.local/share/hospitable-pp-cli/feedback.jsonl`. They are never POSTed unless `HOSPITABLE_FEEDBACK_ENDPOINT` is set AND either `--send` is passed or `HOSPITABLE_FEEDBACK_AUTO_SEND=true`. Default behavior is local-only.

Write what *surprised* you, not a bug report. Short, specific, one line: that is the part that compounds.

## Output Delivery

Every command accepts `--deliver <sink>`. The output goes to the named sink in addition to (or instead of) stdout, so agents can route command results without hand-piping. Three sinks are supported:

| Sink | Effect |
|------|--------|
| `stdout` | Default; write to stdout only |
| `file:<path>` | Atomically write output to `<path>` (tmp + rename) |
| `webhook:<url>` | POST the output body to the URL (`application/json` or `application/x-ndjson` when `--compact`) |

Unknown schemes are refused with a structured error naming the supported set. Webhook failures return non-zero and log the URL + HTTP status on stderr.

## Named Profiles

A profile is a saved set of flag values, reused across invocations. Use it when a scheduled agent calls the same command every run with the same configuration - HeyGen's "Beacon" pattern.

```
hospitable-pp-cli profile save briefing --json
hospitable-pp-cli --profile briefing properties list
hospitable-pp-cli profile list --json
hospitable-pp-cli profile show briefing
hospitable-pp-cli profile delete briefing --yes
```

Explicit flags always win over profile values; profile values win over defaults. `agent-context` lists all available profiles under `available_profiles` so introspecting agents discover them at runtime.

## Exit Codes

| Code | Meaning |
|------|---------|
| 0 | Success |
| 2 | Usage error (wrong arguments) |
| 3 | Resource not found |
| 4 | Authentication required |
| 5 | API error (upstream issue) |
| 7 | Rate limited (wait and retry) |
| 10 | Config error |

## Argument Parsing

Parse `$ARGUMENTS`:

1. **Empty, `help`, or `--help`** → show `hospitable-pp-cli --help` output
2. **Starts with `install`** → ends with `mcp` → MCP installation; otherwise → see Prerequisites above
3. **Anything else** → Direct Use (execute as CLI command with `--agent`)

## MCP Server Installation

Install the MCP binary from this CLI's published public-library entry or pre-built release, then register it:

```bash
claude mcp add hospitable-pp-mcp -- hospitable-pp-mcp
```

Verify: `claude mcp list`

## Direct Use

1. Check if installed: `which hospitable-pp-cli`
   If not found, offer to install (see Prerequisites at the top of this skill).
2. Match the user query to the best command from the Unique Capabilities and Command Reference above.
3. Execute with the `--agent` flag:
   ```bash
   hospitable-pp-cli <command> [subcommand] [args] --agent
   ```
4. If ambiguous, drill into subcommand help: `hospitable-pp-cli <command> --help`.
