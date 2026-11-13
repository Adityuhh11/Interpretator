# ADR-018: `print` writes to an injected io.Writer; a failed write is an error

Date: 2026-11-13

## Context

The book's `print` calls `System.out.println`. The project rule is to inject
writers and never call `os.Stdout` deep inside logic. Chapter 7's `run` printed the value itself, so
logic did not need a writer. With the `print` statement the interpreter must
produce output while it runs, and a test must be able to read it.

## Decision

- `eval.NewInterpreter(stdout io.Writer)` stores the writer. Only `print` writes,
  with `fmt.Fprintln`; main passes the real stdout.
- Tests pass a `bytes.Buffer` (a fake that records), `io.Discard` where output is
  irrelevant (a dummy), and a `failingWriter` (a stub that always returns an
  error).
- `fmt.Fprintln` can fail, so the error is returned as
  `fmt.Errorf("write output: %w", err)`. It is not a `*RuntimeError`: it is an
  environment failure, not the user's mistake, and `errors.Is` still reaches the
  cause.
- `run` exits 70 for any error from `Interpret`; it does not tell a runtime error
  from a write failure.
- A runtime error stops the program at that statement. Output printed before it
  stays; nothing after it runs.

## Alternatives considered

- **Ignore the `Fprintln` error**: shorter, but `errcheck` flags it and a closed
  pipe would pass silently.
- **A separate exit code 74 (I/O error) chosen with `errors.As`**: more precise;
  YAGNI for now.
- **Collect output in the interpreter and let `run` print it**: easier to test,
  but output would be lost on a runtime error and nothing would stream.

## Consequences

- Every run of `Interpret` in tests names its output sink.
- Exit code 70 now covers two causes. A user who pipes into a closed reader sees
  "write output: ..." on stderr and exit 70.

## Concept

SE_10 — dependency injection for testability; fake, dummy and stub told apart.
SE_08 — no hidden global I/O in the logic. SE_03 — side effects belong to
statements, not expressions.
