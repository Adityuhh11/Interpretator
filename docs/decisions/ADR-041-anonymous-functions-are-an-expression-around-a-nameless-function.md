# ADR-041: an anonymous function is an expression that wraps a function declaration with no name

Date: 2026-12-02

Status: Accepted

## Context

Functions are values already (ADR-023, ADR-028): they can be stored, passed and
returned. But the only way to make one is a `fun name() {}` statement, so a function
that is passed once still needs a name and a statement of its own. Lists will bring
`map`, `filter` and `reduce`, which take a function as an argument, and they read badly
without a way to write the function where it is used. This is the challenge at the end
of chapter 10 of *Crafting Interpreters*.

## Decision

- **Syntax.** `fun (params) { body }` is an expression, at the level of a literal or a
  variable. `var double = fun (x) { return x * 2; };` and
  `apply(fun (x) { return x + 1; }, 3)` are both expressions.
- **Statement or expression.** `fun` starts a lambda exactly when the next token is
  `(`; that is checked with one token of look-ahead (`checkNext`), no backtracking.
  Everywhere else `fun` is still a declaration, so a statement that starts with `fun`
  and a name declares a function, and every existing error ("Expect function name.",
  "Expect expression." for `if (a) fun f() {}`) is unchanged. A statement that starts
  with a lambda is an expression statement: `fun (x) { return x; }(3);` calls it.
- **Syntax tree.** `ast.Lambda` holds the `fun` keyword and a `*ast.FunctionStmt` whose
  name is empty. The parser, the resolver and the evaluator already know how to read a
  function declaration, so a lambda reuses all of it: parameters, body, arity, the
  parameter limit of 255, closures.
- **Resolver.** `resolveFunction` runs with the same kind as a named function, so the
  same rules apply: a `return` is allowed inside, a duplicate parameter name is
  "Already a variable with this name in this scope.", `this` inside a lambda in a method
  refers to the instance (the lambda closes over the method's scope). A lambda declares no
  name in the enclosing scope. A lambda can recurse only through a variable that
  already holds it (`var f = fun (n) { ... f(n - 1) ... };`), which works because the
  variable is defined before the lambda is called.
- **Evaluator.** Evaluating a lambda makes a `Function` over the current environment,
  exactly what executing a function declaration does, and returns it instead of
  defining a name.
- **Printing.** `print fun () {};` prints `<fn>`; a named function still prints
  `<fn name>`. The tree printer shows `(lambda (a b) body...)`.

## Alternatives considered

- **A separate `Function` value for lambdas, or an `ast.Lambda` with its own params and
  body:** two code paths for the same thing. Rejected: a nameless `FunctionStmt` is the
  smaller change, and the one place that cares about the name (`String`) tests for
  empty.
- **Arrow syntax (`x => x * 2`):** shorter, but new tokens and a second grammar for
  parameters. Rejected: the book's `fun` keyword needs no new token and the Lox
  programs stay readable by someone who knows named functions.
- **Desugar the lambda in the parser into a generated name and a declaration:** the
  parser would have to invent a variable and put a statement before the expression
  that uses it, which is wrong inside an expression like `a and fun () {}`.
- **Let the statement parser try a declaration, and on failure an expression:**
  backtracking turns two clear error messages into one vague one. One token of
  look-ahead is enough.
- **Treat `fun` followed by an identifier as the declaration and everything else as a
  lambda:** `fun` and `fun 1() {}` would then become "Expect '(' after 'fun'.", changing
  tests that pin "Expect function name.". Testing for `(` instead leaves them alone.

## Consequences

- The tree has one new node and the three stages one new case each; the resolver's
  table of function kinds does not grow.
- A named function and a lambda are the same runtime type, so `==` is identity for both
  and both are called, passed and returned the same way.
- Error messages for a lambda carry line and column like every other construct.
- A statement that starts with `fun` and is not a declaration needs its `;`:
  `fun () {};` is accepted, `fun () {}` at the end of input is "Expect ';' after
  expression.".

## Concept

SE_03 — anonymous functions (lambdas) as expressions; first-class and higher-order
functions; closures capture variables, not values; lexical scope; what a language
implementation does to add syntax: scanning needs nothing (the keyword exists), the
parser needs one production and one token of look-ahead, the resolver one case, the
evaluator one case.
SE_08 — reuse by wrapping instead of a second implementation (Beck's rule 3).
SE_10 — the look-ahead rule was chosen so that no existing test had to change.
