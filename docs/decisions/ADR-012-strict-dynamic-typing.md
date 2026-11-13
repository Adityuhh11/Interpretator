# ADR-012: Strict dynamic typing: Ruby truthiness, no coercion, numbers-only ordering

Date: 2026-11-12

## Context

Lox is dynamically typed, so type errors can only be found when the operator
runs. The book's design note presents static and dynamic typing as a continuum,
and its challenges 1 and 2 ask whether ordering should work on strings and
whether `+` should convert a number to a string.

## Decision

- Truthiness follows Ruby: only `nil` and `false` are falsey. `0` and `""` are
  truthy, so `!0` is `false`.
- `+` takes two numbers or two strings. Anything else is a runtime error with
  the message "Operands must be two numbers or two strings."
- `-`, `*`, `/`, `>`, `>=`, `<` and `<=` need two numbers ("Operands must be
  numbers."). Unary `-` needs a number ("Operand must be a number."). `!`
  accepts any value.
- Strings are not ordered: `"a" < "b"` is a runtime error.
- `==` and `!=` never fail. Values of different types are never equal, and
  `nil == nil` is true. They are implemented as `left == right` on two `any`
  values, because Go compares the dynamic types first and then the values,
  which is exactly this rule. There is no `isEqual` helper (the book needs one
  to avoid a null-pointer error; Go has no such risk here).
- Nothing is converted implicitly anywhere.

## Alternatives considered

- **JavaScript or Python truthiness (`0` and `""` falsey)**: shorter
  conditions, but a list of special cases to remember.
- **Booleans only in conditions**: the safest, because `if (0)` is an error, but
  stricter than the book and it makes `!` and the logical operators in chapter 9
  harder to explain.
- **`+` converts the other operand when one is a string (challenge 2)**:
  convenient, but `"a" + 1` hides a bug, and the rules grow with every type.
- **Ordering strings byte by byte (challenge 1)**: cheap in Go, since `<` works
  on strings, but byte order is not alphabetical order for non-ASCII text
  (ADR-003). Kept as a stretch goal.

## Consequences

- A type mistake is reported at the operator with its line and column, but only
  when that line runs.
- To allow `"a" < "b"` or a coercing `+` later, add a case in `compare` or `add`
  and write the failing test first.
- If a chapter 10 value could be uncomparable, `==` would panic. Function and
  instance values must be pointers (ADR-010).

## Concept

SE_03 — strong versus weak typing and static versus dynamic checking; "no
coercion" is the strong end of the continuum.
