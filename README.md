# batchrun-go

Runs one command per JSONL job with a fixed worker limit. Job arguments and environment variables come from each line; results keep input order.

## Quick start

```sh
git clone https://github.com/opdeal11/batchrun-go
cd batchrun-go
go build -o batchrun .
./batchrun jobs.jsonl --concurrency 4 -- ./job.sh
```

`jobs.jsonl`:

```json
{"id":"eval-001","args":["--case","a"],"env":{"MODEL":"m1"},"timeout_ms":15000}
{"id":"eval-002","args":["--case","b"],"env":{"MODEL":"m1"}}
```

The command runs once per line. Job arguments are appended after the base command.

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--concurrency` | `1` | Maximum number of jobs running at once. |
| `--timeout` | `30s` | Default timeout for each job. |
| `--report-url` | empty | POST a JSON summary when the batch ends. |
| `--dry-run` | `false` | Print commands without running them. |

The jobs file is the only positional argument before `--`. Everything after `--` is the command.

## Job format

| Field | Type | Required | Notes |
| --- | --- | --- | --- |
| `id` | string | no | Generated as `line-N` when missing. |
| `args` | array | no | Extra arguments for this job. |
| `env` | object | no | Extra environment variables. |
| `timeout_ms` | number | no | Per-job timeout override. |

Each process gets `BATCHRUN_JOB_ID` in its environment. Stdout and stderr are combined in the result.

## Sample output

```text
eval-001 exit=0 842ms
eval-002 exit=1 1203ms
```

Exit codes: `0` all jobs passed, `1` at least one job or report failed, `2` usage or input error.

## Report payload

`--report-url` sends this shape:

```json
{"jobs":2,"failed":1,"results":[{"id":"eval-001","exit_code":0,"duration_ms":842}]}
```

## Tests

```sh
go test ./...
```
