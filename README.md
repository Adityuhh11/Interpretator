# Interpretator

A tree-walking interpreter for a toy language, written in Go, with a differentiable
`Tensor` value type (`.backward()`) so the language can express and train a tiny
model end-to-end.

## Status

Scaffolding only — no lexer/parser/eval yet.

## Layout

- `token/` — token types
- `scanner/` — source → tokens
- `ast/` — AST node definitions
- `parser/` — tokens → AST
- `eval/` — AST → evaluation (interpreter)
- `cmd/interpretator/` — entrypoint / REPL
- `docs/decisions/` — architecture decision records (ADRs)

## Build & test

```
make build
make test
make lint
make fmt
```

## Running

Not yet runnable.
