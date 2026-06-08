# Hospitable Absorb Manifest

## Ecosystem Scan
- **Official Hospitable MCP** (`mcp.hospitable.com/mcp`) — remote OAuth, covers properties/reservations/messages/calendar/payouts
- **keithah/hospitable-python** — Python SDK, MIT, full surface coverage, auto-retries on 429
- **keithah/hospitable-go** — Go SDK, surface coverage TBD (sparse README)
- **kacao/hospitable** — TypeScript SDK, light
- **FBRMike/hospitable-mcp** — community Python MCP
- **Zapier MCP** integration
- **dmbr0/ex_hospitable** — Elixir client

## Absorbed (match or beat everything that exists)

| # | Feature | Best Source | Our Implementation | Added Value |
|---|---------|-------------|--------------------|-------------|
| 1 | List properties | Hospitable MCP, keithah-python | `properties list` | `--json`, `--select`, offline cache, FTS over name/address |
| 2 | Get property | All SDKs | `properties get <uuid>` | `--json --select`, local cache fallback |
| 3 | Search properties (availability filter) | Python SDK | `properties search` | `--json`, scriptable, `--dry-run` |
| 4 | List listings (channel-mapped) | Python SDK | `listings list` | `--json`, channel filter |
| 5 | List reservations (date range, status, include) | Hospitable MCP, Python SDK | `reservations list` | `include` hides `properties` plural footgun, FTS+SQL post-fetch |
| 6 | Get reservation | All SDKs | `reservations get <uuid>` | `--include guest,property,financials` normalized |
| 7 | List messages per reservation | Hospitable MCP, Python SDK | `messages list --reservation <uuid>` | Cross-reservation aggregation via store |
| 8 | Send guest message | Hospitable MCP, Python SDK | `messages send --reservation <uuid>` | `--dry-run`, templated bodies |
| 9 | List calendar days per property | Python SDK | `calendar list --property <uuid>` | Date-range filter, JSON+CSV |
| 10 | Update calendar (price/availability/min-stay) | Hospitable MCP, Python SDK | `calendar update --property <uuid>` | `--dry-run`, batch via `--stdin`, idempotent |
| 11 | List reviews per property | Python SDK | `reviews list --property <uuid>` | Channel + rating filter, cross-property aggregation |
| 12 | Respond to review | Python SDK | `reviews respond <uuid>` | `--dry-run`, `--body-file` |
| 13 | List webhooks | Python SDK | `webhooks list` | `--json`, FTS over targets |
| 14 | Register webhook | Python SDK | `webhooks register` | `--dry-run`, validation |
| 15 | Delete webhook | Python SDK | `webhooks delete <id>` | `--dry-run`, confirmation |
| 16 | List financials (per reservation include) | Python SDK | `financials list` | Cross-reservation aggregation, currency-aware rollups |
| 17 | Account / user info | Python SDK | `user me` | `--json`, doctor surface |
| 18 | OAuth client credentials flow | Docs | `auth login --client-credentials` | First-class partner-mode auth |
| 19 | PAT auth | All SDKs | `auth set-token`, `HOSPITABLE_TOKEN` env | Doctor checks token expiry warning |
| 20 | Rate-limit aware retries | Python SDK | Built into client | `cliutil.AdaptiveLimiter`, surfaces typed `RateLimitError` |

## Transcendence (only possible with our approach)

| # | Feature | Command | Why Only We Can Do This |
|---|---------|---------|-------------------------|
| 1 | Cross-property revenue rollup by month | `revenue rollup --by month --year 2026` | Requires local join of reservations + financials across all properties + currency normalization. The API only paginates per-listing reservations. |
| 2 | Message cross-reservation full-text search | `messages search "broken AC"` | API only allows per-reservation message reads. Local SQLite FTS over all message bodies enables ops-style searches the UI can't do. |
| 3 | Gap-night finder (unbooked nights between bookings) | `calendar gaps --property <uuid> --min-nights 2 --max-nights 5` | Requires local calendar + reservation join with date-arithmetic the API doesn't expose. |
| 4 | Rate drift detector (price changes over time) | `calendar drift --property <uuid> --window 30d` | Requires historical calendar snapshots in store. API only returns current state. |
| 5 | Channel performance comparison | `channels compare --year 2026` | Requires aggregating reservations by channel field across all listings — no single endpoint provides this. |
| 6 | Stale unanswered guest message detector | `messages stale --hours 6` | Requires cross-reservation scan + lastInbound timestamp; the API has no such filter. |
| 7 | Review response coverage report | `reviews coverage --since 2026-01-01` | Local aggregation of reviews ∩ responses across properties. Identifies unanswered reviews ops should respond to. |
| 8 | Reservation funnel: bookings vs check-ins vs cancellations | `reservations funnel --window 90d` | Local time-bucketed aggregation; the API ships raw lists. |

All 8 transcendence features score >=5/10 (workflow-relevant, only-possible-with-store, real ops use case).

## Stubs / Caveats
- **Booking.com / Vrbo sync issues** are upstream channel problems Hospitable surfaces but doesn't fix; the CLI exposes the data, doesn't paper over the bugs.
- **OAuth client credentials**: shipped if docs cover it cleanly; otherwise PAT only for v1, OAuth deferred behind `auth login --partner` stub.
- **Webhook payload signing verification**: documentation-pending — ship without verify helper unless docs/SDK clarify.

## Source Priority
- Single source. Hospitable is one API; no combo CLI.
