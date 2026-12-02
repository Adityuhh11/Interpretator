# ADR-043: tensors are two-dimensional, differentiable, and carry their own backward closures

Date: 2026-12-02

Status: Accepted

## Context

ADR-039 gave Lox differentiable scalars and said that tensors, the real use of
automatic differentiation, would be a second decision "once lists exist, reusing this
graph". Lists exist now (ADR-042), and so do anonymous functions (ADR-041), so a Lox
program can build a model out of classes, fold over a list of layers and describe a
loss as a function. What is missing is the numeric type that makes this fast enough
to train: a network with 16 hidden units on 64 samples has a few thousand
multiply-adds per layer, and with scalars every one of them would be a Lox-level
operation allocating a graph node.

Two parts of ADR-039 do not carry over. A scalar operation has a local derivative
that is one or two numbers, so ADR-039 stores them. A matrix product `C = A @ B`
has a local derivative with one entry for every pair of an element of `C` and an
element of `A` or `B`: for 64 x 16 times 16 x 16 that is 1,024 * (1,024 + 256), about 1.3
million numbers, per operation, before any gradient is computed. And ADR-039's `tanh`, `relu`
and arithmetic are defined on scalar values only. This ADR decides what replaces them.
It does not change ADR-039: scalar values stay as they are.

## Decision

**Where.** `autograd.Tensor`, in the existing `autograd` package, which stays a leaf
(it imports nothing from the interpreter; only `eval` imports it; depguard checks both)
and standard library only. `eval` gains the Lox surface below, in the same pattern as
ADR-039: dispatch on the type of the operands in `evaluateBinary`, `evaluateGet` and
`evaluateCall`.

**Shape.** Two dimensions only. A tensor has `rows` and `cols`, both at least 1, and
holds `rows * cols` numbers in one row-major `[]float64`, plus a `grad` slice of the same
length. An `n x 1` tensor is a column; a `1 x 1` tensor is a scalar. A tensor may hold at
most 1,000,000 numbers (the ceiling `range` has, for the same reason: a program must not
be able to allocate more than the interpreter can survive). Anything that would make a
larger one, including the result of `@`, is `ErrTooLarge`.

**Making one in Lox.** All are natives; every violation is a runtime error at the `)`.

| Call | Result | Errors |
|---|---|---|
| `tensor(rows)` | tensor from a list of rows, each a list of numbers: `tensor([[1, 2], [3, 4]])` | "Argument to tensor() must be a list of lists of numbers."; "Rows of a tensor must all have the same length."; "A tensor needs at least one row and one column." |
| `column(xs)` | `n x 1` tensor from a list of numbers | "Argument to column() must be a list of numbers."; the empty-list message above |
| `linspace(lo, hi, n)` | a **list** of `n` evenly spaced numbers from `lo` to `hi` inclusive (`[lo]` for `n` of 1, `[]` for 0) | "The bounds of linspace() must be numbers."; "The count of linspace() must be a whole number from 0 to 1000000." |
| `randn(rows, cols, seed)` | `rows x cols` tensor of standard normal numbers | "The shape of randn() must be whole numbers of at least 1."; "The seed of randn() must be a whole number from 0 to 9007199254740992."; "A tensor can hold at most 1000000 numbers." |

`randn` is a pure function of its three arguments, so the same program prints the same
numbers on every machine and every run. It uses `math/rand/v2`'s PCG generator, whose
output stream is guaranteed to stay the same, seeded with `(seed, a fixed constant)`,
and turns uniform numbers into normal ones with the Box-Muller formula written in
`autograd`, not with the library's `NormFloat64`, whose tables the library is free to
change. The generator is created inside the call from the seed: no global generator, no
`time.Now`.

**Operations.** A tensor result remembers how it was made, as a scalar value does.

- `a + b`, `a - b`, `a * b` are element by element (`*` is the Hadamard product, not
  the matrix product). A plain number on either side becomes a `1 x 1` constant.
- `a @ b` is the matrix product: an `m x k` tensor times a `k x n` tensor is `m x n`. It is
  a new operator, `@`, with the same precedence and left associativity as `*` and `/`.
  Both operands must be tensors: "Operands must be tensors." at the operator (a number is
  not promoted, a `1 x 1` tensor is the way to write one).
- `tanh(t)`, `relu(t)` (the natives of ADR-039, which now accept a tensor as well as a
  scalar value), `sum(t)` and `mean(t)` (the last two give a `1 x 1` tensor).
- `/`, `%`, the comparisons and unary `-` are not defined on tensors and give the
  existing "Operands must be numbers." / "Operand must be a number."; `0 - t` is the
  negative. Division can be added without changing this design.

**Broadcasting, deliberately small.** Elementwise operations accept exactly three
combinations of shapes: the same shape; one side `1 x 1`, which is applied to every
element; one side `1 x c` and the other `r x c`, the `1 x c` row applied to every row (a
bias). It works with the row on either side. Everything else, including an `r x 1`
column against `r x c`, is a runtime error at the operator: "Shapes 3x2 and 2x3 do not
match." (rows, `x`, columns, left operand first). For `@` the error is "Shapes 2x3 and 2x3
can't be multiplied." when the columns of the left do not equal the rows of the right.
These checks are preconditions of the operations in the sense of design by contract: they
are made first, before anything is computed, by the function that needs them, and a
violation is reported, never repaired or ignored.

