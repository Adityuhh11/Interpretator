# Concepts map

Course concept → where it lives in the code → the ADR or test that shows it.
One short paragraph each; a paragraph is added in the pull request that adds the code.

## Differentiable scalar values

### Operator overloading by dispatch on the operand types
`evaluateBinary` in `eval/eval.go` checks the runtime types of both operands. When one
is a differentiable value, `differentiableBinary` in `eval/differentiable.go` handles
`+ - * /`; otherwise the ordinary number rules and error messages apply. A plain number
next to a value is promoted to a constant value at run time, which a statically typed
language would need an explicit conversion rule for. Shown by ADR-039 and
`eval/differentiable_test.go`.

### Dynamic typing: a new type without new syntax
A value is just another Go type behind `any` (ADR-010). No keyword, no grammar change:
`value(x)` is a native function, and `tanh(w * x + b)` is parsed like any expression.
`value(1) + "a"` is the same strict-typing error as `1 + "a"` (ADR-012).

### Encapsulation
`data` and `grad` are read-only properties of a value (`valueProperty`); the fields in
`autograd.Value` are unexported and the package offers `Data()` and `Grad()` only.
`y.data = 1` is the existing "Only instances have fields." error.

### Pure functions and the derivative as a function of a function
`autograd.Add`, `Mul`, `Tanh` and the others return a new value and change none of their
arguments; only `Backward` writes, and only the `grad` fields. The local derivative of
each operation is worked out when the value is made, while its operands are at hand
(`operation` in `autograd/value.go`). ADR-039.

### Language implementation: one pipeline stage, one dependency direction
`autograd` is a leaf beside the pipeline: it imports nothing from the interpreter and
only `eval` may import it. depguard checks it in CI (`.golangci.yml`). ADR-039.

### Errors as values, not panics
`ErrDivisionByZero` and `ErrOverflow` are returned by `autograd`; `eval` turns them into
a `RuntimeError` with line and column at the operator. Every result, local derivative
and gradient must be finite. ADR-002, ADR-011, ADR-039; `FuzzBackward` checks "never
panics, or `ErrOverflow`, or every gradient finite".

### Iteration instead of recursion
`dependencies` in `autograd/value.go` is an explicit-stack depth-first search that yields
a topological order. A Lox loop can build a chain a million nodes deep, and a recursive
walk would overflow the Go stack. Shown by `TestBackwardHandlesALongChain` in
`autograd/value_test.go`.

### Memory management: the graph lives as long as its result
Every operation allocates a node that points at its parents, so the whole graph stays
alive while any reference to the result exists, and is garbage collected when none does.
Go's collector frees it; the interpreter does no manual memory management. ADR-039,
"Consequences".

### Testing numeric code against an oracle
Every analytic gradient is also checked against central finite differences
(`autograd/value_test.go`), instead of against hand-computed numbers. ADR-039, SE_10.
