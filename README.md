# healthpoll-cli

Poll a list of HTTP health endpoints on a fixed interval and print a compact
status table. Configuration is a small INI file, so the same list can be checked
from a laptop or a cron host without extra tooling.

## Quick start

```
go build -o healthpoll .
./healthpoll endpoints.ini --interval 5s
```

Example `endpoints.ini`:

```
[api]
url = http://127.0.0.1:8080/healthz

[queue]
url = http://127.0.0.1:9000/ready
timeout = 1s
expect = 204
```

## Flags

| Flag | Default | Purpose |
| --- | --- | --- |
| `--interval` | `5s` | Delay between polling rounds; accepts Go duration syntax |
| `--once` | `false` | Run a single round and exit |
| `--quiet` | `false` | Skip the table and rely on the exit code |

The positional argument is the path to the endpoint file.

## Endpoint file

Each section is one endpoint. Recognised keys:

| Key | Default | Notes |
| --- | --- | --- |
| `url` | required | Full URL including scheme |
| `timeout` | `3s` | Per-request deadline |
| `expect` | `200` | Status code counted as healthy |

Lines starting with `#` or `;` are ignored. Unknown keys are rejected so typos
fail fast.

## Output

```
ENDPOINT         CODE   LATENCY   STATE
api              200    8ms       ok
queue            503    2ms       fail
```

Endpoints are probed concurrently, so one slow host does not delay the rest.
Rows are sorted by name before printing.

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | Every endpoint matched its expected status |
| `1` | At least one endpoint failed, or the config could not be read |

## Tests

```
go test ./...
go vet ./...
```
