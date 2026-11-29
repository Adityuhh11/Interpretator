# ADR-033: `this` is a scope that `bind` and the resolver both build

Date: 2026-11-29

## Context

A method must find the instance it was called on. A method can be stored in a
variable or copied to another object and called later, and it must still use the
instance it was read from. The resolver already counts scopes (ADR-029) and the
interpreter trusts those counts (ADR-030), so wherever `this` lives it has to be
the same place in both.

## Decision

- The resolver opens one extra scope around all the methods of a class and
  declares `this` in it (D58). `Function.bind(instance)` makes the matching
  environment at run time: a new environment holding `this`, inside the method's
  closure. The name is the constant `ast.ThisName`, used by both sides.
- Reading a method from an instance binds it, each time. A bound method is a new
  `*Function` whose closure is that environment. The instance is fixed when the
  method is read, not when it is called, so `var m = a.inc; m()` still changes `a`
  and `bill.sayName = jane.sayName` prints Jane.
- `this` is resolved like a local variable. `lookUpVariable` takes the name and the
  expression separately, because the resolver's table is keyed by the expression
  node and more than one kind of node is looked up by a name.
- `this` outside a class is a resolution error, "Can't use 'this' outside of a
  class.", reported before the program runs (ADR-031). `currentClass` is saved and
  restored, not set to `notInClass`, so a class declared inside a method leaves the
  outer method still inside a class.
- The resolver change and `bind` landed in one commit (`342904f`). Either alone
  made any method that reads an outer local panic in `GetAt`, because every depth
  was off by one.

## Alternatives considered

- **`this` as a hidden parameter of the call scope:** one environment fewer per
  call, but the resolver and `Function.Call` both change again in chapter 13, where
  `super` needs a scope just outside the one for `this`. The book's layout keeps
  working.
- **The instance as a field of `Function`, read directly:** explicit, with no
  second scope to keep in step. It would not be a closure any more, and `this`
  would not be a variable the resolver can count. Not chosen now; it comes up again
  in ADR-034.

## Consequences

- Every method read allocates a function and an environment, and `a.f == a.f` is
  false (pinned by a test).
- Two expected depths in `TestResolveClassDepth` changed on purpose, from 1 to 2: a
  method now has one more scope between it and the code around the class.
- The coupling between `resolveClass` and `Function.bind` is by convention. Each
  has a comment naming the other, and the shared constant removes the name as a
  way to drift apart; the number of scopes is still only kept by the comments.
- Mutation checks: `bind` defining `nil` instead of the instance failed 13 tests,
  and a different name for the scope in the resolver failed 5.

## Concept

SE_03 — closures, a bound method is a function plus the value of `this`; static
scoping applied to `this` (an unbound `this`, as in JavaScript, is looked up when
the call happens).
SE_08 — two places that must change together (Divergent Change), made explicit by
comments and one constant; Replace Magic Literal for `ThisName`.
SE_10 — the commit that had to change two stages at once, and the mutation checks
that showed both sides are tested.

## Update 2026-11-29 (chapter 13)

A subclass has a second scope outside the scope of `this`, holding `super`
(ADR-037). `this` is still the scope directly inside it, which `evaluateSuper`
relies on (`distance - 1`). A local around a subclass is now three scopes out of a
method instead of two; `this` is still one. `resolveClass` was split into
`resolveSuperclass` and `resolveMethods` (`228f8cf`), and `resolveMethods` is the
function that builds the scope of `this`.
