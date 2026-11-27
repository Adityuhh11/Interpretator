# ADR-026: `clock()` reads an injected time source

Date: 2026-11-27

## Context

`clock()` is the one native function: the time in seconds, so a program can
measure how long something took. The book calls `System.currentTimeMillis`
inside it. AGENTS.md says logic never calls `time.Now` itself.

## Decision

- `NewInterpreter(stdout io.Writer, now func() time.Time)`. `main` passes
  `time.Now`.
- `clock` is built from `now` in `newClock`:
  `float64(now().UnixNano()) / float64(time.Second)`. Dividing by `time.Second`
  avoids a magic `1e9`.
- Tests use `stubClock`, a stub that always answers the same time, for exact
  values. One test uses a clock that advances (a fake, since it has behaviour) to
  show that every call asks again.

## Alternatives considered

- **Functional options** (`WithClock`): one option does not justify the machinery.
- **`time.Now` inside the native**: the exact value cannot be tested, and it
  breaks the project rule.
- **A `Clock` interface**: one method, so a func type does the same job and is
  defined at the consumer.

## Consequences

- Every `NewInterpreter` call changed; the eval tests go through a helper,
  `newInterpreter(stdout)`, with the clock stopped at the epoch.
- `UnixNano` is wall-clock time, not monotonic. If the system clock is stepped
  back, two readings can differ by a negative amount. The first end-to-end
  program asserted `clock() - start >= 0` and could fail for that reason; the
  line was removed (`9f22828`). The unit tests check subtraction with the stub.
- Converting nanoseconds since the epoch to `float64` keeps about 256 ns of
  resolution at today's date, enough for what a script can measure.

## Concept

SE_10 — dependency injection for time, stub versus fake, a test that is flaky
because of the wall clock. SE_08 — no magic number.
