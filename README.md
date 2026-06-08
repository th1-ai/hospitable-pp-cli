# Hospitable CLI

**Every Hospitable feature, plus a local SQLite of every reservation, message, and calendar day no other Hospitable tool has.**

Drives the full Hospitable Public API v2 surface (properties, listings, reservations, messages, calendar, reviews, financials) with offline aggregation across every listing. Where Hospitable's MCP and SDKs read one entity at a time, this CLI syncs everything locally so agents can run revenue rollups, gap-night searches, channel comparisons, and message FTS that the API alone can't answer.

## Install

The recommended path installs both the `hospitable-pp-cli` binary and the `pp-hospitable` agent skill (Claude Code, Codex, Cursor, Gemini CLI, GitHub Copilot, and other agents supported by the upstream [`skills`](https://github.com/vercel-labs/skills) CLI) in one shot:

```bash
npx -y @mvanhorn/printing-press-library install hospitable
```

For CLI only (no skill):

```bash
npx -y @mvanhorn/printing-press-library install hospitable --cli-only
```

For skill only — installs the skill into the same agents as the default command above, but skips the CLI binary (use this to update or reinstall just the skill):

```bash
npx -y @mvanhorn/printing-press-library install hospitable --skill-only
```

To constrain the skill install to one or more specific agents (repeatable — agent names match the [`skills`](https://github.com/vercel-labs/skills) CLI):

```bash
npx -y @mvanhorn/printing-press-library install hospitable --agent claude-code
npx -y @mvanhorn/printing-press-library install hospitable --agent claude-code --agent codex
```

### Without Node

The generated install path is category-agnostic until this CLI is published. If `npx` is not available before publish, install Node or use the category-specific Go fallback from the public-library entry after publish.

### Pre-built binary

Download a pre-built binary for your platform from the [latest release](https://github.com/mvanhorn/printing-press-library/releases/tag/hospitable-current). On macOS, clear the Gatekeeper quarantine: `xattr -d com.apple.quarantine <binary>`. On Unix, mark it executable: `chmod +x <binary>`.

<!-- pp-hermes-install-anchor -->
## Install for Hermes

Install the CLI binary first. The installer writes binaries to a per-user managed bin directory by default: `$HOME/.local/bin` on macOS/Linux and `%LOCALAPPDATA%\Programs\PrintingPress\bin` on Windows.

```bash
npx -y @mvanhorn/printing-press-library install hospitable --cli-only
```

Then install the focused Hermes skill.

From the Hermes CLI:

```bash
hermes skills install mvanhorn/printing-press-library/cli-skills/pp-hospitable --force
```

Inside a Hermes chat session:

```bash
/skills install mvanhorn/printing-press-library/cli-skills/pp-hospitable --force
```

Restart the Hermes session or gateway if the newly installed skill is not visible immediately.

## Install for OpenClaw
Install both the CLI binary and the focused OpenClaw skill. The installer defaults binaries to a per-user bin directory (`$HOME/.local/bin` on macOS/Linux, `%LOCALAPPDATA%\Programs\PrintingPress\bin` on Windows):

```bash
npx -y @mvanhorn/printing-press-library install hospitable --agent openclaw
```

Restart the OpenClaw session or gateway if the newly installed skill is not visible immediately.

## Use with Claude Desktop

This CLI ships an [MCPB](https://github.com/modelcontextprotocol/mcpb) bundle — Claude Desktop's standard format for one-click MCP extension installs (no JSON config required).

To install:

1. Download the `.mcpb` for your platform from the [latest release](https://github.com/mvanhorn/printing-press-library/releases/tag/hospitable-current).
2. Double-click the `.mcpb` file. Claude Desktop opens and walks you through the install.
3. Fill in `HOSPITABLE_PUBLIC_BEARER_AUTHORIZATION` when Claude Desktop prompts you.

Requires Claude Desktop 1.0.0 or later. Pre-built bundles ship for macOS Apple Silicon (`darwin-arm64`) and Windows (`amd64`, `arm64`); for other platforms, use the manual config below.

<details>
<summary>Manual JSON config (advanced)</summary>

If you can't use the MCPB bundle (older Claude Desktop, unsupported platform), install the MCP binary and configure it manually.


Install the MCP binary from this CLI's published public-library entry or pre-built release.

Add to your Claude Desktop config (`~/Library/Application Support/Claude/claude_desktop_config.json`):

```json
{
  "mcpServers": {
    "hospitable": {
      "command": "hospitable-pp-mcp",
      "env": {
        "HOSPITABLE_PUBLIC_BEARER_AUTHORIZATION": "<your-key>"
      }
    }
  }
}
```

</details>

## Authentication

Hospitable uses Personal Access Tokens (`HOSPITABLE_TOKEN`) or OAuth2 client credentials. Run `hospitable-pp-cli auth set-token <pat>` once and the doctor surface will warn you when the PAT approaches its 1-year expiry.

## Quick Start

```bash
# Store your PAT in the local config so every command authenticates
hospitable-pp-cli auth set-token "$HOSPITABLE_TOKEN"

# Verify auth and reach the v2 endpoint before doing anything else
hospitable-pp-cli doctor

# Pull reservations, messages, calendar, and reviews into the local store for offline aggregation
hospitable-pp-cli sync --full

# Cross-listing monthly revenue table — the headline novel command
hospitable-pp-cli revenue rollup --by month --year 2026 --agent

# Full-text search across every guest message
hospitable-pp-cli messages search 'refund' --since 2026-01-01 --agent --select reservation_uuid,timestamp,body

```

## Known Gaps

The novel-feature commands below are wired into the CLI surface but their bodies are stubs in this build — they print a `not yet wired` line instead of producing output. Use the core API commands (`reservations`, `messages`, `calendar`, `reviews`) plus `--json` and your own aggregation as the workaround until these are implemented.

- **`revenue rollup`** — stub, no cross-property revenue table yet.
- **`messages search`** — stub, the full-text search query returns no rows; `hospitable-pp-cli search` (generic store FTS) is the working substitute.
- **`calendar gaps`** — stub, gap-night detection not yet implemented.
- **`calendar drift`** — stub, rate-drift snapshots not yet implemented.
- **`channels compare`** — stub, channel-mix aggregation not yet implemented.
- **`messages stale`** — stub, stale-message detection not yet implemented.
- **`reviews coverage`** — stub, unanswered-review aggregation not yet implemented.
- **`reservations funnel`** — stub, time-bucketed funnel aggregation not yet implemented.

## Unique Features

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

## Usage

Run `hospitable-pp-cli --help` for the full command reference and flag list.

## Commands

### properties

Manage vacation rental properties

- **`hospitable-pp-cli properties get`** - Retrieve a specific property by its ID.

**Available includes:**
- user
- listings (required: `listing:read` scope)
- details
- bookings
- **`hospitable-pp-cli properties list`** - Retrieve a list of properties associated with your account.

**Available includes:**
- user
- listings (required: `listing:read` scope)
- details
- bookings
- **`hospitable-pp-cli properties list-search`** - Search for properties with availability and pricing for specific dates.

This endpoint allows you to search up to **3 years** in the future and for a max period of **90 days**.

**Available includes:**
- listings (required: `listing:read` scope)
- details

Requires the customer to have a Self-hosted site created in Direct, with the properties scoped.

### reservations

Manage bookings and reservations

- **`hospitable-pp-cli reservations get`** - Retrieve a specific reservation by its ID.

**Available includes:**
- guest
- user
- financials (required: `financials:read` scope)
- financialsV2 (required: `financials:read` scope)
- listings (required: `listing:read` scope)
- properties (required: `property:read` scope)
- **`hospitable-pp-cli reservations list`** - Retrieve a list of reservations.

**Available includes:**
- guest
- user
- financials (required: `financials:read` scope)
- listings (required: `listing:read` scope)
- properties (required: `property:read` scope)
- review (required: `reviews:read` scope)

We will default to reservations with check-in dates in the next 2 weeks if at least one of these query parameters are not provided:
- `start_date`
- `end_date`
- `date_query`

### reviews

Manage property reviews and ratings


### user

User account and billing information

- **`hospitable-pp-cli user`** - Retrieve information about the authenticated user and their billing details


## Output Formats

```bash
# Human-readable table (default in terminal, JSON when piped)
hospitable-pp-cli properties list

# JSON for scripting and agents
hospitable-pp-cli properties list --json

# Filter to specific fields
hospitable-pp-cli properties list --json --select id,name,status

# Dry run — show the request without sending
hospitable-pp-cli properties list --dry-run

# Agent mode — JSON + compact + no prompts in one flag
hospitable-pp-cli properties list --agent
```

## Agent Usage

This CLI is designed for AI agent consumption:

- **Non-interactive** - never prompts, every input is a flag
- **Pipeable** - `--json` output to stdout, errors to stderr
- **Filterable** - `--select id,name` returns only fields you need
- **Previewable** - `--dry-run` shows the request without sending
- **Explicit retries** - add `--idempotent` to create retries when a no-op success is acceptable
- **Confirmable** - `--yes` for explicit confirmation of destructive actions
- **Piped input** - write commands can accept structured input when their help lists `--stdin`
- **Offline-friendly** - sync/search commands can use the local SQLite store when available
- **Agent-safe by default** - no colors or formatting unless `--human-friendly` is set

Exit codes: `0` success, `2` usage error, `3` not found, `4` auth error, `5` API error, `7` rate limited, `10` config error.

## Health Check

```bash
hospitable-pp-cli doctor
```

Verifies configuration, credentials, and connectivity to the API.

## Configuration

Config file: `~/.config/hospitable-public-pp-cli/config.toml`

Static request headers can be configured under `headers`; per-command header overrides take precedence.

Environment variables:

| Name | Kind | Required | Description |
| --- | --- | --- | --- |
| `HOSPITABLE_PUBLIC_BEARER_AUTHORIZATION` | per_call | Yes | Set to your API credential. |

### agentcookie (optional)

If you use agentcookie to sync secrets across machines, this CLI auto-adopts agentcookie-managed credentials with no extra setup. When the daemon writes to this CLI's config, `hospitable-pp-cli doctor` reports `agentcookie: detected` and `auth-status` labels the source as `agentcookie`. Skip this section if you don't use agentcookie - the CLI works the same as any other.

## Troubleshooting
**Authentication errors (exit code 4)**
- Run `hospitable-pp-cli doctor` to check credentials
- Verify the environment variable is set: `echo $HOSPITABLE_PUBLIC_BEARER_AUTHORIZATION`
**Not found errors (exit code 3)**
- Check the resource ID is correct
- Run the `list` command to see available items

### API-specific
- **`401 Unauthorized` from every command** — Run `hospitable-pp-cli auth set-token <pat>` with a fresh PAT from my.hospitable.com → Apps → API access
- **`include=property` returns no nested property data** — Use the documented plural form: `--include properties` — this CLI normalizes it but raw requests must use the plural form
- **`Calendar update rate-limited (429)`** — Hospitable's calendar endpoint caps at 1000 req/min; rerun with `--throttle 10` or batch via `--stdin` to spread writes
- **`Public API access denied` for your account** — Essentials-plan accounts are locked out of the API; upgrade in my.hospitable.com or contact Hospitable support

## Sources & Inspiration

This CLI was built by studying these projects and resources:

- [**keithah/hospitable-python**](https://github.com/keithah/hospitable-python) — Python (2 stars)
- [**keithah/hospitable-go**](https://github.com/keithah/hospitable-go) — Go (1 stars)
- [**dmbr0/ex_hospitable**](https://github.com/dmbr0/ex_hospitable) — Elixir (1 stars)
- [**hospitable-mcp-official**](https://mcp.hospitable.com/mcp) — Remote
- [**kacao/hospitable**](https://github.com/kacao/hospitable) — TypeScript
- [**FBRMike/hospitable-mcp**](https://github.com/FBRMike/hospitable-mcp) — Python

Generated by [CLI Printing Press](https://github.com/mvanhorn/cli-printing-press)
