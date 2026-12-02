# Concepts map

Course concept → where it lives in the code → the ADR or test that shows it.
One short paragraph each; a paragraph is added in the pull request that adds the code.

## Index by exam concept

Each entry says where the concept lives, which ADR decided it, and which test shows it.
The sections after this index go into more detail, one pull request at a time.

### Type systems: static and dynamic typing
Lox is dynamically typed (ADR-010, ADR-012): a value is any Go value behind `any`, and a
wrong operand is found when the operation runs, as a runtime error with line and column
(`1 + "a"` is "Operands must be two numbers or two strings."). Go, the language the
interpreter is written in, is statically typed, so the same mistake in the interpreter's
own code is a compile error. The resolver (`resolver/resolver.go`, ADR-029) is a static
pass, but it checks scope, not types. Shown by the `wantError` rows of `eval/eval_test.go`
and `eval/tensor_test.go`: a tensor, a differentiable value and a plain number are three
kinds of number in one language, and mixing the first two is a run-time error.

### Type inference (not shown by Lox)
Lox has no type annotations and no type checker, so there is nothing to infer: a variable
holds whatever it was last given. The nearest thing is in Go, where the compiler infers
types (`var x = 1`, and the type argument of the generic `topologicalOrder` in
`autograd/graph.go` is inferred from its call). A language with static types and inference
(ML, Haskell, Rust) would work out that `fun (x) { return x * 2; }` takes and returns a
number and reject `double("a")` before running. In Interpretator that call fails only when
it runs.

### Classes and objects
`ClassStmt` in the parser, `Class` and `Instance` in `eval/class.go` and `eval/instance.go`,
fields set with `this.x = ...`, methods bound to their instance (`bind`). Instances and
classes are pointer values (ADR-032). Shown by `testdata/classes.src`, `bound_methods.src`
and by the `Linear`, `Tanh` and `Model` classes of `testdata/sin_mlp.src`.

### Inheritance
One superclass, written `class Linear < Layer` (ADR-036): the subclass keeps a pointer to its
superclass and a method is looked up through the chain (`findMethod`). `super.method()` is
bound once per class declaration (ADR-037). Shown by `testdata/inheritance.src`,
`super_chain.src` and `Tanh` inheriting `step` from `Layer` in `sin_mlp.src`.

### Multiple and prototype-based inheritance (not shown by Lox)
A Lox class has at most one superclass, so there is no diamond problem and no method
resolution order to explain. JavaScript inherits through prototype objects instead of
classes, and Python and C++ allow several superclasses. Go has neither classes nor
inheritance: it composes structs and satisfies interfaces implicitly, which is how the
interpreter's own types (`Callable`, `ast.Expr`) are polymorphic. `Model` in `sin_mlp.src`
uses composition (it has layers), not inheritance.

### Polymorphism, dynamic dispatch and late binding
`Model.forward` calls `layer.forward(activation)` on every layer without knowing whether it
is a `Linear` or a `Tanh`. Which method runs is decided when the call runs, from the class
of the object found then (`Instance.get`, then `Class.findMethod` up the chain). That is
late binding, and it is why a new layer type needs no change to `Model`. Shown by
`testdata/sin_mlp.src` and `testdata/inheritance.src`. Operator overloading is the same idea
one level down: `evaluateBinary` picks the meaning of `+`, `*` and `@` from the runtime types
of the operands (`tensorBinary`, `differentiableBinary`; ADR-039, ADR-043).

