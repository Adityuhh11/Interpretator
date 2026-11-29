# ADR-035: the parser and the resolver know the kind of function

Date: 2026-11-29

## Context

A method is a function without the `fun` keyword, written inside a class. The
parser's function rule had no `kind` argument and the resolver tracked "inside a
function" as a bool. Both decisions said that chapter 12 would force a change
(D44, D49, ADR-031). Methods need their own error messages, and `return` and `this`
need to know what they are inside.

## Decision

- The parser's `function(kind)` takes "function" or "method" and uses it only in
  the error messages: "Expect method name.", "Expect '(' after method name.",
  "Expect '{' before method body." (D63). Functions parse as before.
  `functionDeclaration` stays as a thin wrapper that returns a plain `ast.Stmt`,
  because a nil `*ast.FunctionStmt` stored in an `ast.Stmt` is not equal to nil.
- A class body is a loop of methods up to `}`. The loop also stops at the end of
  the tokens, so a missing `}` gives "Expect '}' after class body." and not
  "Expect method name." at the end.
- The resolver's `insideFunction` bool becomes `functionKind` (`notInFunction`,
  `plainFunction`, `methodFunction`, `initializerFunction`) and a second type
  `classKind` (`notInClass`, `inClass`) (D59). Both are unexported `int` types
  with `iota`, and both are saved and restored with `defer`, so a nested function
  or class leaves the outer one as it was.
- Each of the two changes was its own commit before any new behaviour: `5b55e28`
  for the parser and `0d41e90` for the resolver, with no test changed.

## Alternatives considered

- **A second near-copy of the function rule for methods:** quick, and six lines
  would be repeated.
- **More bools:** `insideMethod`, `insideInitializer`, `insideClass`. Combinations
  that cannot happen would still be representable.
- **A `string` type like `token.Type` (D4):** printable, but nothing prints a
  function kind, so `int` is the usual Go choice.

## Consequences

- Chapter 13 adds a third `classKind` for a class with a superclass.
- A statement in a class body gives the known panic-mode follow-up error, a stray
  `}`; it is pinned by its own test, as the same case in a block is.
- Parser and resolver errors are still two types with the same shape.

## Concept

SE_08 — Primitive Obsession (a bool standing for a kind), replaced by a named type;
Parameterize Function; a change prepared by a refactor commit and kept apart from
the behaviour change.
SE_03 — a closed set of cases as an enumerated type; errors worded for what the
user was writing.
SE_10 — a refactor protected by the existing tests, unchanged.

## Update 2026-11-29 (chapter 13)

The third `classKind` arrived as planned: `notInClass`, `inClass` (a class without a
superclass) and `subclass`. The resolver chooses the message for `super` by it
(ADR-038), and `currentClass` is saved and restored around every class, so a plain
class declared inside a subclass method has no superclass of its own.