**Reading a tensor.**

| Use | Result |
|---|---|
| `t.rows`, `t.cols` | the shape, as numbers |
| `t.get(i, j)` | the number in row `i`, column `j`, from 0. "Row and column must be whole numbers."; "Row 2 is out of range for a tensor with 2 rows."; "Column 3 is out of range for a tensor with 3 columns." |
| `t.toList()` | a list of rows, each a list of numbers (lists are immutable, so this is a copy of the data as a value) |
| `t.grad` | a new `rows x cols` tensor holding the gradient, with no history; zeros until `backward()` has run on a result that depends on `t`. A copy, so that a later `backward()` does not change a tensor the program already holds |
| `t.detach()` | a new leaf with a copy of `t`'s numbers: no history, zero gradient |
| `t.backward()` | runs the backward pass from `t`, which must be `1 x 1`: "backward() needs a 1x1 tensor, not 3x2."; returns `nil` |

Another name is "Undefined property 'name'."; `t.rows = 1` is the existing "Only
instances have fields.".

**Equality, mixing, printing.** `==` on tensors is identity. A tensor mixed with a scalar
value (ADR-039) in `+ - *` is "Tensors and values can't be mixed." at the operator; a
tensor with anything but a tensor or a number is "Operands must be tensors or numbers.".
A tensor prints as `tensor(2x3) [[1, 2, 3], [4, 5, 6]]` when it holds at most 64 numbers
and as `tensor(10x10)` above, so that printing a training set does not flood the screen.
Numbers are formatted as `print` formats them.

**Why tensors compare by identity and lists by elements (ADR-042).** A list is a value
that nothing can change. A tensor is a node in a graph with a gradient that `backward()`
writes, so two tensors with the same numbers are different nodes with, in general,
different gradients, and "are they the same node" is the question `==` can usefully
answer. Tensors are also immutable in their numbers (there is no way to assign one) but
not in their gradient; the way `t.grad` returns a copy keeps that one mutable thing from
leaking into values the program already holds.

**How the backward pass works.** Each tensor made by an operation stores a `backward`
closure and its parents. The closure reads the finished numbers of its operands and the
gradient of the result and adds into the gradients of the parents:

- `C = A @ B`: `A.grad += C.grad @ B^T`, `B.grad += A^T @ C.grad`
- elementwise `+ - *`: the usual one-line rules, with the gradient of a broadcast operand
  summed over the elements it was applied to
- `tanh`, `relu`, `sum`, `mean`: one line each

`C.backward()` is the same walk as in ADR-039: find everything `C` depends on with an
explicit-stack depth-first search (iterative, so a long chain cannot overflow the Go
stack), order it so that every tensor comes after the tensors it is made of, **reset
every gradient in that graph to 0**, set `C`'s gradient to 1, and call the closures in
reverse order. A tensor used twice receives both shares (`+=`). Every result of an
operation and every gradient after the walk must be finite, or the operation or
`Backward` returns `ErrOverflow`, the rule `eval` and ADR-039 already follow.

**Errors are values.** `autograd` returns `ErrOverflow`, `ErrTooLarge` and `*ShapeError`
(which carries the two shapes and the operation, so `eval` can word the message); it never
panics on input a program can produce. `eval` turns them into a `RuntimeError` at the
operator or at the `)` of a native call.

**Training is a function of the old parameters.** A step of gradient descent writes the
new weights as a value computed from the old, not as a change to them:

```lox
loss.backward();
w = (w - lr * w.grad).detach();
```

`w.grad` is read, `lr * w.grad` is a new tensor, `w - ...` is a new tensor, and
`detach()` cuts its history, so `w` is again a leaf with a zero gradient. Three
consequences are the reason for this form. Gradients do not accumulate across steps,
because every step builds a new graph from new leaves; with an in-place update and no
reset (what PyTorch asks for with `zero_grad()`), forgetting one line would silently add
the gradients of all earlier steps. The program has no mutable parameter object, so the
update can be written, tested and reasoned about as an expression. And the graph of the
step that just ended is no longer reachable once `w` has been rebound: every tensor in
it, and every closure holding its operands, is garbage that Go's collector frees. Without
`detach()` the new `w` would point back to the old graph and so would the next one, and
the graph would grow by a whole step per step for the length of the program.

**The hot loop is native.** `@` runs a Go triple loop over `[]float64` (in row, inner,
column order so that the inner loop walks both operands through memory in order); one
Lox operation does `m * k * n` multiply-adds, where a scalar program would run that many
interpreted operations. The interpreter stays a tree walker (ADR-001); the speed comes
from the operation being coarse.

## Alternatives considered

