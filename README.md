# rlimit-bucket

A per-key token bucket limiter for request streams. The CLI reads one key per line from standard input and prints aggregate and per-key decision counts.

## Quick start

```sh
git clone https://github.com/woubleu2love/rlimit-bucket
cd rlimit-bucket
go build -o rlimit .
printf 'api:alice\napi:alice\napi:alice\napi:bob\n' | ./rlimit --rate 5 --burst 2
```

```text
allowed=3 rejected=1 keys=2
```

The same run with `--json` exposes the per-key counters:

```sh
printf 'api:alice\napi:alice\napi:alice\n' | ./rlimit --rate 5 --burst 2 --json
```

```json
{
  "allowed": 2,
  "rejected": 1,
  "keys": {
    "api:alice": {
      "allowed": 2,
      "rejected": 1
    }
  }
}
```

## Input model

Each non-empty line is a key. Leading and trailing whitespace is trimmed. Blank lines are ignored. Keys are opaque strings; the limiter does not parse prefixes or namespaces.

The token bucket is created on first use. It starts full, capped at `--burst`, and refills at `--rate` tokens per second. A request is allowed when at least one token is available.

## Options

| Flag | Default | Meaning |
| --- | --- | --- |
| `--rate` | required | Tokens added per second per key |
| `--burst` | required | Maximum tokens stored per key |
| `--json` | false | Emit structured per-key counters |

Both numeric flags must be positive. Invalid values exit with status 1 after printing an error to standard error.

## Output

Text mode prints one summary line:

```text
allowed=3 rejected=1 keys=2
```

JSON mode prints an object with `allowed`, `rejected`, and a `keys` map. Counter values are integer totals for the current process; there is no persistence layer.

## Design notes

The limiter keeps one bucket per observed key and serializes access with a mutex. Refill is computed lazily from the elapsed time since the previous decision, so idle keys cost no background work.

The implementation intentionally avoids clocks injected by environment variables. Tests use an explicit `now` function. For hook integration, pipe keys from a pre-receive or post-checkout script and treat a non-zero rejected count as advisory output rather than a blocking gate.

## Development and tests

```sh
gofmt -w .
go vet ./...
go test ./...
```

The test suite covers burst capacity, refill behaviour, independent keys, and JSON output. See `docs/DESIGN.md` for the state transition notes and trade-offs.

## Limits

The map grows with distinct keys. Long-running deployments should rotate the process or add an eviction policy before memory becomes a concern. Time moves forward monotonically in normal use; clock jumps are not corrected.
