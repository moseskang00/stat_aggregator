# stat_aggregator

Backend for a Premier League stats site. One Go module with two programs:

- `cmd/api`: the HTTP API the frontend calls. Runs all the time and only reads from the database.
- `cmd/ingest`: the scheduled ingester. Fetches from football-data.org and FPL, writes to the database, then exits. (Fetching works; saving to the database is not built yet.)

## Layout

```
stat_aggregator/
├── go.mod / go.sum        module definition and pinned dependencies
├── cmd/
│   ├── api/main.go        reads config, starts the server
│   └── ingest/main.go     fetches data (-check, -dry-run)
└── internal/              code only this module can import
    ├── api/               HTTP layer
    │   ├── routes.go      router, middleware, every URL in one place
    │   ├── health.go      GET /health
    │   └── health_test.go
    ├── config/            loads .env and environment variables
    ├── ingest/            fetch + transform; clients in footballdata/ and fpl/
    ├── store/             all database queries (empty)
    └── models/            shared structs like Team and Match
```

## Requirements

Go 1.24 or newer (`go version` to check).

## Run the API (PowerShell)

```powershell
go run ./cmd/api
```

It listens on port 8080 by default. 
```

## Run the ingester

Needs `FOOTBALL_DATA_API_KEY`: copy `.env.example` to `.env` and fill it in.

```powershell
go run ./cmd/ingest -check     # one call to each API, prints OK/FAIL
go run ./cmd/ingest -dry-run   # fetch everything and print a summary (saves nothing yet)
```

## Run the tests

```powershell
go test ./...
```

## TODO

- [ ] Create GCP project and wire it to my shi
- [ ] Terraform my shi infrastructure