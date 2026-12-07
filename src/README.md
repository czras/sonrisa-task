# Sonrisa application foundation

## Run locally

Requires Go 1.23 or newer.

```sh
cd src
go mod tidy
go run .
```

Open http://localhost:8080/subscriptions. The demo currently uses a fixed local identity
(`demo@example.test`); this is for local demonstration only, not production authentication.
SQLite data defaults to `data/sonrisa.db`.

Configuration:
- `ADDR`: listen address (default `:8080`)
- `DATABASE_PATH`: SQLite file (default `data/sonrisa.db`)

The subscription model enforces ownership through `user_id`; the current demo handler
uses one fixed user until authentication is implemented.

## Ingestion (Milestone 4)

The source adapter is available programmatically through `USGSClient.Fetch` and
`Store.IngestUSGS`. It reads the USGS all-day GeoJSON feed, persists normalized events,
and creates pending email delivery jobs for newly observed matches. It does not send
notifications and is not scheduled or exposed as an HTTP endpoint yet.

See `../artifacts/0009-m4-ingestion-and-matching.md` for matching, deduplication,
validation, and known geography-classification limitations.
