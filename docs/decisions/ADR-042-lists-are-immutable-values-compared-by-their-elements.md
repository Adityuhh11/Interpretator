# ADR-042: lists are immutable values, compared by their elements

Date: 2026-12-02

Status: Accepted

## Context

Lox has numbers, strings, booleans, nil, functions, classes and instances, and no
collection. Programs that work on several numbers at once (a neuron's weights, the
points of a curve) have nothing to put them in. Lists are also what gives the
anonymous functions of ADR-041 something to do: `map`, `filter` and `reduce` take a
function and a list. ADR-039 said tensors wait for lists; they can now be built on top
of this one.

Three questions are costly to reverse: whether a list can change, what `==` means for
one, and what the surface syntax is.

## Decision

**Immutable.** A list never changes after it is made. There is no index assignment and
no method that changes a list in place; every operation that would "change" a list
returns a new one. `xs[0] = 1` is a parse error "Lists are immutable." at the `=`, not a
run-time error, because the program can never be right.

**Syntax.**

- A literal is `[a, b, c]`: elements are any expressions, of any types (`[1, "a", nil,
  [2, 3]]`), and `[]` is the empty list. A trailing comma is not allowed: `[1,]` is
  "Expect expression." at the `]`, the same error a call gets from `f(1,)`.
- `xs[i]` reads an element. The subscript is a postfix at the same level as a call and
  a property, so `xs[0][1]`, `f()[0]` and `xs[0](1)` chain left to right. The syntax tree
  keeps the `[` token for error positions.
- A literal missing its end is "Expect ']' after list elements."; a subscript missing
  its end is "Expect ']' after index.".

**Equality is structural.** Two lists are `==` when they have the same length and their
elements are `==` one by one, using the same rule recursively (numbers, strings,
booleans and nil by value; functions, instances and differentiable values by
identity). The language is dynamically typed, so `[1] == [1]` needs no type check, and
`[1] == 1` is `false`, as for any two values of different types. This is safe to define
recursively because a list can only hold values that already exist: with no mutation,
a list can never contain itself, so the comparison always ends.

**Truthiness.** Every list is truthy, including `[]`, as every value except `false` and
`nil` already is. A program tests emptiness with `len(xs) == 0`.

**Printing.** `print [1, "a", nil, [2, 3]];` prints `[1, a, nil, [2, 3]]`: elements are
printed as `print` prints them (a string without quotes), separated by `, `.

**Natives and methods.** All results are new lists or plain values.

| Call | Result | Error |
|---|---|---|
| `len(xs)` | number of elements | "Argument to len() must be a list." |
| `range(n)` | `[0, 1, ..., n-1]` | "Argument to range() must be a non-negative integer." or "Argument to range() must be at most 1000000." |
| `xs.append(v)` | `xs` with `v` at the end | |
| `xs.concat(ys)` | the elements of `xs` then of `ys` | "Argument to concat() must be a list." |
| `xs.map(fn)` | `[fn(x0), fn(x1), ...]` | |
| `xs.filter(fn)` | the elements for which `fn(x)` is truthy, in order | |
| `xs.reduce(fn, start)` | `fn(...fn(fn(start, x0), x1)..., xn)`; `start` for `[]` | |

`fn` is any callable (a lambda, a named function, a native, a bound method, a class). If
it is not callable the error is "Can only call functions and classes."; if its arity is
wrong the error is the existing "Expected N arguments but got M." (M is 1 for `map` and
`filter`, 2 for `reduce`). These are reported at the `)` of the method call, like every
error from a native. An error raised inside `fn` is reported where it happens and ends
the program. `len` takes lists only; `len("abc")` is the same error as `len(1)`.
Any other name after the dot is "Undefined property 'name'."; `xs.n = 1` is the
existing "Only instances have fields.".

**Index errors** are run-time errors at the `[`:

