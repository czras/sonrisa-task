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
