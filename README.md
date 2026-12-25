# trsum

`trsum` reads newline-delimited request traces and reports latency percentiles for each route. It is a small Go utility for post-processing traces exported from a gateway, proxy, or test harness.

## Quick start

Install or build from source:

```sh
go install github.com/jask5v/trsum@latest
```

Run against a JSONL file:

```sh
trsum traces.jsonl --group route
```

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--group` | `route` | Group key: `route`, `method`, or `status`. |
| `--json` | `false` | Emit a JSON array instead of a table. |
| positional | required | Path to the JSONL trace file. |

Exit status is `0` on success and `1` for usage, parse, or I/O errors.

## Input

Each non-empty line is one JSON object. `latency_ms` is the latency value in milliseconds and must be non-negative when present; a missing value is treated as `0`. `route`, `method`, and `status` are used for grouping when present.

```json
{"route":"/checkout","method":"POST","status":200,"latency_ms":12.4}
{"route":"/checkout","method":"POST","status":200,"latency_ms":18.1}
{"route":"/health","method":"GET","status":200,"latency_ms":3.2}
```

Blank lines are ignored. A malformed line stops processing and reports its line number.

## Output

The default table is sorted by group label:

```text
GROUP      COUNT  P50   P90   P99   MAX   MEAN
/checkout  2      15.25 17.53 18.04 18.10 15.25
/health    1      3.20  3.20  3.20  3.20  3.20
```

Percentiles use linear interpolation between the two nearest sorted samples. `P50`, `P90`, and `P99` are fixed; use `--json` when you need the same fields for downstream processing.

## Development

Run the tests and vet checks:

```sh
go test ./...
go vet ./...
```

The scanner accepts lines up to 1 MiB. Larger records should be split before ingestion.

## Notes

Empty input yields an empty result set: the table prints only its header, while `--json` prints `[]`. Missing grouping keys are reported as `unknown`.
