# stat_aggregator

Backend for a Premier League stats site. One Go module with two programs:

- `cmd/api`: the HTTP API the frontend calls. Runs all the time and only reads from the database.
- `cmd/ingest`: the scheduled ingester. Fetches from football-data.org and FPL, writes to the database, then exits. (Stub for now.)

## Layout

```
stat_aggregator/
├── go.mod / go.sum        module definition and pinned dependencies
├── cmd/
│   ├── api/main.go        reads config, starts the server
│   └── ingest/main.go     runs one ingestion pass (stub)
└── internal/              code only this module can import
    ├── api/               HTTP layer
    │   ├── routes.go      router, middleware, every URL in one place
    │   ├── health.go      GET /health
    │   └── health_test.go
    ├── ingest/            fetch + transform per data source (empty)
    ├── store/             all database queries (empty)
    └── models/            shared structs like Team and Match (empty)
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

```powershell
go run ./cmd/ingest
```

## Run the tests

```powershell
go test ./...
```

## TODO

- [ ] Create GCP project and wire it to my shi
- [ ] Terraform my shi infrastructure