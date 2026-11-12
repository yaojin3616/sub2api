# Rate-limit diagnostics in Ops error details

Admin error detail responses expose `rate_limit_source` (`local`, `upstream`,
`unknown`) and `rate_limit_type` (`concurrency`, `tpm`, `rpm`, `quota`, `unknown`).
These are computed on reads, including historical errors, without a migration.
They do not change gateway responses, retry behavior, or SLA calculations.

Explicit gateway concurrency/queue and billing codes take precedence over
earlier upstream retry context. Other errors use the stored business-limit and
source attribution. Provider diagnostics determine the upstream limit type;
request payloads and earlier retry events are excluded. A generic 429, missing
diagnostics, or conflicting limit dimensions produce an unknown type.

The detail dialog shows the request's API Key ID, joined name and deletion
status, plus the existing error-time key prefix. Full credentials are never
added to this response. Renaming a key changes its displayed name; the ID
remains the stable identifier.

Upgrade base: upstream/main `530c5e3a4` (VERSION 0.2.21), fast-forwarded from
`8e92c892b`. This includes upstream migrations 249 and 250; apply the normal
database backup and migration procedure when subsequently deploying.

## 115 deployment — 2026-11-12

- Updated the systemd service at `/opt/sub2api/sub2api` from 0.2.19 to
  `0.2.21-ops.20261112`, including the embedded frontend and runtime resources.
- Binary SHA-256: `b20d2308abd52a26993b90122b7cc6b6a122c64fb2fb4b0b950cb67dd6e93474`.
- Root-only backups, source snapshot, feature patch and startup log are in
  `/opt/sub2api-releases/ops-upgrade-20261112/`. The custom-format database dump
  was verified with `pg_restore --list` before replacing the executable.
- Existing application configuration and encryption environment were retained.
  Migration count increased from 300 to 302; the new cost index and cache-write
  lifetime migrations were confirmed in `schema_migrations`.
- Verified the running process version, active systemd state, HTTP 200 for `/`
  and `/health` on port 8080, and an exact hash match for the served frontend
  asset containing the Key and rate-limit detail UI.
- Remote pricing hash retrieval timed out at startup; the service subsequently
  loaded 269 models from its local pricing file and initialized successfully.
- Authenticated visual acceptance and a live model request were not performed.
  The user-facing preview is `http://192.168.106.115:8080`.

## Preserve Bisheng Router UI

The initial upgrade used a stale local `origin/main` reference and omitted the
Router UI. The actual remote main is `4ddb2169f791b73ed6f7b6e156144b141df198ea`.
Its tree and signed commit were verified through the GitHub API and merged into
the upgrade branch, retaining the landing page, DSH styles, navigation, channel
directory, charts, site name and configured-logo behavior. Overlapping upstream
changes to API Key usage loading and 12h cache pricing remain in the merged UI.

The Vite project's TypeScript include list now includes `src/utils/siteName.ts`,
which the customized Vite configuration imports. The UI and monitoring regression
suite passed 79 tests before building the corrected deployment.
