# ADR-021: a dangling `else` binds to the nearest `if`

Date: 2026-11-26

## Context

`if (a) if (b) x(); else y();` has two `if`s and one `else`. The grammar
`ifStmt → "if" "(" expression ")" statement ( "else" statement )?` is
ambiguous: the `else` could belong to either. The two readings run `y()` in
different cases.

## Decision

- `ifStatement` looks for `else` right after its own then-branch and before it
  returns, so the innermost call takes the `else` first. The `else` belongs to
  the nearest `if`.
- Braces change the reading: `if (a) { if (b) x(); } else y();` gives the
  `else` to the outer `if`.
- The behaviour is pinned twice: `TestParseDanglingElse` shows the tree and
  `TestInterpretDanglingElse` shows what runs.
- Branches are parsed with `statement()`, not `declaration()`, so
  `if (a) var b = 1;` is a syntax error.

## Alternatives considered

- **Rewrite the grammar** into matched and unmatched statements: unambiguous,
  but every statement rule is split in two.
- **Require braces** (Go, Swift): removes the problem and changes the language's
  syntax for a case the other choice handles for free.

## Consequences

- No extra parser code; the behaviour is a property of the call order, so it
  must be tested or a refactor could change it silently.
- The grammar comment still has the ambiguity; the rule is documented here.

## Concept

SE_03 — an ambiguous context-free grammar resolved by an implementation rule,
the same default most languages and parser generators choose. SE_10 — a
behaviour that is only implicit in the code needs a test of its own.
