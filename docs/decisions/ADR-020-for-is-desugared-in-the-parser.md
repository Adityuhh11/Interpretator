# ADR-020: `for` is desugared in the parser into blocks and a `while`

Date: 2026-11-26

## Context

`for (init; condition; increment) body` does nothing the language cannot
already do with a block and a `while`. The question is where that equivalence
lives: as its own tree node that the interpreter runs, or as a rewrite in the
front end.

## Decision

- There is no `ForStmt`. `parser.forStatement` reads the three clauses and the
  body, then `desugarFor` builds
  `{ init; while (condition) { body; increment; } }` from `BlockStmt`,
  `WhileStmt` and `ExpressionStmt`.
- Every clause is optional. A missing condition becomes the literal `true`; a
  missing initializer or increment leaves out that part of the rewrite.
- The initializer is parsed with the statement rules (`varDecl`, expression
  statement, or `;`), so it always is a `Stmt`. The outer block is what scopes a
  `var` initializer to the loop.
- The interpreter is unchanged. `desugarFor` is a pure function, kept apart from
  the parsing so the shape of the rewrite is in one place.

## Alternatives considered

- **A `ForStmt` node with its own `executeFor`**: the tree matches the source
  and the printer shows a `for`, but the interpreter gets a third loop
  implementation and a second place for scope rules.
- **Desugar later, in a separate pass**: cleaner pipeline stage, but a pass for
  one rewrite is more elements than the parser change (Beck's fourth rule).

## Consequences

- The printer, the parser tests and runtime error positions all see the `while`
  form. Tests for `for` compare against the desugared text and add behaviour
  tests through the interpreter (clause order, scope, omitted clauses).
- Adding `continue` later will not fit this rewrite: the increment is the last
  statement of the body, so a `continue` would skip it. It would need a
  `ForStmt` or a special rule.
- The loop variable lives in the outer block, so there is one variable for the
  whole loop, not one per iteration. This matters once closures can capture it
  (chapter 10).

## Concept

SE_03 — syntactic sugar and desugaring (Landin); Go sits at the end of the
spectrum with the least sugar. SE_08 — fewest elements: no new node, no new
interpreter code. SE_10 — a rewrite is tested by what it does, and by breaking it
on purpose: swapping the increment, the default condition or the initializer
order each made tests fail.
