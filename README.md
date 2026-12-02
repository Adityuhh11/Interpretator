# Interpretator

A tree-walking interpreter for Lox, the small dynamically typed language from
Robert Nystrom's *Crafting Interpreters*, written in Go with the standard library
only. It covers the whole of part II of the book (chapters 4–13): scanning,
parsing, evaluation, statements and scope, control flow, functions and closures,
static resolution, classes and inheritance.

The book's reference implementation is in Java. This one is a redesign for Go:
errors are values instead of exceptions, input, output and the clock are injected,
and every stage is a function with no package-level state, so each one can be
tested on its own.

## What a program can do

| Use case | Example | Shown in |
|---|---|---|
| Arithmetic (`+ - * / %`), strings, comparison, logic | `print (1 + 2) * 3 == 9 and "a" + "b" == "ab";` | `testdata/arithmetic.src` |
| Variables and nested block scope | `var a = 1; { var a = 2; print a; } print a;` | `testdata/scopes.src` |
| Control flow | `if`, `else`, `while`, `for`, short-circuit `and`/`or` | `testdata/control_flow.src` |
| Functions, recursion, closures | `fun makeCounter() { var i = 0; fun count() { i = i + 1; return i; } return count; }` | `testdata/closures.src`, `testdata/fibonacci.src` |
| Anonymous functions | `var double = fun (x) { return x * 2; };` | `testdata/lambdas.src` |
| Classes, fields, methods, `this`, `init` | `class Point { init(x) { this.x = x; } }` | `testdata/classes.src`, `testdata/bound_methods.src` |
| Inheritance and `super` | `class BostonCream < Doughnut { cook() { super.cook(); } }` | `testdata/inheritance.src`, `testdata/super_chain.src` |
| Immutable lists with `map`, `filter`, `reduce` | `print [1, 2, 3].map(fun (n) { return n * n; });` | `testdata/lists.src` |
| Tensors with `@` and gradients | `var out = tanh(x @ w + b); sum(out * out).backward(); print w.grad;` | `testdata/tensors.src` |
| A neural network that learns sin(x), written in Lox | `class Linear < Layer { forward(x) { return x @ this.w + this.b; } }` | `testdata/sin_mlp.src`, `examples/sin_mlp.lox` |
| A native function with an injected clock | `print clock();` | `testdata/native.src` |
| Derivatives of scalar expressions | `var y = x * x; y.backward(); print x.grad;` | `testdata/autograd.src` |
| A neuron with gradients | `var out = tanh(w1 * x1 + w2 * x2 + b); out.backward(); print w1.grad;` | `testdata/neuron.src` |
| Errors with line and column, all reported at once | `1:11 Error at 'A': A class can't inherit from itself.` | `testdata/*_errors.src` |

All paths are under `cmd/interpretator/`. Each `.src` file has a `.out` file next to
it with the exact expected output, and the end-to-end test runs every pair.

## Language

### Differentiable values

A differentiable value is a number that remembers how it was made, so the interpreter
can tell how much a result changes when an input changes (ADR-039). Plain numbers
stay plain; only these built-ins make or use values.

| Built-in | What it does |
|---|---|
| `value(x)` | makes a differentiable value from the number `x`; any other argument is a runtime error at the `)`; prints as `value(3)` |
| `+` `-` `*` `/` | work on two values, or on a value and a number (the number becomes a constant value); the result is a value. `value(1) / 0` is "Division by zero." and a result beyond the float range is "Number overflow." |
| `==` `!=` | compare values by identity: `value(1) == value(1)` is `false` |
| `tanh(v)`, `relu(v)` | the hyperbolic tangent of a value, and the value if positive else 0; anything but a value is a runtime error at the `)`. At 0 the derivative of `relu` is taken to be 0 |
| `v.data` | the plain number a value holds; read-only |
| `v.grad` | the derivative of the value `backward()` last ran on with respect to `v`; `0` before that; read-only |
| `v.backward()` | makes `v.grad` 1 and every other gradient in the expression that built `v` its derivative of `v`: the chain rule, a value used twice gets both shares. Calling it again gives the same answer. Returns `nil`. "Number overflow." if a gradient leaves the float range |
| `<` `<=` `>` `>=`, unary `-` | not defined on values: "Operands must be numbers." and "Operand must be a number." |

### Lists

A list is an immutable value (ADR-042): nothing changes a list after it is made, and
every operation that would change one gives back a new one.