### Pure functions and referential transparency
`autograd.Add`, `Tensor.MatMul`, `Tanh` and the other operations return a new value and
change none of their arguments. `model.step(lr)` in `sin_mlp.src` returns a new model and
leaves the old one as it was, which the golden program checks ("training leaves the old
model untouched"). The one place that writes is `Backward`, and it writes only gradients,
which is why `t.grad` returns a copy. ADR-039, ADR-042, ADR-043.

### Anonymous functions (lambdas)
`fun (x) { return x * 2; }` is an expression (ADR-041): the parser decides it with one token
of look-ahead, and the evaluator makes a closure like any function. Shown by
`testdata/lambdas.src` and `eval/lambda_test.go`.

### Higher-order functions: map, filter, reduce
`xs.map(fn)`, `xs.filter(fn)`, `xs.reduce(fn, start)` (ADR-042, `eval/list.go`). `reduce` is
the general fold: the forward pass of the network is a `reduce` over its layers and the sine
function is a `reduce` over the Taylor terms (`testdata/sin_mlp.src`). Shown by
`testdata/lists.src` and `eval/list_callbacks_test.go`.

### Critical architectural choices
A tree-walking interpreter over a bytecode VM (ADR-001); errors as values (ADR-002,
ADR-011); the resolver as its own pass (ADR-029); `autograd` as a leaf package that only
`eval` imports, checked by depguard; tensors with their own backward closures instead of
stored derivatives (ADR-043); a purely functional training step. Each ADR lists the
alternatives it rejected and why.

### Language implementation: lexing, parsing, semantic analysis
Lexing in `scanner/scanner.go` (one table of single characters), recursive descent in
`parser/parser.go` (ADR-006) with errors as values and recovery (ADR-007, ADR-017), semantic
analysis in `resolver/resolver.go` (ADR-029, ADR-031), evaluation in `eval`. What each new
piece of syntax cost is in the sections below: lambdas needed a one-token look-ahead
(ADR-041), lists needed `[`, `]` and a postfix at the level of a call (ADR-042), `@` needed
one token, one name in the `factor` rule and one case in `evaluateBinary` (ADR-043), and none
of them needed a change to the resolver beyond one case per new syntax-tree node.

### Interpreter, compiler and JIT; why the hot loop is native Go
A compiler translates a program to machine code before it runs, a JIT does so while it runs
for the parts that run often, and Interpretator walks the syntax tree and does the work
itself (ADR-001). Walking a tree costs far more per operation than a machine instruction, so
`a @ b` is one Lox operation that runs `m * k * n` multiply-adds in a Go loop
(`Tensor.MatMul`). The interpreter's cost is paid once per matrix product and not once per
number: vectorisation by making the operation coarse. The sine network trains in about a
second for that reason. Shown by `testdata/sin_mlp.src`.

### Define-by-run against static graphs
A tensor result remembers the operation that made it, and `backward()` walks that history.
The graph is built by running the program, so a Lox `if` or loop can change it from one
training step to the next. A static graph (the early TensorFlow style) is described first and
run afterwards. ADR-043; shown by `TestInterpretTensorBackward`.

### Errors as values against panics and exceptions
Every mistake in a user's program is an error value with line and column (`eval.RuntimeError`,
`parser.Error`, `autograd.ShapeError`), returned up the call stack and printed by `cmd`; a panic means a
bug in the interpreter. This is Go's convention (an `error` result and `errors.Is`/`As`),
where Java, Python and JavaScript throw exceptions that unwind the stack on their own. The
price is an `if err != nil` at every call; the gain is that the path of an error is visible in
the code and a fuzz test can state "never panics". `return` is the one signal that uses the
error channel on purpose (ADR-024). ADR-002, ADR-011; shown by `FuzzInterpret`,
`FuzzTensorBackward` and every `wantError` row in the tests.

### Memory management and graph lifetime
Go's garbage collector frees everything; the interpreter frees nothing by hand. A tensor graph
stays alive while anything points at its result. The training step
`w = (w - lr * w.grad).detach();` rebinds `w` to a leaf with no history, so the graph of the
step that just ended is unreachable and collected. Without `detach()` each new `w` would point
back to the old graph and the graph would grow by a step per step. ADR-039, ADR-043; shown by
`TestDetachCutsTheGradient` and the 4,000-step loop in `sin_mlp.src`.

### Value semantics against reference semantics
A list is an immutable value compared by its elements (`[1] == [1]` is true, ADR-042); a tensor
is a node with a gradient that `backward()` writes, so `==` is identity and `t.grad` hands out
a copy (ADR-043). Instances and functions are references. Shown by
`TestInterpretTensorIdentity` and `testdata/lists.src`.

### Iteration instead of recursion
Walking a graph in topological order uses an explicit stack (`topologicalOrder` in
`autograd/graph.go`, shared by scalar values and tensors) because a Lox loop can build a chain
hundreds of thousands of nodes deep and a recursive walk would overflow the Go stack. Lox
functions have a call-depth limit for the same reason (ADR-025). Shown by
`TestBackwardHandlesALongChain` and `TestTensorBackwardHandlesALongChain`.

