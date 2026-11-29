# ADR-036: a subclass keeps a pointer to its superclass, and method lookup walks the chain

Date: 2026-11-29

## Context

A subclass gets the methods of its superclass and can replace them. Reading a
method from an instance must therefore try the class of the instance first and then
its superclass, and so on up. The superclass is written as a name after `<`, and
that name is read like a variable: it can be a local, so the resolver has to give
it a depth, and at run time it can hold any value.

## Decision

- `ast.ClassStmt` gets `Superclass *ast.Variable`, nil when the source has no `<`
  clause (D66). It is the concrete pointer type and not `ast.Expr`, so a missing
  superclass is a plain nil and cannot be a typed nil inside an interface, the trap
  that forced `functionDeclaration` to be a wrapper in chapter 12. It is a
  `Variable` and not a bare token because it is evaluated and resolved like one.
- `eval.Class` gets `superclass *Class`, nil for none. It is a pointer to the same
  kind of value as the class itself, so `==` on classes is still identity (D68).
- `findMethod` looks in the class's own methods first and then asks the superclass,
  recursively. Everything that looks a method up goes through it: reading a
  property from an instance, `Class.Arity`, `Class.Call` and `super`. Inheriting
  and overriding therefore needed no other code.
- `init` is inherited like any method. A subclass without its own `init` takes the
  arguments of its superclass's `init`; a subclass `init` replaces it and is still
  an initializer, because the flag is set per class from the method's name. A call
  `super.init(x)` is an ordinary call that returns `this` (D75).
- There is no root class (D76). A class without `<` has no superclass, so there are
  no default methods and `super` inside such a class is an error (ADR-038).
- A chain cannot loop: a class gets a superclass that already existed when it was
  declared, and the pointer never changes, so `findMethod` needs no guard.

## Alternatives considered

- **A loop instead of the recursion:** the same size and no stack use. The book
  recurses; a program that builds a chain of a million classes in a loop was run
  and finished in 1.2 seconds, and a chain deep enough to overflow the Go stack
  would need more memory than the machine has. Not worth a change.
- **Copy the superclass's methods into the subclass when it is declared:** lookup
  becomes one map read, but every class holds a copy of every inherited method, and
  `super` still needs the superclass itself. Not chosen.
- **A built-in root `Object`:** gives every class default methods. Nothing needs
  them, so it is not built (YAGNI).

## Consequences

- A method read costs one map read per class on the way up, and still allocates a
  bound function (ADR-033).
- A subclass instance prints its own class name, `B instance`, and compares equal
  only to itself.
- A field still shadows a method of the same name, also an inherited one.
- Mutation check: asking the superclass before the class itself failed exactly the
  four cases about overriding.

## Concept

SE_03 — inheritance, overriding, subtype polymorphism: a method of the superclass
that calls `this.g()` runs the override of the subclass (dynamic dispatch). Go has
no inheritance; the nearest tools are struct embedding (composition) and
interfaces, which is the contrast to know.
SE_08 — a missing value that stays a plain nil by choosing the concrete pointer
type; YAGNI for the root class.
SE_10 — a mutation check on the order of a lookup.