| Use | What it does |
|---|---|
| `[1, "a", nil, [2, 3]]`, `[]` | a list literal; elements are any values; no trailing comma; prints as `[1, a, nil, [2, 3]]` |
| `xs[i]` | the element at position `i`, counted from 0. A runtime error at the `[`: "Index must be an integer.", "Index 3 is out of range for a list of length 3." (no negative positions), "Only lists can be indexed." |
| `xs[i] = v` | a syntax error, "Lists are immutable." at the `=` |
| `len(xs)` | the number of elements |
| `range(n)` | `[0, 1, ..., n-1]`; `n` is a whole number from 0 to 1,000,000 |
| `xs.append(v)`, `xs.concat(ys)` | a new list with `v` at the end, or with the elements of `ys` after those of `xs` |
| `xs.map(fn)`, `xs.filter(fn)`, `xs.reduce(fn, start)` | `fn` is any callable: a lambda, a named function, a native, a bound method or a class. A wrong argument count gives the usual "Expected N arguments but got M." at the `)` |
| `==` `!=` | compare lists element by element, so `[1, [2]] == [1, [2]]` is `true`; every list is truthy, also `[]` |

```lox
print range(6).filter(fun (n) { return n % 2 == 0; })
               .map(fun (n) { return n * n; })
               .reduce(fun (sum, n) { return sum + n; }, 0);   // 20
```

### Tensors

A tensor is a two-dimensional block of numbers that remembers how it was made, so that
`backward()` can compute gradients (ADR-043). Tensors compare by identity (`==` is true only
for the same tensor), and a tensor in a condition is truthy.

| Use | What it does |
|---|---|
| `tensor([[1, 2], [3, 4]])`, `column([1, 2, 3])` | a tensor from a list of rows, or a `3 x 1` tensor from a list of numbers |
| `linspace(lo, hi, n)` | a **list** of `n` evenly spaced numbers from `lo` to `hi`, both included |
| `randn(rows, cols, seed)` | standard normal numbers; the same arguments always give the same numbers |
| `a + b`, `a - b`, `a * b` | element by element. Shapes must be equal, or one a `1 x 1`, or one a `1 x c` row applied to every row of an `r x c` tensor. A plain number counts as `1 x 1` |
| `a @ b` | the matrix product, at the precedence of `*`: an `m x k` times a `k x n` is `m x n` |
| `tanh(t)`, `relu(t)`, `sum(t)`, `mean(t)` | the first two keep the shape; the last two give a `1 x 1` tensor |
| `t.rows`, `t.cols`, `t.get(i, j)`, `t.toList()` | read a tensor; `toList()` gives a list of rows |
| `t.backward()` | for a `1 x 1` tensor: sets `grad` of every tensor it was made from |
| `t.grad`, `t.detach()` | the gradient as a new tensor (zeros until `backward()`), and a copy of the numbers with no history |
| `/`, `%`, comparisons, unary `-` | not defined on tensors |

A shape mistake is a runtime error at the operator ("Shapes 2x3 and 2x3 can't be multiplied.").
A training step is a function of the old weights: `w = (w - 0.1 * w.grad).detach();`.

```lox
var w = tensor([[3, 4]]);
sum(w * w).backward();
print w.grad;                       // tensor(1x2) [[6, 8]]
w = (w - 0.5 * w.grad).detach();
print w;                            // tensor(1x2) [[0, 0]]
```

### Example: a network that learns sin(x)

`examples/sin_mlp.lox` trains `1 -> 16 -> tanh -> 16 -> tanh -> 1` on 64 points of
`sin` between -pi and pi, entirely in Lox:

```
go run ./cmd/interpretator examples/sin_mlp.lox
```

It prints the mean squared error every 500 steps (about 0.86 at the start, about 0.001
after 4,000 steps, in about a second) and then an ASCII plot, `o` for sin(x), `*` for the
network, `#` where they agree.

The program uses most of the language on purpose. Classes with inheritance and
polymorphism (`Layer`, `Linear < Layer`, `Tanh < Layer`, `Model`: a `Model` calls
`forward` and `step` on each layer without knowing which kind it is); `reduce` over the
layers for the forward pass and for the sine function, which is written as a Taylor series
because Lox has no `sin`; `map` for the training points and for the update of every layer;
closures; tensors, `@` and `backward()`. The update is functional: `step` returns a new
model built from `(w - lr * w.grad).detach()` and never changes the old one.

`testdata/sin_mlp.src` is the same program as a golden test. It prints only facts that are
`true` or `false` (final loss below 0.01, below a fiftieth of the starting loss, the
prediction at pi/2 within 0.1 of 1, and so on) and never a raw float, so the expected
output does not depend on the last bit of a floating-point result on another processor.
`randn` is seeded, so the starting weights, and therefore the run, are the same every time.

