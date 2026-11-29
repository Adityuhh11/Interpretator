# ADR-037: `super` is bound once per class declaration, in a scope outside `this`

Date: 2026-11-29

## Context

`super.method` must start the lookup at the superclass of the class whose body
contains the word. It must not start at the superclass of the instance's class. The
book's example shows the difference: `B` has a method `test` that calls
`super.method()`, `C` is a subclass of `B` that adds nothing, and `C().test()` must
reach `A`'s `method`. If `super` meant "the superclass of the instance's class", the
call would find `B`'s own `method` and loop through `B` again.

## Decision

- `super` is a fact about the class declaration, so it is bound once, when the class
  is declared. `this` is a fact about the instance, so it is bound each time a
  method is read (ADR-033). Because of that, `super` gets its own scope, outside the
  scope of `this`.
- Resolver (D73, D67): `classKind` gets a third value, `subclass`. A subclass opens
  one scope holding `ast.SuperName` outside the scope of `this`. `super` is resolved
  like a variable, and `resolveClass` is split into `resolveSuperclass` and
  `resolveMethods` so that both scopes are opened and closed the same way.
- Interpreter (D69): `executeClass` makes one new environment inside the current
  one, defines `super` in it, and passes it as the closure of every method. It does
  not swap and restore `i.environment`, as the book does; the class name is defined
  in the current environment, where the class is written.
- `evaluateSuper` reads `super` at the recorded depth and `this` one scope nearer
  (D70), looks the method up on that superclass, binds it to the instance, and
  reports "Undefined property 'x'." at the method name if there is none.
- `super.name` looks at methods only, never at fields (D74).
- Layout, innermost first: the call scope, the scope of `this` (made by `bind`), the
  scope of `super` (made by `executeClass`), the scope where the class is written.
- The resolver change and the interpreter change landed in one commit (`d54029e`).
  Either alone made every depth wrong and `GetAt` panic.

## Alternatives considered

- **The superclass of the instance's class:** the naive reading. It fails the book's
  example; the end-to-end golden file prints `B method` instead of `A method` under
  this mutation.
- **The book's swap of `i.environment`:** works, but it is Mutable Data that has to
  be restored on every path. A local variable does the same with nothing to undo.
- **Store the declaring class on each `Function` and use `owner.superclass`:** no
  extra scope and no `distance - 1`. A function is created before its class exists,
  so the field would be filled in a second step, and `this` and `super` would no
  longer work the same way. It would remove the coupling below; it is the first
  thing to try if that coupling ever hurts.
- **Resolve a second, synthetic `this` for every `super`:** more resolver code for
  the same result.

## Consequences

- Three places must agree on the layout: `resolveClass`, `executeClass` and
  `Function.bind`. Comments name each other and `ast.SuperName` is shared; the
  count of scopes is only kept by those comments and by the tests.
- A local around a subclass is three scopes out of a method, where around a plain
  class it is two. `TestResolveSuperDepth` pins both.
- The two type assertions in `evaluateSuper` cannot fail: only `executeClass` defines
  `super`, always with a class; only `bind` defines `this`, always with an instance;
  both are keywords. A wrong depth is caught by `GetAt`, which names the variable.
- `super` keeps the class it had at declaration: declaring the superclass name again
  later changes nothing (a test pins it).
- Mutation checks: `this` at `distance` instead of `distance - 1` panicked at once;
  the superclass of the instance's class failed the book's example, the three-level
  chain and the skipped override; a missing `endScope` for the scope of `super`
  panicked for a local subclass.

## Concept

SE_03 — static (lexical) versus dynamic scope: `super` is lexical, `this` is dynamic;
a closure that captures an environment; dynamic dispatch with a fixed starting
point.
SE_08 — Mutable Data avoided by a local value; three places that change together
(Divergent Change), kept in step by comments and a constant.
SE_10 — tests written first and seen red on both sides; an end-to-end golden file
that catches the wrong semantics; mutation checks.