- **Build tensors in Lox out of lists of scalar values (ADR-039).** Needs nothing new
  but `@`, and rejected: the layer of the sine network would be about 4,000 interpreted
  multiplications and additions and as many graph nodes per forward pass, thousands of
  times slower, and the topological sort of the scalar graph would run over all of them.
- **N-dimensional tensors with strides and general broadcasting.** What a real library
  does. Rejected: the network needs matrices, a row bias and a scalar; the extra
  generality is the largest part of such a library, and every rule in it is one more
  thing to test and to explain. Two dimensions can be extended later without changing
  the type's contract.
- **Store the local derivatives as numbers, like ADR-039.** Rejected for `@` by the size
  argument in the context, and so for consistency in the whole type: a closure is the
  one mechanism that works for every operation, and the scalar type keeps its simpler
  form, which a test can still inspect.
- **Extend `autograd.Value` to hold a matrix.** One type instead of two. Rejected: every
  scalar operation would carry a shape and a check it does not need, and ADR-039's
  public behaviour (`value(1) / 0`, read-only `data`) would have to be revisited.
- **Let scalar values and tensors mix, promoting a value to a `1 x 1` tensor.** Rejected:
  it hides which graph an expression lives in, and the two graphs would have to be
  joined, which neither can do. The error "Tensors and values can't be mixed." is cheap
  and says what to change.
- **Accumulate gradients like PyTorch and add `zero_grad()`.** Rejected for the reasons
  in the training paragraph; `backward()` resets, as ADR-039 decided.
- **Mutable parameters (`w.update(lr)` or `w = w - ...` in place).** Rejected: it would
  make tensors mutable in their numbers, and with that the identity of a tensor would
  matter in a second way and `toList()` could no longer share nothing with the tensor.
- **A matrix-multiply method (`a.matmul(b)`) instead of an operator.** Works with no new
  token. Rejected: `x @ w1 + b1` reads like the mathematics, the operator `@` is what
  Python adopted for matrix multiplication (PEP 465), and ADR-040 already set the
  pattern for a new operator (one token, one parser line, one case in `evaluateBinary`).
- **`NormFloat64` from the library for `randn`.** Shorter. Rejected: the library may
  change the numbers it returns from one Go version to the next, and the promise here is
  identical numbers everywhere. Box-Muller on the uniform generator is six lines.
- **A numeric library (gonum).** Faster. Rejected: standard library only (AGENTS.md); the
  matrices are small.
- **`float32`.** Half the memory. Rejected: Lox numbers are `float64` (ADR-010), and a
  second precision would need conversions at every boundary.

## Consequences

- One new token `@` (`AT`) in the scanner, one operator in the parser's `factor` level,
  one new case in `evaluateBinary`. **Existing tests use `@` as an arbitrary invalid
  character** (the scanner, parser, `main` and fuzz tests, and the fuzz seeds). The
  assertions in them are about what happens to a character the scanner does not know,
  not about `@`; the characters in those tests change to `$`, in a commit of their own,
  with every assertion otherwise the same. This is the only change to an existing test
  this decision causes, apart from the message of `tanh` and `relu` for an argument that
  is neither a value nor a tensor, which becomes "Argument to tanh() must be a value or a
  tensor." (and the same for `relu`), because the old text would now be wrong.
- `eval` gains `tensor`, `column`, `linspace`, `randn`, `sum`, `mean` as globals, a branch
  in `evaluateGet`, tensor dispatch before the scalar dispatch in `evaluateBinary`, and
  a tensor case in `Stringify`.
- Tensors are tested alone in `autograd` with table-driven "given ... then ..." tests;
  every gradient, including every broadcasting case and non-square matrix products, is
  checked against central finite differences on random shapes drawn from a seeded
  generator; `FuzzTensorBackward` checks that no graph panics and that the result is
  `ErrOverflow` or has only finite gradients.
- A graph node is a struct and a closure, so a long training loop allocates a lot of
  short-lived garbage per step; the collector deals with it, and a program of this size
  does not notice. The ceiling of 1,000,000 numbers is per tensor, not per program.
- The `Tensor` type is the first in the repository whose behaviour depends on a random
  generator; the dependence is a seed argument, so every test and every golden file stays
  deterministic.

## Concept

SE_03 — define-by-run graphs (the graph is built by running the program, so a Lox `if` or
a loop can change it from one step to the next) against a static graph compiled before
running; why an interpreter can still do numeric work quickly (a coarse native
operation: vectorisation); value semantics for lists against identity for tensors;
operator overloading with a new operator and its precedence; shapes as run-time
preconditions in a dynamic language, where a statically typed one could put them in the
type; functional update of parameters and why it makes the old graph garbage (memory
management and garbage collection); polymorphism for the sine program that follows, and
`map`, `filter` and `reduce` over layers.
SE_08 — one package, one job and a leaf dependency; a precondition checked where it is
needed; YAGNI (two dimensions, three broadcasting rules, no division); a decision about a
test: the invalid character in several tests changes and nothing they assert does.
SE_10 — an oracle for numeric code (finite differences) on random inputs from a seeded
generator, a fuzz property, deterministic randomness as an injected input.
