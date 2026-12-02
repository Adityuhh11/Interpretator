# Clean code principles and where they are followed

Each principle links to a place in the code that shows it and, where there is one,
to the ADR or commit that explains the decision. Line links point at `main`.

## Names

| Where | What to see |
|---|---|
| [`resolver.isBeingDeclared`](../resolver/resolver.go#L267), [`Environment.ancestorHolding`](../eval/environment.go#L61), [`Scanner.addPairOrSingle`](../scanner/scanner.go#L138) | A function name says what it answers or does, so the call site reads as a sentence: `if r.isBeingDeclared(node.Name)`. |
| [`exitDataError`](../cmd/interpretator/main.go#L22), [`maxCallDepth`](../eval/interpreter.go#L22), [`maxCallArguments`](../parser/parser.go#L13) | Named constants instead of magic numbers. |
| [`ast.ThisName`](../ast/ast.go#L66), [`ast.InitializerName`](../ast/stmt.go#L54) | A string that two packages must agree on is spelled once (commit `6e2fa2e`, Replace Magic Literal). |
| [`FunctionStmt.HasInitializerName`](../ast/stmt.go#L56) | Says it checks the name only: a plain `fun init` is not an initializer, the flag on [`Function`](../eval/function.go#L9) is. |

## Functions: size, arguments, return values

| Where | What to see |
|---|---|
| [`analyze`](../cmd/interpretator/main.go#L57) | Three steps at one level of abstraction: scan, parse, resolve, with one shared error exit (commit `65e78a7`). |
| [`or` … `factor`](../parser/parser.go#L416) | Each precedence level is one line that only says which operators, which operand rule and which node. |
| [`leftAssociative`](../parser/parser.go#L450), [`arithmetic`](../eval/eval.go#L226), [`compare`](../eval/eval.go#L275) | What varies is passed in as a function, so one loop or one type check serves every operator (Parameterize Function, commits `97855d5`, `af72de7`, `7d6e1d5`). |
| [`Class.findMethod`](../eval/class.go#L15) | Returns `(method, found)`: "not found" is an ordinary answer, not an error. |
| `funlen` and `gocyclo` in [`.golangci.yml`](../.golangci.yml) | Function length is checked by a tool in CI, not only by eye. |

## Appropriate data types

| Where | What to see |
|---|---|
| [`functionKind`](../resolver/resolver.go#L13), [`classKind`](../resolver/resolver.go#L22) | A bool that needed a third state became a named type with constants (Replace Type Code, commit `0d41e90`, [ADR-035](decisions/ADR-035-the-parser-and-the-resolver-know-the-kind-of-function.md)). |
| [`ast.Expr`](../ast/ast.go#L7), [`ast.Stmt`](../ast/stmt.go#L5) | Expressions and statements are separate interfaces, so the compiler rejects a statement where an expression belongs ([ADR-014](decisions/ADR-014-statements-are-a-separate-interface.md)). |
| [`Class`](../eval/class.go#L5), [`Instance`](../eval/instance.go#L9) | Used as pointers, so `==` is identity, which is what Lox equality means for objects ([ADR-032](decisions/ADR-032-classes-and-instances-are-pointer-values.md)). |
| Weak spot: Lox values are `any` | Chosen for a small first version ([ADR-010](decisions/ADR-010-values-are-any.md)); the type switches in `eval` are the price. |

## Error handling

| Where | What to see |
|---|---|
| [`scanner.Error`](../scanner/scanner.go#L12), [`RuntimeError`](../eval/eval.go#L12), [`resolver.Error`](../resolver/error.go#L9) | A mistake in the user's program is a value with line and column, never a panic ([ADR-002](decisions/ADR-002-errors-as-values.md), [ADR-011](decisions/ADR-011-runtime-errors-as-values.md)). |
| [`scanTokens`](../scanner/scanner.go#L69), [`Resolve`](../resolver/resolver.go#L45) | All errors are collected with `errors.Join`, so the user sees every mistake at once. |
| [`execute` default case](../eval/interpreter.go#L160) | A panic is kept for one thing: a bug in the interpreter itself, an unknown node ([ADR-005](decisions/ADR-005-printing-and-unknown-nodes.md)). |
| [`executePrint`](../eval/interpreter.go#L62) | An I/O error is wrapped with `%w` so the caller can still inspect it ([ADR-018](decisions/ADR-018-output-through-an-injected-writer.md)). |
| [`returnSignal`](../eval/return.go#L4) | `return` travels in the error channel, the one non-error that does; the ADR names the cost and the way out ([ADR-024](decisions/ADR-024-return-is-a-signal-in-the-error-channel.md)). |

## Comments

| Where | What to see |
|---|---|
| The whole code base | Comments were removed wherever a name could say it instead (Comments as deodorant). What stays: a package comment per package, the contract of each public entry point (`Scan`, `Parse`, `Resolve`, `NewInterpreter`, `Interpret`, `Callable`), and about a dozen one-liners for things the code cannot show: a Go trap ([`NativeFunction`](../eval/callable.go#L14), [typed nil](../ast/stmt.go)), a hidden coupling ([`bind`](../eval/function.go#L44)), or why a limit exists ([`maxCallDepth`](../eval/interpreter.go#L22)). Design reasons live in the ADRs. |

## Single Responsibility Principle

| Where | What to see |
|---|---|
| The packages ([README](../README.md#how-it-is-built)) | One stage, one reason to change: a new keyword changes `token` and `scanner`, a new scope rule changes `resolver`. |
| [`Function`](../eval/function.go#L9) next to [`ast.FunctionStmt`](../ast/stmt.go#L37) | The syntax node stays data; what only exists at run time (the closure) lives in `eval`. |
| [`main`](../cmd/interpretator/main.go#L28) and [`run`](../cmd/interpretator/main.go#L32) | `main` only connects the real process; `run` is the program and can be tested. |

## Principle of Least Astonishment

| Where | What to see |
|---|---|
| [`executeBlock`](../eval/interpreter.go#L55) | The previous scope is restored with `defer`, so a runtime error inside a block does not leave the interpreter in the wrong scope. |
| [`Function.Call`](../eval/function.go#L23) | An initializer always gives back its instance, also when `init` is called directly ([ADR-034](decisions/ADR-034-initializers-always-give-back-the-instance.md)). |
| [`Instance.get`](../eval/instance.go#L18) | A misspelt property is an error, not a silent `nil`. |
| [Exit codes](../cmd/interpretator/main.go#L19) | Standard `sysexits` values, so a script calling the binary can tell a syntax error from a runtime failure. |

## YAGNI

| Where | What to see |
|---|---|
| [`NewNativeFunction`](../eval/callable.go#L19) | Natives get no `*Interpreter` because none needs one yet. |
| [ADR-001](decisions/ADR-001-tree-walking-interpreter.md) | A tree-walking interpreter, not a bytecode VM: the simplest design that runs every program. |
| [ADR-036](decisions/ADR-036-a-subclass-keeps-a-pointer-to-its-superclass.md) | No root `Object` class until something needs one. |
| "Not done on purpose" in the [journal](journal.md) | Each review lists what was left out and why, for example a shared error type with only two users. |

## DRY and Beck's four rules of simple design

| Where | What to see |
|---|---|
| [`leftAssociative`](../parser/parser.go#L450) with [`nodeBuilder`](../parser/parser.go#L440) | Six precedence rules share one loop (commits `97855d5`, `af72de7`). |
| [`undefinedProperty`](../eval/instance.go#L28), [`undefinedVariable`](../eval/environment.go#L48) | One place builds each error message. |
| [`singleCharacterTokens`](../scanner/scanner.go#L86) | Data in a table instead of ten switch cases (commit `807fa44`). |
| The refactoring commits in the [refactoring log](refactoring-log.md) | The rules in order: tests pass first, then reveal intent, then remove duplication, then fewest elements. |

## Modularity, cohesion and coupling

| Where | What to see |
|---|---|
| Package imports ([README](../README.md#how-it-is-built)) | Dependencies only point backwards along the pipeline; `ast` imports nothing from the later stages. |
| [`Resolve`](../resolver/resolver.go#L45) | The resolver returns a side table `map[ast.Expr]int` instead of writing into the tree, so `parser` and `resolver` stay independent ([ADR-029](decisions/ADR-029-the-resolver-is-its-own-pass.md)). |
| Weak spot: [`Function.bind`](../eval/function.go#L44) and [`resolveMethods`](../resolver/resolver.go#L197) | Both must build the same scope for `this`; a one-line comment on each points at the other ([ADR-033](decisions/ADR-033-this-is-a-scope-that-bind-and-the-resolver-both-build.md)). |

## Interfaces

| Where | What to see |
|---|---|
| [`Callable`](../eval/callable.go#L7) | Three methods, defined in the package that calls values, not next to the implementations ([ADR-023](decisions/ADR-023-callable-values.md)). |
| [`var _ Callable = (*Function)(nil)`](../eval/function.go#L54) | A compile-time check that each type still satisfies the interface. |
| [`run(args, stdin, stdout, stderr)`](../cmd/interpretator/main.go#L32), [`NewInterpreter(stdout, now)`](../eval/interpreter.go#L26) | Code depends on `io.Reader`, `io.Writer` and a clock function, so tests pass a buffer and a fixed time ([ADR-018](decisions/ADR-018-output-through-an-injected-writer.md), [ADR-026](decisions/ADR-026-injected-clock.md)). |

## Inheritance and composition

| Where | What to see |
|---|---|
| [`Function`](../eval/function.go#L9), [`NativeFunction`](../eval/callable.go#L14), [`Class`](../eval/class.go#L5) | Go has no inheritance: three unrelated types are callable because they satisfy one interface. |
| [`Environment`](../eval/environment.go#L9) | Scopes are composed: each holds a pointer to the one around it. |
| [`Class.findMethod`](../eval/class.go#L15) | Lox inheritance is built as delegation: a class asks its superclass when it does not have a method. |

## Encapsulation and information hiding

| Where | What to see |
|---|---|
| [`scanner.Scan`](../scanner/scanner.go#L36), [`resolver.Resolve`](../resolver/resolver.go#L45) | One exported function per stage; the walker type and its state are unexported. |
| [`Instance`](../eval/instance.go#L9) | Fields are reached through `get` and `set`, which own the lookup rules (fields before methods). |
| [`Interpreter`](../eval/interpreter.go#L13) | The current environment and the call depth are private state; callers see `Interpret`. |

## Refactoring workflow

The [refactoring log](refactoring-log.md) lists every refactoring with its smell,
its commits and the tests that protected it. The pattern is the same each time:
tests pin the behaviour, one smell is removed in one commit without changing what
any test asserts, and a mutation check shows the tests would have caught a mistake.
