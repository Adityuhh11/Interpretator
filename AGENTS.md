# AGENTS.md

Rules for coding agents working in this repository, and for human contributors too.
[`CONTRIBUTING.md`](CONTRIBUTING.md) covers the process around them.

Interpretator is a tree-walking interpreter for Lox, written in Go with the standard library only.

## Orient first

Before a non-trivial change, read the README's "How it is built" section and the ADRs in
[`docs/decisions/`](docs/decisions/) that touch the package you are changing.

## Checks

Run `make test` and `make lint` before you say a change is done. CI runs the same.

## Code rules

- **One package, one job.** Dependencies point backwards only along the pipeline:
  `token → scanner → ast → parser → resolver → eval → cmd`.
  Package boundaries are enforced by depguard in CI.
- **Errors:** a mistake in the user's program is an error value with line and column. A panic means a bug in the interpreter.
- **No package-level mutable state.** Input, output and the clock are injected.
- **Names over comments.** A comment says why, never what. Every package and every public entry point has a one-line doc comment stating its contract.

## Tests

- Table-driven, named "given … then …".
- Fix a bug test-first, with the failing test in its own commit.
- Every language feature gets an end-to-end `.src`/`.out` pair in `cmd/interpretator/testdata`.

## Refactoring

- One smell per commit. A refactoring commit never changes what a test asserts.
- Name the smell and the refactoring in the message, e.g. `♻️ refactor(scanner): Extract Function for duplicated newline bookkeeping`.
- Add a row to [`docs/refactoring-log.md`](docs/refactoring-log.md).

## Decisions

Write an ADR only for a decision that is costly to reverse: language semantics, a public API, a new dependency, a change to the pipeline.
Use the sections the existing ADRs use. Mark a replaced ADR "Superseded by ADR-NNN" instead of deleting it.

## Working rules

- Stay in the scope of the issue. No drive-by rewrites.
- No abstractions or configuration "for later".
- Standard library only, unless an ADR says otherwise.
- Update the docs that describe the code in the same commit.
- Commits are `<gitmoji> type(scope): summary`, one logical change each. Work reaches `main` only through a pull request.
