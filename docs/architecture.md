# Architecture

## Cash-flow aggregation

`internal/analyticsengine` exposes a pure function over typed `CashEvent` rows. The accepted operations are `cash_credit` and `cash_debit`; event IDs are unique across the batch. Each row requires a canonical ISO date, uppercase three-letter currency, portfolio ID, and positive signed-64-bit-compatible minor-unit amount.

## Aggregation and output

Events are grouped by `(portfolio, date, currency)`. The engine reports credit and debit totals, `net = credits - debits`, and event count. Checked additions reject overflow. Results are sorted by portfolio, date, and currency, and no floating-point or exchange-rate logic is involved.

## Boundaries

Only deterministic summaries are produced; no holdings are changed, no trades/payments are executed, and no advice is generated. The CLI data is synthetic. Tests cover aggregation, deterministic ordering, malformed input, duplicate IDs, empty input, and overflow.
