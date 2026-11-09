# ADR-004: The AST is an interface, pointer structs and type switches

Date: 2026-11-06

## Context

The parser produces a tree of expressions and the evaluator, and later the
resolver, consume it. The book uses an abstract class, one subclass per node and
the Visitor pattern, because Java has no pattern matching. Any design has to
answer the expression problem: is it easy to add a new node type, or a new
operation over all nodes?

## Decision

- `ast.Expr` is an interface with one unexported method, so only package `ast`
  can add node types.
- Nodes are structs used through pointers (`*ast.Binary`, `*ast.Grouping`,
  `*ast.Literal`, `*ast.Unary`) with exported fields. They are never changed
  after the parser builds them.
- Each operation (printing, evaluating, resolving) is a function with a type
  switch over the node types. No `Accept` methods and no Visitor interface.
- `Literal.Value` is `any` and holds a `float64`, `string`, `bool` or `nil`,
  like `Token.Literal`. To be revisited with the evaluator's value type in
  chapter 7.

## Alternatives considered

- **Visitor with `Accept`**: the compiler reports every visitor that misses a new
  node type. It costs an interface method per node, an `Accept` per node and a
  visitor type per operation, for four nodes.
- **Node structs as values**: simpler to write, but equal-looking nodes compare
  equal. The resolver in chapter 11 needs to tell two `a` expressions in
  different places apart, and a pointer gives each node an identity.
- **Methods on the nodes (`Eval()`, `String()`)**: puts every operation inside
  the tree package and couples the tree to all of its users.

## Consequences

- Adding an operation touches no existing code: write one function.
- Adding a node type means finding every type switch by hand. The compiler does
  not warn about a missing case, so each switch has a default branch that fails
  loudly (see ADR-005).
- Fewer elements than a Visitor (Beck's fourth rule).
- Immutability is by convention only. Go cannot make exported fields read-only.

## Concept

SE_03 — the expression problem: a type switch makes new operations cheap and
new types expensive, the opposite of OOP dispatch; identity vs equality of
values. SE_08 — YAGNI and fewest elements: no pattern where a language feature
does the job.
