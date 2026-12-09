# eco-finance-analytics-engine

A deterministic portfolio cash-flow aggregator for operational reporting.

## What it does

`analyticsengine.SummarizeCashFlows` validates dated `cash_credit` and `cash_debit` records, rejects duplicate event IDs and unsupported activity types, and groups accepted events by portfolio, date, and currency. Results include credit/debit totals, net movement in integer minor units, and event counts, sorted consistently for reproducible reports.

The command-line example is synthetic and illustrative. The engine is read-only with respect to real portfolios: it does not execute trades, process payments, accept credentials, or give investment or credit advice.

## Run and validate

```powershell
go run ./cmd/demo
gofmt -w .
go vet ./...
go test ./...
go build ./...
```

See [architecture](docs/architecture.md) and the [project overview](docs/index.html).