### Design by contract
Each operation states what it needs and checks it first, in the function that needs it, and a
violation is reported, never repaired: `a @ b` needs matching inner sizes ("Shapes 2x3 and 2x3
can't be multiplied."), `backward()` needs a `1 x 1` tensor, `xs[i]` needs a whole number in
range, `randn` needs a seed it can represent exactly. ADR-042, ADR-043; shown by
`TestBackwardNeedsA1x1Result` and the error rows of `eval/tensor_test.go`.

### Testing against an oracle, and deterministic randomness
Every analytic gradient is compared with central finite differences on random shapes from a
seeded generator, so the test does not share code with the thing it tests. `randn` is a pure
function of its seed, so the sine program and its golden output are the same on every run.
SE_10; shown by `checkGradients` in `autograd/tensor_test.go` and `testdata/sin_mlp.src`.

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
`topologicalOrder` in `autograd/graph.go` is an explicit-stack depth-first search that yields
a topological order (it began as `dependencies` in `autograd/value.go`). A Lox loop can build a chain a million nodes deep, and a recursive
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

## Anonymous functions

### Anonymous functions (lambdas) and first-class functions
`fun (x) { return x * 2; }` is an expression (`ast.Lambda`), so a function can be written
where it is used: stored in a variable, passed as an argument, returned from another
function, called at once. It evaluates to the same `Function` a named declaration makes,
printed as `<fn>`. ADR-041; `eval/lambda_test.go`; `testdata/lambdas.src`.

### Closures: variables, not values
A lambda keeps the environment it was made in (`newFunction(node.Function, i.environment,
false)` in `eval/eval.go`), so a counter made by a function keeps counting after that
function returned, and two counters from two calls have separate variables. A variable
declared inside a loop body is new in every iteration; the loop variable itself is one
variable that every lambda in the loop shares. `TestInterpretLambdaClosures`.

### Language implementation: what one new syntax costs
Scanning needed nothing (`fun` was already a keyword). The parser got one production
(`lambda` in `primary`) and one token of look-ahead (`checkNext`) so that `fun (` means a
lambda and `fun name` still means a declaration without backtracking. The resolver got one
case that reuses `resolveFunction`, so a lambda has the same error rules as a named
function (return at top level, duplicate parameter, `this` outside a class). The evaluator
got one case. ADR-041; `TestParseLambda*`, `TestResolveLambda*`.

### Semantic analysis: static scope for a function with no name
The resolver computes, for every variable read inside a lambda, how many scopes up it is
declared (`TestResolveLambdaDepth`). A lambda adds one scope for its parameters and
declares no name in the scope around it, so it can recurse only through a variable that
holds it.

### Type system: functions are dynamically typed values
A lambda has no declared parameter or result types; a call with the wrong number of
arguments is a run-time error at the closing parenthesis ("Expected 1 arguments but got
0."). There is no type inference: Lox never infers a type, because it never has one to
check before running.

## Immutable lists

### Immutability and value semantics against reference semantics
A list never changes after it is made: there is no `xs[i] = v` (the parser rejects it
with "Lists are immutable.") and `append` and `concat` copy (`eval/list.go`). Two names
for one list therefore cannot disagree, which removes aliasing bugs, and a function that
receives a list cannot damage it. Instances are the opposite: `a.x = 1` is visible
through every name for `a`. ADR-042; `TestInterpretListsAreImmutableValues`,
`TestInterpretAppend`.

### Structural against identity equality
`==` on lists compares element by element (`valuesEqual`), because without mutation
there is no identity worth asking about. Functions, instances and differentiable values
inside a list are still compared by identity. The recursion ends because a list cannot
contain itself. ADR-042; `TestInterpretListEquality`.

### Heterogeneous lists in a dynamic language, against generics
A list holds `any`: `[1, "a", nil, [2, 3]]` is fine, and a wrong element type shows up
only when an operation meets it ("Operands must be numbers."). In Go this would be
`[]any` or a generic `List[T]`; in a statically typed language the element type of
`map`'s result would be checked before the program runs. There is no type inference
here: nothing is inferred because nothing is declared. `TestInterpretListLiterals`.

### Higher-order functions: map, filter, reduce
`xs.map(fn)`, `xs.filter(fn)` and `xs.reduce(fn, start)` take any callable and give back
a new list or value (`mapMethod`, `filterMethod`, `reduceMethod`). `reduce` is the fold
the other two can be written with (`TestInterpretListPipelines` checks that `map` equals
a `reduce` that appends). A callback of the wrong arity gets the same error a direct call
would get (`callableFor`). `testdata/lists.src`.

### Pure functions and referential transparency
Every list operation is a pure function of its arguments: `[1, 2].map(f)` gives the same
list every time if `f` is pure, and it can be replaced by its value. A callback with
side effects (`print` inside `map`) makes the call impure, which the tests show on
purpose (`given a function with side effects, calls it once per element ...`).

### Language implementation: what a collection needs from each stage
Scanner: two tokens (`[`, `]`). Parser: a literal in `primary`, a subscript as a postfix
in `call` at the level of calls and properties, and one extra case in `assignment` that
turns `xs[0] = 1` into a positioned error instead of an evaluator case. Resolver: the
elements and the subscript are walked like any expression. Evaluator: a value type, two
expression cases, one property table and two natives. ADR-042; `TestParseListLiteral`,
`TestParseIndex`, `TestParseIndexAssignmentIsRejected`, `TestResolveListDepth`.

### Errors as values, with a position
An index outside the list is "Index 3 is out of range for a list of length 3." at the
`[`, a runtime error value with line and column, not a Go panic (`evaluateIndex`).
`range(n)` refuses `n` above 1,000,000 so that a program cannot make the interpreter
run out of memory; `FuzzInterpret` has list programs among its seeds.

### Design by contract
Each native states its precondition and reports a violation at the call: `len` needs a
list, `range` a whole number in 0..1,000,000, `concat` a list, a callback the right
number of parameters. `TestInterpretRange`, `TestInterpretMap`.

## Tensors (ADR-043; `autograd.Tensor` in Go, the Lox surface in `eval/tensor.go`)

### Define-by-run graphs
A tensor result remembers the operation that made it, and `backward()` walks that
history. The graph is built by running the program, so a Lox `if` or loop can change it
from one step to the next; a static graph would be fixed before running. Training
builds a new graph in every step. ADR-043.

### Why the hot loop is native Go (vectorisation)
The interpreter walks a syntax tree, which costs far more per operation than a machine
instruction. `a @ b` is one Lox operation that runs `m * k * n` multiply-adds in a Go loop
over `[]float64`, so the interpreter's overhead is paid once per matrix product and not
once per number. The interpreter stays a tree walker (ADR-001); the speed comes from the
operation being coarse. ADR-043.

### Closures stored in graph nodes, against stored numbers
The scalar graph of ADR-039 stores the local derivative of each node as numbers. A matrix
product's local derivative would be about 1.3 million numbers for the sine network's
layers, so a tensor node stores a backward closure instead and computes the gradients
from the finished numbers. ADR-043.

### Design by contract: shapes as preconditions
`a + b` needs the same shape, a `1 x 1`, or a bias row; `a @ b` needs matching inner
dimensions; `backward()` needs a `1 x 1` tensor. Each is checked first, by the function
that needs it, and a violation is a reported runtime error ("Shapes 3x2 and 2x3 do not
match.") and never repaired. A statically typed language could carry the shape in the
type and reject the program before it runs. ADR-043.

### Memory management: the graph of a finished step is garbage
`w = (w - lr * w.grad).detach()` rebinds `w` to a new leaf with no history, so nothing
points at the graph of the step that just ended and Go's collector frees it. Without
`detach()` each step's graph would stay reachable through the next one. ADR-043.

### Functional update and immutability
The update is an expression over the old parameters, not a change to them. Gradients
cannot accumulate across steps because each step builds new leaves, and `backward()`
resets gradients before it walks. Lists are immutable values (ADR-042); tensors compare by
identity because their gradient is written by `backward()`. ADR-043.

### Where the tensor concepts live in the Go code (`autograd/tensor.go`)
| Concept | Code | Test that shows it |
|---|---|---|
| Closures in graph nodes | `Tensor.propagate`, set by `elementwise`, `MatMul`, `mapElements`, `reduce` | `TestBackwardThroughMatMulMatchesFiniteDifferences` |
| Broadcasting by strides | `broadcast`, `stride.at` | `TestBackwardThroughBroadcastingMatchesFiniteDifferences` |
| Iteration instead of recursion | `topologicalOrder` (shared with scalar `Value`) | `TestTensorBackwardHandlesALongChain` |
| Design by contract | `ShapeError`, `Backward`'s 1x1 check | `TestBackwardNeedsA1x1Result` |
| Memory: cut the graph | `Detach` | `TestDetachCutsTheGradient` |
| Determinism and seeds | `Randn` (PCG plus hand-written Box-Muller) | `TestRandnPinsItsFirstNumbersForASeed` |
| Testing against an oracle | `checkGradients` with central finite differences on `sum(result * W)` | every `...MatchesFiniteDifferences` test |
| Property-based testing | `FuzzTensorBackward` | its seed corpus plus 20 s in CI |

Generic code: `topologicalOrder[Node comparable]` is the one place where Go generics are
used, because the scalar and tensor graphs need the same walk over different node types.

### Where the tensor concepts live in the Lox surface (`eval/tensor.go`)
| Concept | Code | Test that shows it |
|---|---|---|
| Operator overloading with a new operator | `token.At`, `factor` in the parser, `tensorBinary` in `evaluateBinary` | `TestParseFactor`, `TestInterpretMatMul` |
| Polymorphism by dispatch on the runtime type | `tensorBinary` before `differentiableBinary`; `newValueFunction` takes a value or a tensor | `TestInterpretTensorElementwise`, `TestInterpretTensorFunctions` |
| Dynamic typing: three kinds of number in one language | plain number, differentiable value, tensor; mixing the last two is an error | `given a tensor and a differentiable value, reports that they can't be mixed` |
| Errors as values with a position | `nativeFailure` for natives, `RuntimeError` at the operator | every `wantError` row of `tensor_test.go` |
| Structural against identity equality | `valuesEqual` is `==` on pointers for a tensor | `TestInterpretTensorIdentity` |
| Immutability and functional update | `w = (w - lr * w.grad).detach();` | `tensors.src` |
| Deterministic randomness as an argument | `randn(rows, cols, seed)`, no global generator | `TestInterpretRandn` |
| Higher-order functions over the new type | `range(n).map(fun (i) { ... })` builds the rows given to `tensor()` | `TestInterpretTensorConstruction` |

## The sine network (`testdata/sin_mlp.src`, `examples/sin_mlp.lox`)

### Subtype polymorphism and the Liskov substitution principle
`Model` holds a list of `Layer`s and calls `forward` and `step` without knowing the kind. `Tanh`
has no parameters and inherits `step` from `Layer` (it returns itself); `Linear` overrides it. Any
`Layer` can stand where a `Layer` is expected, which is the program running. Nothing here shows a
violation, and a test of it would be the golden program itself: swap `Tanh()` for a subclass that
overrides `forward` and the model still trains.

### Inheritance used for a default, composition used for structure
`Linear < Layer` and `Tanh < Layer` inherit behaviour (`step`). `Model` does not inherit: it has layers
(composition), because a model is not a kind of layer here. ADR-043 and the README say why.

### Higher-order functions and the fold
`reduce` runs the forward pass over the layers (`activation -> layer.forward(activation)`) and builds the
Taylor series of `sin`; `map` makes the training targets and updates every layer; `reduce` also finds the
largest error. A `for` loop appears only where a step must happen in order, the training loop.

### Immutability and referential transparency
`model.step(lr)` returns a new model and leaves the old one as it was; the golden file checks that
(`training leaves the old model untouched`). Nothing assigns to a field after `init`.

### Closures
`step` hands `map` a lambda that closes over `lr`; `sine` builds a lambda that closes over `x`.

### Testing a stochastic program deterministically
`randn` takes a seed, so the starting weights are the same on every run, and the golden output holds only
facts that are `true` or `false`, never a raw float, so a processor that rounds the last bit differently
(fused multiply-add on ARM) cannot break it. The thresholds leave a margin of about 2.6x (largest error 0.057 against 0.15) to 20x (prediction at 0) against the measured
result, so they test that the network learned, not what exactly it learned.

### Where Interpretator does not show a concept
Static typing, type inference, generics, multiple inheritance and prototype-based inheritance are not in
this program. Lox is dynamically typed, so a wrong layer fails when it runs; a statically typed language
would reject it before. A full statement of what Lox and Go do instead is completed with the rest of the
concepts map in the last pull request.
