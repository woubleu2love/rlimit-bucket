# Design notes

## Model

The limiter uses a token bucket per key. A bucket stores a fractional token count, a refill rate in tokens per second, a burst ceiling, and the last observed time.

A request consumes one token. If no token is available the request is rejected and the rejected counter for that key increases. The process exits after standard input closes; counters are intentionally in-memory.

## State transitions

On each decision:

1. Compute elapsed seconds since the bucket's last update.
2. Add elapsed multiplied by rate to the token count.
3. Cap the token count at burst.
4. Consume one token when the count is at least one.

The cap matters when a key is idle for a long period. Without it, a single key could accumulate enough credit to exceed the configured burst.

## Concurrency

`Limiter.Allow` holds a mutex while it reads or creates the bucket and while the bucket mutates. This keeps counters consistent when stdin processing is replaced by a concurrent caller in tests or library use.

The current CLI is single-threaded. The mutex is still useful because the type is exported within the package and future callers may fan out decisions.

## Time

Production code uses `time.Now`. Tests replace the `now` field with a deterministic function. The bucket does not attempt to compensate for backward clock jumps; callers that need strict monotonic behaviour should supply a monotonic source.

## Output and limits

`Snapshot` walks the map under the same mutex. Counters are copied into a plain struct so JSON encoding happens outside the critical section. Distinct keys are never evicted, which is acceptable for a command that exits after one stream.
