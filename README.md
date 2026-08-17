# cron-next

A small standard-library-only cron toolkit: parse five-field cron expressions
(minute hour dom month dow), compute upcoming run times, and render a plain
English description.

## Build & Test

```sh
go build ./...
go test ./...
```

## Usage

```sh
cron-next next  "0 9 * * 1-5"                 # first run after now (UTC)
cron-next next  -from 2026-08-17T10:00:00Z "*/15 * * * *"
cron-next runs  -n 5 "0 0 1 */2 *"            # next 5 runs
cron-next describe "30 8 * * mon-fri"
```

Supported syntax per field: `*`, `*/n`, `a`, `a-b`, `a-b/n`, comma lists,
month names (jan..dec), weekday names (sun..sat, 7 = sunday). If both dom and
dow are restricted the expression matches when either side matches (Vixie
cron semantics).

## Packages

- `internal/cron` — expression parsing and next-run search
- `internal/schedule` — run series expansion and window queries
- `internal/describe` — human readable summaries

## Example

See `example/cron-examples.txt` for a list of expressions to try.
