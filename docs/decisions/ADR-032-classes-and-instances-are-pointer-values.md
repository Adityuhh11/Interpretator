# ADR-032: classes and instances are pointer values, with fields first and methods second

Date: 2026-11-29

## Context

Chapter 12 adds objects. A class is a value that can be called and printed. An
instance is a value that holds state and answers `a.b` and `a.b = c`. Values are
`any` with a type switch (ADR-010), equality is `==` on two `any` values, and
callable values are pointers for that reason (ADR-023).

## Decision

- `eval.Class{name, methods map[string]*Function}` and
  `eval.Instance{class *Class, fields map[string]any}` are used as pointers (D54).
  `==` on pointers is identity, so an instance equals only itself, every call of a
  class makes a new instance, and two declarations with one name make two classes.
- `*Class` is a `Callable`; `*Instance` is not, it is only a value.
- `Stringify` has `case fmt.Stringer` instead of `case Callable` (D55): a class
  prints its name, an instance prints `Name instance`. `Callable` still embeds
  `fmt.Stringer`, so the compiler still rejects a callable without `String`.
- Methods live on the class and fields on the instance, so a thousand instances
  share one method table. A field exists from the first time it is set; there is no
  field declaration. A field set to `nil` exists and reads as `nil` (D57).
- Lookup order is fields first, then methods, so a field shadows a method of the
  same name (D57).
- Property errors are runtime errors at the name token (D56): "Only instances have
  properties." for a get on a non-instance, "Only instances have fields." for a set
  on a non-instance, and "Undefined property 'x'." when a name is neither a field
  nor a method. A get on a class is an error too, until static methods exist.
- A set evaluates the object first, then checks it is an instance, then evaluates
  the value, so `1.a = f()` never calls `f`. A test with a side effect pins the
  order, and replacing it with value-first made that test fail.
- The class name is bound with one `Define` after the class is built (D62). The
  book defines it as `nil`, builds the class, then assigns. That is not needed
  here: a method body runs only when it is called, after the name exists, and the
  environment is held by reference. The cases "a method makes an instance of its
  own class", global and local, pass.
- The resolver walks the object of a get, and the value then the object of a set.
  The property name is never resolved, it is looked up on whatever value the object
  turns out to be.

## Alternatives considered

- **One `Object` type with a kind field:** one type to switch on, but a class
  would then carry fields that only an instance uses, and the compiler could not
  say which one has `Arity`.
- **An undefined property gives `nil`, like JavaScript:** shorter, but a misspelt
  property name would hide a bug.
- **Two-stage binding as in the book:** needed in Java where the class must exist
  before the methods can refer to it; not needed here, see above.
- **A second `Stringify` case for `*Instance`:** works, but two cases for one idea.

## Consequences

- Fields are open: any code that has an instance can read and write any field.
  There is no `private`. That is the choice the chapter 12 quiz asks about.
- Two methods with the same name in one class are not an error; the later one wins
  (pinned by a test).
- Reading a method is more than a map lookup, see ADR-033.

## Concept

SE_03 — objects, identity versus equality, encapsulation (open fields), failing on
an unknown name instead of returning a default.
SE_08 — one case for one idea (`fmt.Stringer`), the same reason as ADR-023.
SE_10 — an evaluation order that a program can observe is pinned by a test with a
side effect.
