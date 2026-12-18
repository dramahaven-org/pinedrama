# PineDrama metadata connector

> **Current production (2026-12-18):** PineDrama is served by the shared `vshaven-hub` container; this standalone metadata connector is retained only for rollback and historical reference.

Indexes TikTok's public mini-drama collection feed and serves provider-qualified
title metadata at `/v1/dramas`. Discovery follows opaque cursors sequentially and
waits 900 ms between requests. A failed or interrupted pass retains the last
successful snapshot.

The upstream collection response includes a declared episode count and a
title-level limited-free label. Episode listing currently requires an app
session, so this service does not invent premium episode counts, episode IDs or
playability. It never requests playback endpoints. Stored cover URLs are
provider-signed and are refreshed during the regular metadata pass.

Set `CONNECTOR_TOKEN` and optionally `PINEDRAMA_DB` (default `pinedrama.db`),
`ADDR` (default `0.0.0.0:8095`) and `PINEDRAMA_DISCOVERY_ENABLED=false`.
Run `go test ./...` and `go vet ./...` before deployment.
