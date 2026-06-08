# Hospitable CLI Brief

## API Identity
- Domain: Short-term rental property management (vacation rentals, channel mgmt for Airbnb/Vrbo/Booking.com)
- Users: Vacation rental managers, ops teams running 5-500+ STR properties
- Data profile: Properties (small N, mostly static), reservations (1000s+, the heaviest entity), messages (10,000s+ across account), calendar days (per-property pricing/availability), reviews

## Reachability Risk
- **Low.** No GitHub issues report 403s, deprecations, or blocks. API runs on `public.api.hospitable.com` (own gateway, no Cloudflare WAF). Live probe: `https://public.api.hospitable.com/v2/properties` returns 401 unauthenticated (expected — API is alive).
- Documented rate limits are generous: calendar 1000 req/min, messages 2/min per reservation + 50/5min global.
- Essentials plan blocks API entirely — surprise lockout for low-tier users.

## Top Workflows
1. **Pull reservations across all listings** with date range, status filter, and `include=guest,properties,financials`. Most common ops workflow.
2. **Update calendar pricing / availability** in bulk (`PUT /properties/{uuid}/calendar`) — set rates, block dates, adjust min-stay.
3. **Send/receive guest messages** (`GET + POST /reservations/{uuid}/messages`) for automation, templates, triage.
4. **List + respond to reviews** (`GET /properties/{uuid}/reviews`, `POST /reviews/{uuid}/respond`).
5. **Search properties** with availability filter (`GET /properties/search`).

## Data Layer
- Primary entities: reservations, messages, calendar days, reviews
- Sync cursor: reservation updated_at + paginated list
- FTS/search: messages (cross-reservation), reviews (cross-property)
- Pass-through (no store): single-property reads, write ops

## Codebase Intelligence
- Source: keithah/hospitable-python SDK + Hospitable Developer Portal (Stoplight)
- Auth: Bearer PAT (`Authorization: Bearer <token>`, env `HOSPITABLE_TOKEN`); OAuth2 Client Credentials for partner flows (env `HOSPITABLE_CLIENT_ID`, `HOSPITABLE_CLIENT_SECRET`)
- Data model: JSON:API-style with `include` query param; **`include=properties` (plural) is the documented form even for single-reservation reads** — this is a known footgun the CLI must hide
- Rate limiting: calendar 1000/min, messages 2/min/reservation + 50/5min global; SDK retries on 429
- Architecture: REST + JSON, pagination via `page` + `per_page` (default 10, max 100), `meta` block in responses
- No OpenAPI spec — docs are Stoplight-rendered HTML only. Every SDK is hand-rolled.
- v1 sunset Feb 2025; v2 is current at `https://public.api.hospitable.com/v2`

## Product Thesis
- Name: hospitable-pp-cli
- Why it should exist:
  - Hospitable's official MCP exists but is a remote OAuth-only service (`mcp.hospitable.com`) — no offline, no local store, no aggregation across years.
  - The Python SDK is hand-rolled, maintained by one community user, no shell-pipeable CLI surface.
  - PMS operators need cross-listing aggregation (revenue by month, message volume by channel, calendar gap analysis) — currently impossible without exporting + spreadsheets.
  - The `include=properties` plural footgun is a real DX bug — CLI hides it.
- The differentiator: SQLite store of reservations + messages + calendar days lets you ask questions Hospitable's UI can't: "all guest complaints across all properties last quarter," "rate drift across this property's last 90 days," "gap nights I could discount."

## Build Priorities
1. Auth (`HOSPITABLE_TOKEN` PAT bearer) + doctor + config
2. Spec-derived commands for properties, reservations (with `include`), messages, calendar, reviews, listings, financials
3. Sync + SQLite store for reservations, messages, calendar days, reviews
4. Transcendence: cross-listing aggregations, gap-night finder, message search, revenue rollups
