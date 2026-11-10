# ADR-006: The parser is recursive descent with one function per grammar rule

Date: 2026-11-10

## Context

Chapter 6 turns the scanner's tokens into an `ast.Expr`. The language needs
five precedence levels (equality, comparison, term, factor, unary) and every
binary operator groups from the left. A flat rule such as
`expression → expression operator expression` is ambiguous: `6 / 3 - 1` has two
trees with different results.

## Decision

- The grammar is split into one rule per precedence level, lowest first:
  `expression → equality → comparison → term → factor → unary → primary`.
  Each rule is one method on `Parser` and calls the rule one level up in
  precedence, so higher precedence ends up deeper in the tree.
- A binary level is a loop, not a recursive call. `leftAssociative` takes the
  operand rule and the operator token types, so `1 - 2 - 3` becomes
  `(1 - 2) - 3`. The rule is left-recursive in the grammar, which a recursive
  descent function cannot call directly (it would never stop).
- `unary` calls itself, which nests prefix operators to the right: `!!x` is
  `(! (! x))`.
- `Parse(tokens) (ast.Expr, error)` is the only public entry point. `Parser`
  keeps the cursor, is created per call, and there is no package-level state.

## Alternatives considered

- **Pratt parsing (precedence climbing with a table)**: fewer functions and a
  table of precedences, but the grammar is no longer visible in the code and it
  is harder to explain on paper. Not needed for five levels.
- **A parser generator (yacc, ANTLR)**: an external dependency and generated
  code that hides the mechanism this course is about. AGENTS.md says to ask
  before adding a dependency.
- **Keep the four binary loops written out**: every level is readable alone, but
  they were the same 12 lines four times. Kept that way for the first version
  so the duplication was visible, then refactored (journal 2026-11-10).

## Consequences

- Adding a precedence level is one new method and one line in the level above.
- Precedence and associativity are tested as a table of source → tree strings.
- Every `(` is a recursion level. Go grows the stack to 1 GB, so a pathological
  `((((…` uses memory before it fails. Accepted for now.
- `Parse` assumes the tokens end with EOF, which the scanner always adds. A
  caller that skips the scanner can make `peek` panic.

## Concept

SE_03 — grammars, ambiguity, precedence and associativity, how an interpreter
reads a program. SE_08 — Duplicate Code fixed with Parameterize Function.
