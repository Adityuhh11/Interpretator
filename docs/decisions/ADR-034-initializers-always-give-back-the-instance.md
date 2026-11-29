# ADR-034: an initializer always gives back its instance

Date: 2026-11-29

## Context

There is no `new` keyword: calling a class makes the object. Setting up fields
needs somewhere to run, and the book uses an ordinary method called `init`. Two
questions follow: what does `init` return, and what does a class take as arguments.

## Decision

- `init` is an ordinary method, found by the name `ast.InitializerName` (D60). A
  class call allocates the instance first and then runs the initializer on it, so
  allocation and initialization are two steps.
- `Function` has a flag `isInitializer`, set in `executeClass` by the method's name
  and kept by `bind`. A plain `fun init() {}` is not an initializer.
- Whichever way the body ends (running off the end, a bare `return;`, or a direct
  call such as `p.init(1, 2)`), an initializer gives back the instance. It reads it
  as `this` from its closure, which `bind` made (ADR-033).
- `return value;` in an initializer is a resolution error, "Can't return a value
  from an initializer."; a bare `return;` is allowed. The resolver has a function
  kind `initializerFunction` for it (ADR-035).
- The arity of a class is the arity of its `init`, or 0 without one (D61), so
  `Bagel(1)` without an `init` fails with "Expected 0 arguments but got 1.".
- A class call that runs `init` calls `Function.Call` directly. `evaluateCall` has
  already counted the class call against the depth limit (ADR-025), so it is not
  counted twice. `init() { A(); }` ends in "Stack overflow." like any recursion.
- An error in `init` is the error of the class call. The result is the instance
  whatever `init` does, but only when it finished.

## Alternatives considered

- **`init` returns `nil` when called directly:** a smaller `Call`, but then `p.init()`
  and `Point()` would behave differently for no reason a user can see.
- **A check of the name at each call instead of a flag:** no field, but every
  method call pays for a string comparison and the rule is repeated where it is
  used.
- **A `new` keyword:** closer to Java, one more keyword and one more node; calling
  a class is enough.

## Consequences

- An initializer must only be run after `bind`, because it reads `this` from the
  closure. Nothing today can reach one unbound, but the rule is kept by a comment,
  not by the types (Temporal Coupling). Static methods, the chapter 12 stretch,
  would be the first way to break it. The fix then is to keep the instance on the
  `Function`.
- The comparison `== ast.InitializerName` is in `eval` and in the resolver. Two
  copies are tolerated; a third would justify one helper on the node.
- Mutation checks: `bind` dropping the flag failed 4 tests, treating every method as
  an initializer failed 6, and the wrong function kind in the resolver failed 9.

## Concept

SE_03 — constructors, allocation versus initialization, an invariant (the call
gives back the instance) kept by the language and not by the programmer.
SE_08 — Temporal Coupling named and left as a known risk; the rule of three for the
repeated name check.
SE_10 — behaviour that a test can only reach through the public API (`Point(1)`,
`p.init()`), pinned by mutation checks.

## Update 2026-11-29 (chapter 13)

An initializer is inherited like any method (ADR-036): a subclass without `init`
takes the arguments of its superclass's `init`, a subclass `init` replaces it, and
`super.init(x)` is an ordinary call that returns `this`. The two checks of the name
`init`, in `executeClass` and in the resolver, became one helper,
`FunctionStmt.HasInitializerName` (`7cc06b2`). It checks the name only, because a
plain `fun init` is not an initializer. An initializer is still only valid after
`bind`; every path that reaches one binds it (`Class.Call`, `Instance.get`,
`super`), so the comment is still the only guard.