- the subscript is not a number, or not a whole number: "Index must be an integer."
- the subscript is a whole number outside `0 <= i < len`: "Index 3 is out of range for a
  list of length 3." There are no negative indices: `xs[-1]` is "Index -1 is out of range
  for a list of length 3.".
- the object is not a list (a string, a number, an instance): "Only lists can be
  indexed." The object and then the subscript are evaluated first, left to right, like a
  call evaluates its callee and then its arguments; only then is the object checked.

**Go representation.** `*eval.List` holds a `[]any` that is never written after
construction; `append` and `concat` copy. A list is a pointer so that passing one
around copies a word, and `==` is a function (`valuesEqual`) instead of Go's `==`.

**A ceiling.** `range(n)` allocates `n` elements before the program can react, so it
refuses `n` above 1,000,000. Every other list is built from elements the program
already holds, one step at a time.

## Alternatives considered

- **Mutable lists (`xs[i] = v`, `xs.push(v)`):** the book's later chapters and most
  languages. Rejected: the point of this work is functional style (map, filter, reduce
  and the training loop of ADR-043 build new values instead of changing old ones),
  aliasing bugs disappear (two names for one list cannot disagree), structural equality
  becomes safe, and the evaluator has no cycle to worry about in `==` or in printing.
  The price is copying on `append`, O(n) per call, so a loop that appends n times is
  O(n²). Programs here have lists of at most a few hundred elements; a persistent
  structure (a tree with shared parts) would be added only if a measurement asks for it.
- **Identity equality for lists (`==` true only for the same list):** what functions and
  instances do, and cheaper. Rejected: with no mutation there is no identity worth
  asking about, and `[1, 2] == [1, 2]` being `false` would surprise. Tensors keep
  identity (ADR-043) because they, unlike lists, are mutated through their gradient.
- **An empty list is falsy:** Python and JavaScript differ among themselves; the rule of
  Lox is "only `false` and `nil` are falsy", and one exception for lists would be the
  first.
- **A generic `List[T]` in Go, or typed lists in Lox:** Lox is dynamically typed, so a
  list holds `any`. A statically typed language would write `List<Number>` and check at
  compile time that `map` returns the right type; here a wrong element type is found
  only when an operation meets it.
- **Negative indices counting from the end:** convenient, but a second rule to explain
  and an easy way to hide an off-by-one. One rule, an error, is easier to defend.
- **`+` for concatenation (`xs + ys`):** `+` already means "two numbers or two strings";
  a third meaning would change a message that tests pin. A method is explicit.
- **Index assignment as a run-time error:** possible, but the program is wrong by
  construction, so the parser says so with a position, and the evaluator never sees it.

## Consequences

- New tokens `[` and `]`; one new line each in the scanner's table. Two new tree nodes
  (`ast.ListLiteral`, `ast.Index`), one new case in the parser's `primary`, one in `call`
  and one in `assignment`; one case each in the resolver and the evaluator.
- `evaluateGet` gains a branch for lists, as it has one for differentiable values
  (ADR-039). `==` and `!=` call `valuesEqual`; the one place that compared with Go's
  `==` now compares recursively, so the day another uncomparable Go type enters the
  language, it is the one place to extend.
- Methods that take a callback call it through `Callable.Call` and do their own arity
  check, so they do not count towards the call-depth limit of ADR-025 on their own; the
  call of the method itself does.
- `Stringify` handles a list through `fmt.Stringer`, so a list of lists prints
  recursively.

## Concept

SE_03 — immutability and value semantics against reference semantics and aliasing: a
list behaves like a number, a tensor or an instance behaves like an object; structural
against identity equality; heterogeneous lists in a dynamic language against generics
in Go or a statically typed language; higher-order functions (map, filter, reduce) and
the fold as the general one; truthiness as a language rule.
SE_08 — a precondition checked where it can be checked (the parser rejects
`xs[0] = 1`), a small public surface (six operations), YAGNI (no negative indices, no
slices, no sort).
SE_10 — error messages with positions are part of the contract and pinned by tests.
