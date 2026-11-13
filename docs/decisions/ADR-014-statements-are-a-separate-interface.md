# ADR-014: Statements are their own interface, next to Expr

Date: 2026-11-13

## Context

Chapter 8 adds statements: `print`, expression statements, `var` and blocks. An
expression has a value; a statement is run for its effect and has none. The book
makes `Stmt` a second class hierarchy with its own visitor. ADR-004 already chose
an interface plus structs and a type switch instead of the visitor.

## Decision

- `ast.Stmt` is a second interface with an unexported `stmtNode()` method, like
  `Expr` with `exprNode()`. The nodes are `*ExpressionStmt`, `*PrintStmt`,
  `*VarStmt` and `*BlockStmt`. `Variable` and `Assign` are new `Expr` nodes.
- The statement nodes end in `Stmt`. Go has no overloading and a package has one
  namespace, so a type `ast.Print` cannot sit next to the function `ast.Print`.
  The book's names (`Stmt.Print`, `Stmt.Expression`) are nested classes in Java.
- `VarStmt.Initializer` is an `Expr` and is the nil interface when the source has
  no `= value`. The parser must never store a typed nil pointer there.
- A program is a plain `[]ast.Stmt`. `parser.Parse` returns it; there is no
  `Program` node.
- `ast.PrintStatement` is a pure function like `ast.Print` (ADR-005). It exists so
  parser tests can keep comparing trees as text, with the real scanner (ADR-009).
  An unknown or nil statement panics, as in `Print`.

## Alternatives considered

- **One interface for expressions and statements**: fewer types, but the
  compiler would accept `print` inside an operand and an expression where a
  statement belongs. The two sets are different things, so the types say so.
- **A `Program` node holding the slice**: no field or behaviour to put in it yet
  (YAGNI).
- **Tests unwrap an `ExpressionStmt` and keep using `ast.Print` only**: no new
  production code, but statement tests would then need hand-built trees or type
  assertions in the test body.

## Consequences

- Both type switches (`Evaluate` over `Expr`, `execute` over `Stmt`) stay
  exhaustive by convention only; a new node needs a new case in each printer and
  in the interpreter, and a missing case is a panic in tests, not a compile error.
- The `Stmt` suffix is a small naming inconsistency with `Expr` nodes.

## Concept

SE_03 — types as design: two kinds of syntax get two interfaces (the compiler
checks the grammar's categories); the expression problem again (ADR-004). SE_08 —
YAGNI for `Program`.
