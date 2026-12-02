# ADR-039: differentiable scalar values live in their own package and eval wraps them

Date: 2026-12-01

Status: Accepted

## Context

We want Lox programs to compute derivatives: build a number out of other numbers and
ask how much it changes when an input changes. This is reverse-mode automatic
differentiation on scalars (the idea behind micrograd). Lox has numbers, strings,
booleans, nil, functions and instances, and no lists, so the scalar form is the
whole of what the language can express today.

Two questions are costly to reverse: where the algorithm lives, and how a program
sees it.

## Decision

**Where.** A new package `autograd`, standard library only. It imports nothing from
the interpreter, and only `eval` may import it (depguard, so it is checked in CI).
It is a leaf beside the pipeline, not a stage in it: it knows nothing of tokens,
syntax trees or `any`.

- `autograd.Value` holds a number (`data`), its derivative (`grad`), its parents and,
  for each parent, the local derivative worked out when the value was made.
- `New(x)` makes a leaf. `Add`, `Sub`, `Mul`, `Div`, `Tanh` and `ReLU` make a new
  value from one or two others.
- Mistakes are error values, never panics: `ErrDivisionByZero` and `ErrOverflow`.
  Every result, every local derivative and every final gradient must be finite,
  the same rule `eval` already applies to numbers ("Number overflow.").

**How Lox code creates one.** A native function `value(x)` takes a number and returns
a leaf. Any other argument is a runtime error at the closing parenthesis.

**How arithmetic works.** `evaluateBinary` already dispatches on the types of its
operands. When either operand of `+ - * /` is a `*autograd.Value`, it calls
`autograd`; a plain number on the other side is promoted to a constant leaf, so
`2 * x` and `x * 2` both work. Comparison operators are not defined on values and
give "Operands must be numbers."; `==` is identity, like for functions and
instances. A value never mixes with strings.

**What `backward()` does.** `y.backward()` finds every value `y` depends on with a
depth-first search (iterative, so a long chain cannot overflow the Go stack), orders
them so a value comes after the values it is made of (topological sort), sets
`y.grad` to 1 and walks the order backwards. Each value hands its parents
`local derivative × its own grad` (the chain rule), and a parent used twice, as in
`x * x`, receives both shares: gradients accumulate with `+=`.

- Before the walk, every gradient in `y`'s graph is reset to 0, so calling
  `backward()` twice gives the same answer instead of doubling it. This differs from
  PyTorch, where gradients accumulate across calls; for scalars the safer default wins.
- `y.data` and `y.grad` are read-only properties. `y.backward`, `y.data` and `y.grad`
  are the only properties a value has; `y.data = 1` is the existing "Only instances
  have fields." error. Another name is "Undefined property 'name'.".
- `tanh(v)` and `relu(v)` are natives taking a value. Given a plain number they are
  a runtime error: they exist to be differentiated.
- `backward` on a plain number is the existing "Only instances have properties.":
  numbers are not differentiable, and no new error is needed to say so.

## Alternatives considered

- **Tensors now:** the real use of autodiff is vectors and matrices. Rejected: Lox
  has no lists, so a tensor could not be built, indexed or printed. Scalars are
  complete today; a tensor type would be a second ADR once lists exist, and it would
  reuse this graph. (Update: lists exist since ADR-042, and ADR-043 adds tensors. They
  do not reuse this graph: a matrix product's local derivative is too large to store as
  numbers, so a tensor stores a backward closure. This ADR is not replaced; scalar
  values stay as decided here.)
- **Operator methods defined in Lox itself** (`class Value { add(other) { ... } }`,
  written as `a.add(b)`): needs no change to `evaluateBinary` and no Go code beyond
  one native. Rejected: the notation `a * b + c` is the point, a Lox program doing
  the graph walk is slow and cannot be tested at the 100 % level the Go package is,
  and the Lox version would need lists for the topological order anyway.
- **Put it inside `eval`:** one package fewer, but the algorithm would be tangled
  with `any`, tokens and `RuntimeError`, and could not be fuzzed or checked against
  finite differences without running an interpreter.
- **Closures instead of stored local derivatives** (`backward func()` on each node,
  as in micrograd): the same result with a smaller type. Rejected: stored numbers
  can be inspected in a test and need no captured state.
- **Let overflow produce `Inf`:** simpler, but a gradient of `Inf` or `NaN` is a
  silent wrong answer. Rejected for the rule `eval` already follows.
- **Unary minus, `tanh` and `relu` on plain numbers, comparisons:** not needed for
  a neuron; each can be added later without changing this design.

## Consequences

- `eval` gains one import and a small amount of dispatch: one guard in
  `evaluateBinary`, one branch in `evaluateGet`, one branch in `evaluateCall` that
  turns an error from a native into a `RuntimeError` at the call's `)` (natives have
  no token of their own).
- `autograd` is tested alone with table-driven "given … then …" tests, with every
  analytic gradient also checked against central finite differences, and with a fuzz
  target: for any expression graph, `Backward` never panics, and either returns
  `ErrOverflow` or leaves every gradient finite.
- Values allocate a node per operation and keep the whole graph alive while a
  reference to the result exists. Fine for programs of this size.
- The package is the first thing in the repository outside the pipeline. The README
  and the depguard rules say so.

## Concept

SE_03 — operator overloading by dispatch on the type of the operands; encapsulation
(read-only `data` and `grad`); FP: a function and its derivative; why a dynamic
language can promote `2` to a value at run time and a static one would need a rule.
SE_08 — one package, one job; a dependency that points one way; a boundary enforced
by a tool, not by habit.
SE_10 — an oracle for a numeric algorithm (finite differences) instead of
hand-computed numbers; a fuzz property ("never panics, always finite").
