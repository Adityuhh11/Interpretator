# ADR-038: superclass errors are static for what the source shows and run time for what a value is

Date: 2026-11-29

## Context

Inheritance adds mistakes of two kinds. Some can be seen in the source: a class that
names itself, `super` outside a subclass, a bare `super`. Others depend on a value:
the name after `<` can hold a string. Each should be reported as early as it can be
known, and none may crash the interpreter (ADR-030: an unchecked depth is only
safe because the resolver has rejected what could break it).

## Decision

- Parser: "Expect superclass name.", "Expect '.' after 'super'." and "Expect
  superclass method name.". `super` is legal only as `super.name`, so a bare
  `super` and an assignment to it are syntax errors. The superclass is one
  identifier and not an expression, so `class A < B.C {}` is "Expect '{' before class
  body." at the dot.
- Resolver, collected and reported before the program runs (ADR-031): "A class can't
  inherit from itself." at the superclass token, "Can't use 'super' outside of a
  class." and "Can't use 'super' in a class with no superclass." (D72).
- Interpreter: "Superclass must be a class." at the superclass name, for any value
  that is not a class. A name that does not exist is the ordinary undefined
  variable error.
- The self-inheritance check is not only style. In `{ class A < A {} }` the resolver
  has already declared `A` in the block, so it records depth 0 for the superclass,
  but at run time `A` does not exist yet while its superclass is evaluated, and
  `GetAt` would panic. The check turns that crash into a user error.
- Not checked, on purpose: an override that changes the arity (`area(scale)` becomes
  `area()`), and two classes that name each other. The first fails at the call site
  at run time; the second fails when the first class is declared, as an undefined
  variable.

## Alternatives considered

- **Resolve the superclass before declaring the class name:** then `class A < A` in a
  block would read an outer `A` if there is one, as in Python or JavaScript, and
  with none it is an undefined variable. No self-inheritance check and no special
  message would be needed. Not chosen: the book's rule is one message, and it
  matches how `var a = a;` is rejected (chapter 11). The cost is real: the program
  `class A {} { class A < A {} }` is rejected by name although it could be read.
- **Check at run time only:** the local case would reach `GetAt` and panic.
- **Check that an override is compatible:** needs the types of the parameters and
  results, which a dynamically typed language does not have. This is the Liskov
  substitution principle left to the programmer and the tests.
- **A superclass that is any expression (`class A < f()`):** more power; the book
  keeps a name, and the parser, resolver and interpreter all stay simpler.

## Consequences

- Every message has a test with its exact text and position, in the parser,
  resolver and interpreter tests, and three end-to-end programs check the
  resolution and run-time messages through the binary (exit 65 for syntax and
  resolution errors, 70 for run time).
- `class Oops < Oops {}` and `{ class Local < Local {} }` are exit 65; a string as
  superclass is exit 70.
- Mutation checks: flipping the name comparison failed 10 subtests; leaving the
  superclass unresolved failed 3.

## Concept

SE_03 — errors as language design: what a static check can know (names, shape) and
what only a run can know (values); the Liskov substitution principle, and why a
dynamic language cannot enforce it.
SE_08 — one rule per message; a check that exists to protect an invariant of
another part (ADR-030).
SE_10 — error tests with exact positions; expected output written before the
binary ran.