## Set up and run

You need Go 1.27 or newer. For linting, golangci-lint v2.

```sh
git clone https://github.com/Adityuhh11/Interpretator.git
cd Interpretator
make build                 # go build ./...
make test                  # go test -race -cover ./...
```

Run a program from a file, or pipe one in:

```sh
go run ./cmd/interpretator cmd/interpretator/testdata/inheritance.src
echo 'print "hello, " + "world";' | go run ./cmd/interpretator
```

The exit code says what happened, following the BSD `sysexits` convention the book
uses:

| Exit | Meaning |
|---|---|
| 0 | the program ran |
| 64 | wrong command line |
| 65 | the source has syntax or resolution errors; nothing ran |
| 66 | the script file cannot be read |
| 70 | the program failed while running |

## How it is built

Each stage is its own package and only depends on the ones before it:

```
source ──scanner.Scan──▶ tokens ──parser.Parse──▶ syntax tree ──resolver.Resolve──▶ scope depths ──eval.Interpret──▶ output
```

| Package | Job | Depends on |
|---|---|---|
| `token` | token types and keywords | — |
| `scanner` | source text → tokens | `token` |
| `ast` | syntax tree nodes, pure data; a printer for tests | `token` |
| `parser` | tokens → syntax tree, recursive descent with error recovery | `token`, `ast` |
| `resolver` | works out, for every variable use, how many scopes up it is declared | `token`, `ast` |
| `eval` | runs the tree: environments, functions, classes, instances | `token`, `ast`, `autograd` |
| `autograd` | scalar automatic differentiation ([ADR-039](docs/decisions/ADR-039-differentiable-scalar-values.md)); a leaf beside the pipeline | — |
| `cmd/interpretator` | wires the stages to files, stdin, stdout and exit codes | all of the above |

The syntax tree knows nothing about running: `parser`, `resolver` and `eval` all
read it, and none of them change it. The resolver hands its answer back as a
separate table instead of writing into the tree.

Every design decision is written down as an ADR in [`docs/decisions/`](docs/decisions/),
with the options that were considered and why one won.

## Code quality and analysis tools

| Tool | What it checks | Run it |
|---|---|---|
| `gofmt` | one formatting for all code, so style is never a review topic | `make fmt` |
| `go vet` | suspicious constructs the compiler accepts | `go vet ./...` |
| golangci-lint | `staticcheck`, `govet`, `unused`, `errcheck`, and `funlen` and `gocyclo` for Long Function and complex branching; config in [`.golangci.yml`](.golangci.yml) | `make lint` |
| Unit and integration tests | every stage through its public API; table-driven, named "given … then …" | `make test` |
| End-to-end tests | the real binary on 38 programs, compared to golden output and exit codes, and a smoke test of `examples/sin_mlp.lox` | `go test ./cmd/interpretator` |
| Fuzz tests | scanner, parser, resolver, evaluator and interpreter never panic on any input; `autograd.Backward` never panics and leaves finite gradients | `go test ./parser -fuzz FuzzParse`, `go test ./autograd -fuzz FuzzBackward` |
| Race detector and coverage | `go test -race -cover`; every package except `cmd` is at 100 % statement coverage | `make test` |
| GitHub Actions | runs format, vet, lint and the tests on every push and pull request; config in [`.github/workflows/ci.yml`](.github/workflows/ci.yml) | automatic |

Package boundaries are enforced by depguard in CI; `autograd` imports nothing from the interpreter and only `eval` may import it.

## How it was developed

- One branch and pull request per chapter. Each chapter ends with a review pass that
  names the smells it finds and removes them in separate refactoring commits.
- Commits are small and do one thing, in the form `<gitmoji> type(scope): summary`.
  A refactoring commit never changes behaviour or what a test asserts; when it
  changes an API, the test call sites move with it.
- Behaviour is pinned by tests before a refactoring, and the tests themselves are
  checked by breaking the code they protect (mutation checks).

Further documents:

- [Clean code principles and where they are in the code](docs/clean-code-principles.md)
- [Refactoring log](docs/refactoring-log.md): every refactoring, the smell, the commits and the tests that protected it
- [Architecture decision records](docs/decisions/)
- [Journal](docs/journal.md): what was built, bugs found and what was learned, per session

## Contributing

Start with [`CONTRIBUTING.md`](CONTRIBUTING.md). The rules for code, tests and refactoring, which agents follow too, are in [`AGENTS.md`](AGENTS.md).

## Ownership

Single-person project.
