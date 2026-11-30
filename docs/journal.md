# Journal

## 2026-10-27 · [decision] Token type is a string, not int + iota
- Choice: `type Type string` with constants like `Plus Type = "PLUS"`.
- Why: fewer elements. No `String()` lookup table, and failing tests print
  readable names. Cost: a string comparison instead of an int comparison.
- Concept: SE_08 — Beck's rule 4, fewest elements.

## 2026-10-27 · [bug] Mistakes found while getting 4.3–4.5 green
- Initial `start` and `line` values swapped (start must be 0, line must be 1).
- Loop condition inverted: `for isAtEnd()` instead of `for !isAtEnd()`.
- `scanTokens` called itself instead of `scanToken`.
- Single-character tokens passed their text as Literal instead of `nil`.
- `')'` produced `LeftParen`.
- `Error()` had line and column swapped.
- `append` result discarded in `reportError`.
- `match` read `source[current]` before checking the end of input.
- A `byte` switch compared with a string (`case "!="`).
- Protected by: TestScanEmptySource, TestScanSingleCharacterTokens,
  TestScanUnexpectedCharacter, TestErrorString, TestScanOperators.
- Concept: SE_10 — each bug has a test that fails for exactly that reason.

## 2026-10-27 · [test] TestScanWhitespace cases
- Added: tab between tokens, CRLF counted as one line break, empty line in the
  middle, leading spaces on line 2, whitespace-only source.
- Expected positions were worked out by hand before running.
- Concept: SE_10 — atomic table-driven tests named by behaviour.

## 2026-10-27 · [learned] Operators, peek, and line bookkeeping
- A `byte` holds one character. Two-character operators are handled by
  switching on the first character and calling `match('=')`.
- Comments use `peek` so the newline is not consumed and the line counter still
  updates.
- `lineStart = current + 1` in `scanString` because `peek` has not consumed the
  `\n`. In the `'\n'` case `advance` already did, so `lineStart = current`.
- `""` has Literal `""`, not `nil`: an empty string is a real value, `nil`
  means "no literal".

## 2026-10-27 · [session] Chapter 4, exercises 4.3–4.7
- Done: scanner skeleton, single-character tokens, operators, whitespace and
  comments, strings. Commit: 745dcee.
- Coverage: scanner 100.0%, token 100.0%. `go vet`, `golangci-lint` (0 issues)
  and `go test -race` pass.
- Known gap: no test for an unterminated string spanning lines (`"a\nb`,
  expected error at 1:1 and EOF at 2:2).
- Known smell for review: the newline bookkeeping (`line++` plus `lineStart`)
  appears in both `scanToken` and `scanString` (Duplicate Code).
- Next: 4.8 numbers.

## 2026-11-03 · [bug] Mistakes found while getting 4.8 green
- `peekNext` guarded with `isAtEnd()`, which only checks `current`. For the
  source `"1"` that reads `source[current+1]` out of range and panics. The fix is
  to compare `current+1` with `len(source)`.
- `isDigit` used the magic numbers 48 and 57 instead of `'0'` and `'9'`.
- `scanNumber` called `peek()` as a function instead of the method `s.peek()`,
  and never consumed the digits.
- The `ParseFloat` error must be checked: 400 nines is valid digits but overflows
  `float64`.
- Protected by: TestScanNumbers (the 400-nines case). The `peekNext` panic has
  no test yet: a source ending in a single digit would expose it; the fuzz test
  in 4.12 should cover it.
- Concept: SE_10 — a boundary bug that example tests miss and a fuzz test finds.

## 2026-11-03 · [learned] Numbers: lexeme vs literal and two-character lookahead
- The lexeme is the exact text (`"007"`), the literal is the parsed value
  (`float64` 7). Both are kept: the lexeme for messages, the literal for
  evaluation.
- A `.` joins a number only when a digit follows it: `peek() == '.'` and
  `isDigit(peekNext())`. So `12.` is NUMBER then DOT and `.5` is DOT then NUMBER.
- No sign in the scanner: `-3` is MINUS then NUMBER, and the parser negates.
- Concept: SE_03 — lexical grammar, where the scanner's job ends and the
  parser's begins.

## 2026-11-03 · [session] Chapter 4, exercise 4.8
- Done: number literals. Commit: 59b5fc5, merged by PR #2 (2cd9e72).
- Coverage: scanner 100.0%, token 100.0%. `go test -race`, `go vet` and
  `golangci-lint` (0 issues) pass.
- Next: 4.9 identifiers and keywords. Open decision: keyword table in package
  `token` behind `LookupIdentifier` (proposed; becomes an ADR once decided).

## 2026-11-03 · [bug] Local variable shadowed the token package
- In `scanIdentifier`, `token := s.source[...]` hid the imported package `token`,
  so `token.LookupIdentifier` failed with "type string has no field or method".
  Renamed the variable to `text`.
- Missing `super` in the keywords map: 15 entries instead of 16.
- Protected by: TestLookupIdentifier (one case per keyword found it).
- Concept: SE_10 — a table with one case per entry catches a missing entry.

## 2026-11-03 · [learned] Identifiers, keywords and maximal munch
- Read the whole word first, then look it up. `orchid` is one identifier, not
  `or` plus `chid`.
- `value, found := m[key]` separates a missing key from a stored zero value.
- The keyword map is unexported in `token`; callers use `LookupIdentifier`.
- Concept: SE_03 — reserved words vs identifiers, lexical grammar.
  SE_08 — cohesion: token types and their spellings live together.

## 2026-11-03 · [session] Chapter 4, exercise 4.9
- Done: identifiers and keywords. Commit: 3b4c1f9.
- Coverage: scanner 100.0%, token 100.0%. `go test -race`, `go vet` and
  `golangci-lint` (0 issues) pass.
- Known smell for review: `isAlpha` and `isAlphaNumeric` use
  `if ... { return true }; return false` (Simplify Conditional Expression).
- Next: 4.10 multiple errors, 4.11 main, 4.12 fuzz.

## 2026-11-03 · [test] Multiple collected errors (4.10)
- `TestScanMultipleErrors`, 7 cases: two errors on one line, errors on separate
  lines, an error between valid tokens, an error on line 2, an unknown character
  before an unterminated string, an unterminated multi-line string (error at
  1:1, EOF at 2:2), and an invalid number followed by another error.
- Closed the gap noted in the 4.7 session entry.
- Checked the tests by breaking the scanner on purpose: keeping only the last
  error fails 4 cases, stopping after the first error fails 5. Both reverted.
- Commit: 87ebbfd.
- Concept: SE_10 — a green test proves little until it has been seen to fail.

## 2026-11-03 · [test] Fuzz test for Scan (4.12)
- `FuzzScan` runs with 11 seeds (trailing dot, unterminated string, CRLF, ...)
  and checks that `Scan` never panics and the last token is always EOF.
- 20 s of fuzzing (about 4 million inputs) found nothing.
- Re-introducing the old `peekNext` bounds check makes the seed `"12."` panic.
- Commit: 62ee327.
- Concept: SE_10 — fuzzing finds boundary bugs that example tests miss.

## 2026-11-03 · [decision] run takes its I/O as parameters (4.11)
- `run(args, stdin, stdout, stderr) int` is the whole program; `main` only
  passes `os.Args[1:]`, `os.Stdin`, `os.Stdout`, `os.Stderr` to `os.Exit`.
- Tests use a `strings.Reader` as a fake stdin and `bytes.Buffer` spies for
  stdout and stderr. The file case uses a real file in `t.TempDir()`.
- Exit codes: 64 usage, 65 source errors (no tokens printed), 66 unreadable
  file, 0 success. A missing file is neither a usage error nor bad source.
- Alternative not taken: a REPL loop (YAGNI for now).
- Commits: the feat commit for `cmd/interpretator`, plus a lint config change
  allowing unchecked `fmt.Fprintln`.
- Concept: SE_10 — testability through dependency injection. SE_08 — `main`
  stays trivial, `readSource` keeps `run` at one level of abstraction.

## 2026-11-03 · [session] Chapter 4, exercises 4.10–4.12
- Done: multiple-error tests (87ebbfd), fuzz test (62ee327), command line.
- Coverage: cmd/interpretator 95.2%, scanner 100.0%, token 100.0%. `go test
  -race`, `go vet` and `golangci-lint` (0 issues) pass.
- Chapter 4 exercises are complete. Open: simplify `isAlpha` and
  `isAlphaNumeric` (refactor commit), then the PR.

## 2026-11-03 · [refactor] Simplify isAlpha and isAlphaNumeric
- Smell: Complicated boolean returns (`if cond { return true }; return false`)
  → Refactoring: Simplify Conditional Expression (return the condition).
- Commits: 3b4c1f9 (before) → e82df90 (after)
- Why: Beck's rule 4, fewest elements; the function now states the rule only.
- Protected by: TestScanIdentifiers, TestScanNumbers.
- Concept: SE_08 — small step, tests green before and after, no behaviour change.

## 2026-11-03 · [test] Review comment: duplicate case in TestScanOperators
- Review of PR #3 by a human reviewer: the case "'<' as the last character"
  uses the same source and expected tokens as "given '<', returns LESS", so it
  adds nothing. Options offered: delete it, or rename the other so its name
  covers the end-of-input case.
- Change: deleted the duplicate and renamed the remaining case to "given '<' as
  the last character, returns LESS without reading past the end". Commit: b5a4954.
- Checked: removing the end-of-input check in match still fails the test.
- Concept: SE_10 — redundant tests fail for the same reason and add upkeep, not
  protection; the mutation check shows nothing was lost.

## 2026-11-06 · [decision] AST shape and printer (chapter 5)
- ADR-004: `ast.Expr` is an interface with an unexported method; nodes are
  pointer structs with exported fields; operations are type switches, not a
  Visitor; `Literal.Value` is `any`.
- ADR-005: `ast.Print` is a pure function used by parser tests; an unknown node
  panics because it can only be a bug in our code.
- Concept: SE_03 — expression problem, errors as language design.
  SE_08 — YAGNI, fewest elements.

## 2026-11-09 · [bug] Recursion missing in PrintRPN
- First version passed the child nodes (`node.Left`) to `%s` instead of
  `PrintRPN(node.Left)`, so the output was raw structs (`&{...}`). The second
  version also wrapped the operator's `Lexeme`, a plain string, in `PrintRPN`,
  which does not compile because it only takes an `Expr`.
- Rule: only children that are nodes go through the recursive call.
- Protected by: TestPrintRPN (5 of 7 cases failed on the first version).
- Concept: SE_10 — table cases with nested trees expose a missing recursion.

## 2026-11-09 · [learned] A second operation over the same tree (5.5)
- `PrintRPN` was added in its own file without touching any node or `Print`.
  A new node type would need a case in both functions and the compiler would not
  warn: the cost side of ADR-004.
- A unary minus prints like a binary one in this RPN (`-5` vs `1 - 5`), so no
  test covers it. A known ceiling of the simple format.
- Known smell for review: `Print` and `PrintRPN` repeat the same switch shape
  over the four node types.
- Commit: d05f05f.
- Concept: SE_03 — the expression problem from the "new operation" side.

## 2026-11-09 · [session] Chapter 5, exercises 5.1–5.5
- Done: AST nodes, `Print`, `PrintRPN`. Commits: 2744f84, d05f05f. ADR-004, ADR-005.
- Coverage: ast 100.0%, scanner 100.0%, token 100.0%, cmd/interpretator 95.2%.
  `go test -race`, `go vet` and `golangci-lint` (0 issues) pass.
- Open: quiz on challenges 1 and 2, then the PR for `feat/ast`.

## 2026-11-10 · [decision] Parser design (chapter 6)
- ADR-006: recursive descent, one method per grammar rule, precedence by call
  depth, a loop for left-associative levels and recursion for unary.
- ADR-007: grammar methods return `(ast.Expr, error)`; `*parser.Error` carries
  the token; first error only, no `synchronize` yet.
- ADR-008: `Parse` rejects tokens left after the expression. An empty program is
  now a syntax error with exit 65 (`ea85897`), until chapter 8 adds statements.
- ADR-009: parser tests use the real scanner as fixture, no test double.
- Concept: SE_03 — grammar, precedence, errors as language design.
  SE_10 — sociable tests. SE_08 — YAGNI for `synchronize`.

## 2026-11-10 · [bug] Parser helpers: advance/consume loop and match ignoring its types
- The first `advance` called `consume`, and `consume` calls `advance`, so any
  parse of `(` overflowed the stack. `advance` only has to move the cursor.
- The first `match` asked `check` about the current token's own type instead of
  each type passed in, so it consumed any token. It must loop over its `types`.
- The first `advance` also returned the token after the cursor moved, not the one
  just consumed; `previous()` is the consumed one.
- The first `Error()` copied `scanner.Error`'s format and printed the whole
  token with `%s`; it must print the lexeme, and say "at end" for EOF, whose
  lexeme is empty.
- All four were caught by the tests before the first commit. No commit.
- Protected by: TestParseLiterals, TestParseGrouping, TestParseSyntaxErrors,
  TestErrorMessage.
- Concept: SE_10 — a table that includes the end-of-input and error cases fails
  loudly (a stack overflow here), instead of passing by accident.

## 2026-11-10 · [bug] Reference parser ignored tokens after the expression
- The book's `parse()` returns the first expression and never looks at the
  rest, so `1 2` parsed as `1`. The test `TestParseTrailingTokens` was written
  first and failed with `Parse("1 2") = &{1}`; the EOF check in `Parse` fixed it.
- Commit: a662f68. See ADR-008.
- Concept: SE_03 — the implementation must accept exactly the grammar's language.

## 2026-11-10 · [learned] Left recursion, the typed nil, and match as a side effect
- `term → term "+" factor` is left-recursive; a recursive descent function
  calling itself first never stops. The standard fix is a loop that nests to the
  left, so `1 - 2 - 3` is `(1 - 2) - 3`. `unary` can recurse directly because its
  recursion is on the right.
- A nil `*Error` stored in an `error` return is not `nil`. The grammar methods
  declare `error` as the return type and write `return nil` on success.
- `primary` uses a tagless `switch` of `p.match(...)` cases. `match` consumes the
  token as a side effect and only the first true case runs, so a token is never
  consumed twice.
- Concept: SE_03 — grammars and parsing. SE_08 — command-query separation is
  broken on purpose in `match` because every caller wants both.

## 2026-11-10 · [refactor] Extract leftAssociative from the four binary rules
- Smell: Duplicate Code (`equality`, `comparison`, `term`, `factor` were the same
  12 lines) → Refactoring: Parameterize Function (one Extract Function, then the
  other three rules call it).
- Commits: a662f68 (before) → 97855d5 (after). `parser.go` went from 212 to 181
  lines. Each rule is now one line, for example
  `p.leftAssociative(p.term, token.Minus, token.Plus)`.
- Why: Beck's rule 3, no duplication. A fifth binary level in a later chapter
  would have been another copy.
- Protected by: TestParseTerm, TestParseComparison, TestParseEquality,
  TestParseFactor, TestParsePrecedence, TestParseAssociativity, the missing-operand
  error cases, FuzzParse.
- Concept: SE_08 — one smell, one change, tests green before and after, no
  behaviour change. `p.comparison` is passed as a method value, a function that
  carries its receiver.

## 2026-11-10 · [refactor] One case type for the parser tests
- Smell: Duplicate Code (`treeCase` and `errorCase` had identical fields) →
  Refactoring: merge into one `parseCase`; the two assert helpers say what `want`
  means.
- Commits: 97855d5 (before) → 3f2f4d0 (after). Tidy-ups in `2e8d646`
  (`p.current++`, leading blank line in `peek`, local variable `p` in `Parse`).
- Protected by: the whole parser test suite, which only changed its type name.
- Concept: SE_08 — duplication in tests is still duplication.

## 2026-11-10 · [test] Fuzz test and positions after the first line
- `FuzzParse` (f067701) scans arbitrary text and parses the result, including the
  tokens that come back together with scan errors. It asserts no panic and that
  the result is exactly one of a printable tree or a `*parser.Error`. A 25-second
  run did about 7.6 million executions without a failure.
- `TestParseErrorPositions` (f8ad632) was added after review: every earlier error
  case was on line 1, so a wrong line number could not be caught. It passed
  immediately; the gap was in the tests, not the parser.
- Concept: SE_10 — a fuzz test checks a property, not an example; coverage can
  not show that a test is missing an input class.

## 2026-11-10 · [session] Chapter 6, exercises 6.1–6.11
- Done: `parser.Error`, the Parser helpers, the grammar from `primary` to
  `equality`, `Parse` with the EOF check, `run` printing the tree, the fuzz test,
  and the review refactors. Commits: a662f68, ea85897, f067701, 97855d5,
  3f2f4d0, f8ad632, 2e8d646. ADR-006 to ADR-009.
- Coverage: ast 100.0%, scanner 100.0%, token 100.0%, parser 98.3%,
  cmd/interpretator 95.8%. `go test -race`, `go vet` and `golangci-lint`
  (0 issues) pass. The one uncovered parser statement is the unreachable EOF
  guard in `advance`; it is kept for `synchronize` in chapter 8.
- Open: PR for `feat/parser`; quiz on challenges 1 and 2 (comma operator,
  ternary) and the design note; stretch challenge 3 (missing left operand).
  Next: chapter 7, evaluating expressions.

## 2026-11-12 · [decision] Evaluator design (chapter 7)
- ADR-010: a Lox value is an `any` holding float64, string, bool or nil.
- ADR-011: runtime errors are returned as `*eval.RuntimeError`; `Evaluate` and
  `Stringify` are pure functions, no `Interpreter` struct until chapter 8.
- ADR-012: strict dynamic typing: Ruby truthiness, no coercion, ordering on
  numbers only, equality as `==` on `any`.
- ADR-013: numbers are always finite (division by zero and overflow are runtime
  errors) and print without an exponent.
- Concept: SE_03 — dynamic typing and errors as language design.

## 2026-11-12 · [bug] RuntimeError message and isTruthy while getting 7.1 and 7.3 green
- `Error()` formatted `at'%s'` with no space before the quote. Caught by
  `TestRuntimeErrorMessage`, whose second case failed on exactly that character.
- First `isTruthy` used `case false:` in a type switch. A type switch lists
  types, not values: the case is `case bool:` and it returns the value itself.
  It also ended with `return false`, so every value was falsey.
- Protected by: TestRuntimeErrorMessage, TestEvaluateUnaryNot.
- Concept: SE_10 — each bug has a test that fails for exactly that reason.

## 2026-11-12 · [bug] Division was guarded, overflow was not
- The first version of the number rules claimed that no `Inf` or `NaN` could
  exist because division by zero is an error. `1` followed by 200 zeros,
  multiplied by itself, evaluated to `+Inf` with no error, and two such products
  subtracted gave `NaN`.
- Fix (`a312c0f`): `finiteNumber` turns an infinite result of `+ - * /` into
  "Number overflow." at the operator. The scanner already rejects literals that
  are too big, so arithmetic was the only way in. Failing tests were written
  first (`TestEvaluateOverflowIsARuntimeError`).
- Found by trying to break the claim, not by a failing test: no test existed
  because the claim was only in a comment. ADR-013 records it.
- Concept: SE_10 — a property you state needs a test that tries to break it;
  `FuzzEvaluate` now asserts that every number is finite.

## 2026-11-12 · [learned] Go details behind the evaluator
- `value.(float64)` panics on a wrong type; `number, isNumber := value.(float64)`
  returns a bool instead. `case nil` in a type switch matches the nil interface.
- `==` on two `any` values compares the dynamic types first, then the values.
  That is Lox's equality rule, so no helper is needed. It panics when both hold
  an uncomparable type (slice, map, func), which Lox values never are.
- Float division by zero does not panic in Go: `+Inf` for `1/0`, `NaN` for
  `0/0`. Integer division does panic. `-0.0 == 0` is true.
- `fmt` prints `1234567.0` as `1.234567e+06`. `strconv.FormatFloat(n, 'f', -1,
  64)` gives plain digits, and never adds the `.0` that the book's Java trims.
- A function that returns `(any, error)` has two different nils: `(nil, nil)` is
  the Lox value nil, `(nil, err)` is a failure.
- Concept: SE_03 — dynamic typing implemented on top of a statically typed host.

## 2026-11-12 · [test] Coverage showed an untested left operand; error positions
- Coverage of `eval` fell to 97.6% after `-` and `*`. The uncovered line was the
  early return after evaluating the left operand: no test made the left operand
  fail, so "left is evaluated first" was claimed but not proven. Two cases were
  added (`-"a" - 1`, `-"a" - -"b"`).
- `TestEvaluateRuntimeErrorsAcrossOperators` (`401386a`) covers errors on lines
  after the first, nested errors, the left error winning, and each ordering
  operator's own lexeme and column. Expected texts were counted by hand from the
  spec before running.
- `FuzzEvaluate` (`828bae8`) scans, parses and evaluates arbitrary text. It
  asserts no panic, exactly one of a Lox value or a `*eval.RuntimeError`, finite
  numbers, and that `Stringify` accepts the value. 4.4 million executions, no
  failure.
- Concept: SE_10 — coverage as a smell detector; a fuzz test checks a property,
  not an example.

## 2026-11-13 · [refactor] Extract Function in evaluateBinary
- Smells: Long Function (about 95 lines) and Duplicate Code (the "both operands
  are numbers" block six times, plus an inner `switch` whose `default` could
  never run).
- Refactorings: Extract Function and Parameterize Function. `arithmetic` and
  `divide` (`7d6e1d5`), `compare` (`5a3564b`), `add` (`061fe50`). The operator is
  passed in as a function value, so the inner switch and its dead panic are gone.
  `evaluateBinary` is now a 54-line dispatch.
- Protected by: all the binary operator tests, `TestEvaluateBinaryErrors`,
  `TestEvaluateRuntimeErrorsAcrossOperators`, `FuzzEvaluate`. Coverage went from
  98.6% to 100.0%.
- Concept: SE_08 — one smell, one change, tests green before and after. SE_03 —
  higher-order functions: a function passed as an argument replaces a switch.

## 2026-11-13 · [refactor] One shared error message in the eval tests
- Smell: Duplicate Code. `"Operands must be numbers."` was declared in four
  tests. Refactoring: one package-level constant. Commit: `096ad8b`.
- Protected by: the whole eval test suite, unchanged.
- Concept: SE_08 — duplication in tests is still duplication.

## 2026-11-13 · [session] Chapter 7, exercises 7.1–7.12 and review
- Done: `RuntimeError`, `Evaluate` for literals, grouping, unary, arithmetic,
  `+`, ordering and equality, the overflow guard, `Stringify`, `run` printing the
  value with exit code 70, the error-position table, `FuzzEvaluate`, and the
  review refactors. Commits: 2082e6a, 2240f0d, 2c0e9b0, 9610b6e, 35e8a4f,
  937c05b, 53b2d16, bb0e60d, a312c0f, c65b872, 95e86f4, 401386a, 828bae8,
  7d6e1d5, 5a3564b, 061fe50, 096ad8b. ADR-010 to ADR-013.
- Coverage: ast 100.0%, scanner 100.0%, token 100.0%, eval 100.0%, parser 98.3%,
  cmd/interpretator 96.4%. `go test -race`, `go vet` and `golangci-lint`
  (0 issues) pass.
- Known limits: about 500,000 nested parentheses overflow the Go stack
  (100,000 works), because parser and evaluator recurse; `0 * -1` prints `-0`.
- Open: quiz on the typing design note, challenge 3 and `any`; stretch challenges
  1 and 2. Next: chapter 8, statements and state (`Interpreter` struct,
  `Environment`, an injected `io.Writer`).

## 2026-11-13 · [decision] Statements, scopes, variables and error recovery (ch 8)
- ADR-014: `ast.Stmt` is a second interface; nodes end in `Stmt` because a Go
  package cannot hold both a function `Print` and a type `Print`.
- ADR-015: scopes are a chain of `Environment` (`enclosing` pointer). The
  `Interpreter` holds the current one as a mutable field, swapped in
  `executeBlock` and restored with `defer` (the book's design). Passing the
  environment as a parameter is the named alternative.
- ADR-016: `var a;` is `nil`, redeclaring is allowed, assigning never creates a
  variable, an assignment is an expression.
- ADR-017: panic-mode recovery in `declaration()`; `Parse` returns all errors
  joined. Supersedes the "one error" part of ADR-007 and all of ADR-008.
- ADR-018: `print` writes to an injected `io.Writer`; a failed write is wrapped
  with `%w`.
- Concept: SE_03 — lexical scope, shadowing, statements versus expressions,
  errors as language design.

## 2026-11-13 · [refactor] Evaluate becomes a method of Interpreter
- Smell: none yet; the change was forced. `Evaluate` needs the environment, so it
  moved from a function onto `Interpreter` (Move Function). `evaluateUnary` and
  `evaluateBinary` followed.
- Commit: `f02ff10`, with no change to behaviour. The eval tests changed only at
  the call site, through one helper.
- Protected by: all existing eval tests, `FuzzEvaluate`.
- Concept: SE_08 — the refactoring that ADR-011 announced, done as its own commit.

## 2026-11-13 · [refactor] Duplicate Code and Long Function after chapter 8
- Smell: Duplicate Code. `printStatement` and `expressionStatement` repeated
  "parse an expression, then consume `;`". Refactoring: Extract Function
  `expressionThenSemicolon`, the error message passed in. Commit: `571f6ed`.
- Smell: Long Function. `execute` grew to about 45 lines with the `print` and
  `var` bodies inline. Refactoring: Extract Function `executePrint` and
  `executeVar`. Commit: `2cf3f72`.
- Protected by: `TestParsePrintStatement`, `TestParseStatementErrors`,
  `TestInterpretPrint`, `TestInterpretVariables`, `TestInterpretReportsWriteFailure`.
- Not done: `parenthesize` receives a name that already contains an operand in
  the `Assign` and `VarStmt` cases (`"= a"`, `"var a"`). It works but hides what
  the argument means; left until a third such case shows the right shape.
- Concept: SE_08 — one smell, one change, tests green before and after.

## 2026-11-13 · [test] Scope, recovery, end-to-end and fuzz tests
- `TestInterpretRestoresTheScopeAfterAFailure` runs two programs on one
  `Interpreter`. Removing the `defer` in `executeBlock` made it fail, which shows
  the test protects the behaviour.
- `TestInterpretBlocks` has the book's three-level shadowing program and the
  `var a = a + 1;` case in an inner block.
- `TestParseReportsEveryError` checks several errors in one source, resumption at
  a statement keyword, and per-statement recovery inside a block.
  `TestParseReportsTheKnownFollowUpErrorOfPanicMode` records the follow-up error
  for `{ print 1 }` as current behaviour.
- `TestEndToEnd` builds the real binary and runs five programs from
  `cmd/interpretator/testdata/*.src` against golden output (`9e550dd`); it is
  skipped with `-short`.
- `FuzzInterpret` runs scanner, parser and interpreter on arbitrary text; 1.3
  million executions without a failure (`054c566`). It relies on the language
  having no loops; revisit in chapter 9.
- Test doubles: `bytes.Buffer` (fake that records output), `io.Discard` (dummy),
  `failingWriter` (stub that always errors).
- Concept: SE_10 — test pyramid (unit, integration, end-to-end, fuzz); a test is
  checked by breaking the code it protects.

## 2026-11-13 · [learned] Go details met in chapter 8
- An interface holding a typed nil pointer is not `nil`; `VarStmt.Initializer`
  and every `return nil, err` rely on returning the literal nil interface.
- A comma-ok map lookup (`value, defined := m[k]`) separates "stored nil" from
  "absent", which `var a;` needs.
- `defer` runs on every exit path, including an error return in the middle of a
  loop; the scope restore in `executeBlock` depends on it.
- A `[]Stmt` cannot be passed where `...Expr` is expected; slices of interfaces
  are not interchangeable, so `PrintStatement` builds its own `[]string`.
- `errors.Join` returns an error whose `errors.As` and `errors.Is` look through
  all joined errors; `errors.AsType` is the generic form.
- A panic-mode parser can report a follow-up error when the error token is the
  one that closes a construct (`}`); it is a known limit, not a bug in the loop.

## 2026-11-13 · [session] Chapter 8, exercises 8.1–8.16, review and refactors
- Done: statements (`print`, expression, `var`, block), `Variable` and `Assign`,
  `Environment` chain, `Interpreter` with injected `stdout`, assignment, block
  scope, error recovery, end-to-end test, pipeline fuzz test, review refactors.
- Commits: 1aaa3ff, 4cbd744, 973da5e, 0edd8b8, 320f4a2, c94d60d, f02ff10,
  c27c800, 23146bd, 804b673, a14a4c4, 945563f, 7b483bc, c6ae8dc, 9e550dd,
  054c566, 571f6ed, 2cf3f72, df5c812. ADR-014 to ADR-018.
- Coverage: ast 100.0%, scanner 100.0%, token 100.0%, eval 100.0%, parser
  100.0%, cmd/interpretator 96.2%. `go test -race`, `go vet` and
  `golangci-lint` (0 issues) pass.
- Behaviour changes: a program needs `;` and `print` to show a value; empty
  source is valid; all syntax errors are reported.
- Known limits: recursion depth in parser and evaluator is unchanged and was not
  re-measured for nested blocks; `{ print 1 }` reports a follow-up error.
- Open: quiz (challenge 3 shadowing, implicit declaration design note, lexical
  versus dynamic scope); stretch challenge 2 (error on uninitialized access);
  Mutable Data refactor of `Interpreter.environment`. Next: chapter 9, control
  flow (`if`, `while`, `for`), which also needs a step limit in the fuzz test.

## 2026-11-26 · [decision] Control flow: and/or node, for desugaring, else, fuzz (D32–D37)
- `and`/`or` are their own `*ast.Logical` node and return an operand, not a bool:
  ADR-019 (D33). `for` is desugared in the parser into blocks and a `while`, no
  `ForStmt`: ADR-020 (D32). A dangling `else` binds to the nearest `if`, and the
  grammar stays ambiguous on paper: ADR-021 (D34). The interpreter fuzz target
  skips programs with a loop: ADR-022 (D36), refined from "drop Interpret" to
  "skip only the programs that can loop".
- D35, no ADR: the `or`/`and` loops were written out first (`20ab13a`) and
  refactored after the review (`af72de7`), as in chapter 6.
- D37: `break` (challenge 3) stays a stretch task; it is the rehearsal for
  `return` in chapter 10.
- Small choice: the `while` error is "Expect ')' after while condition." for
  symmetry with `if`; the book says "after condition.".
- Concept: SE_03 — short-circuit evaluation, syntactic sugar, grammar ambiguity,
  Turing-completeness. SE_08 — fewest elements. SE_10 — tests that must finish.

## 2026-11-26 · [refactor] Parameterize Function in `leftAssociative`
- Smell: Duplicate Code. `or()` and `and()` repeated the 13-line loop of
  `leftAssociative`, differing only in operator, operand rule and the node built.
- Refactoring: Parameterize Function. `leftAssociative` takes a `nodeBuilder`;
  `binary` and `logical` are the two builders. All six precedence rules are now
  one-liners.
- Commits: 5b605c8 (before) → af72de7 (after). Net 12 lines fewer.
- Why: a rule for a precedence level should only say which operators, which
  operand rule and which node.
- Protected by: `TestParseLogical`, `TestParseLogicalPrecedence`,
  `TestParseLogicalAssociativity`, `TestParseAssociativity`,
  `TestParsePrecedence`. No test was changed.
- Concept: SE_08 — small step, tests green before and after.

## 2026-11-26 · [bug] The golden files were never committed
- `.gitignore` had `*.out`, which also matched `cmd/interpretator/testdata/*.out`.
  The five golden files existed only in the working tree, so `TestEndToEnd` failed
  on a clean checkout with "reading golden file: ... cannot find the file".
  Running the suite in a clean `git worktree` of `HEAD` showed it.
- Fix `50ab21c`: `!**/testdata/*.out` in `.gitignore` and the five files
  committed. The repository has no CI workflow, so nothing had caught it.
- Concept: SE_10 — a test that passes only with files one machine has; check
  from a clean checkout. Open: add a CI workflow that runs `go test -race ./...`.

## 2026-11-26 · [test] Control flow tests
- Parser tests compare printed trees, with the real scanner (D15). A `for` is
  compared as its desugared text, so the tests show the rewrite.
- Every loop in the interpreter tests is a program that ends. Skipped branches
  and skipped operands are probed with an assignment or a runtime error that
  would show if they ran.
- Mutation check for `for` (`desugarFor`): increment before the body, a missing
  condition becoming `false`, and the initializer after the loop each made both
  the parser and the eval tests fail.
- `TestInterpretRestoresTheScopeAfterAFailure` now has a twin for a `while` body
  and for a `for`: the same `Interpreter` runs a failing program and then a
  reading one.
- End to end: `control_flow`, `fibonacci` (the book's program), `loop_error` and
  `control_flow_errors`, with output worked out by hand before the first run
  (`59adbef`).
- Fuzz: `FuzzInterpret` skips `while` and `for`; `FuzzParse` has seeds for every
  new construct. Two 25-second runs: about 1.2 million and 1.3 million
  executions, no failure.
- Test doubles: `bytes.Buffer` (fake that records), `io.Discard` (dummy),
  `failingWriter` (stub); no new ones.
- Wrong expectation found while writing: a loop `for (i = 1; i < 4; ...)` prints
  1, 2 and 3, and the `print i` after it prints 4, so the output is four lines,
  not five.
- Concept: SE_10 — a test is checked by breaking the code it protects; a test
  that can run forever cannot be a unit test.

## 2026-11-26 · [learned] Review findings and Go details (chapter 9)
- Measured: three million nested `(` or `if(1)` end the process with
  `fatal error: stack overflow` (exit 2). It is not a `*parser.Error` and cannot
  be recovered. It was already true for parentheses, which chapter 8 had not
  measured; `if` is one more recursive path. A depth limit that returns an error
  would fix it; not done.
- `ast.PrintRPN` has cases for `Literal`, `Grouping`, `Binary` and `Unary` only.
  It panics on `Variable` and `Assign` (since chapter 8) and now `Logical`. Only
  tests call it. The unexported method on `Expr` stops other packages from adding
  nodes, but the compiler cannot tell that a type switch misses a case, so the
  default panic (ADR-005) is the only net. This is the expression problem of
  ADR-004 showing up in practice.
- `forInitializer` and `optionalExpression` return `nil, nil` for an omitted
  clause. The contract is in their comments; a nil interface means "left out".
- The loop condition is evaluated inside a Go `for {}` and not in its header,
  because evaluating can fail and the error must leave the loop.
- `var elseBranch ast.Stmt` stays a nil interface until an `else` is parsed; the
  printer and the interpreter test it with `== nil`.
- Between `df83798` and `17bb5d8` a parsed `if` panicked in the interpreter
  (`unknown statement *ast.IfStmt`), and between `415d6c5` and `34b1725` a
  parsed `while` did. Tests and build were green at each commit because nothing
  ran those programs yet.

## 2026-11-26 · [session] Chapter 9, exercises 9.1–9.12, review and refactor
- Done: `and`/`or` with short-circuiting, `if`/`else`, `while`, `for` by
  desugaring, tests at all layers, review, one refactor, ADR-019 to ADR-022.
- Commits: 946daab, eb99c55, 50ab21c, 20ab13a, d3f850b, df83798, 17bb5d8,
  415d6c5, 34b1725, a8aec56, 613f9dd, 59adbef, 5b605c8, af72de7 (refactor),
  d787ba6 (ADRs).
- Coverage: ast 100.0%, scanner 100.0%, token 100.0%, eval 100.0%, parser
  100.0%, cmd/interpretator 96.2%. `go test -race`, `go vet` and
  `golangci-lint` (0 issues) pass.
- Behaviour changes: `if`, `else`, `while`, `for`, `and` and `or` now parse and
  run; before, they gave "Expect expression.". A program can now run forever.
- Known limits: no step limit in the interpreter; deep nesting overflows the
  stack; `PrintRPN` lags behind the node set.
- Open: quiz (challenge 1 conditionals from first-class functions, challenge 2
  loops and tail-call optimization, the syntactic sugar design note, the dangling
  else); stretch challenge 3 (`break`, D37). Review candidates not done: Duplicate
  Code in the `( expression )` part of `ifStatement` and `whileStatement`
  (Extract Function); Duplicate Code in the printer's `"(" + Join + ")"` (Extract
  Function); three near-identical restore-scope tests (Parameterize Function);
  `PrintRPN`; a nesting depth limit; a CI workflow. Mutable Data of
  `Interpreter.environment` is still open from chapter 8. Next: chapter 10,
  functions, which needs a step or depth limit first.

## 2026-11-27 · [decision] Functions: callables, return, depth limit, clock, closures (D38–D44)
- Callable values are an interface in `eval` implemented by `*Function` and
  `*NativeFunction`, used as pointers: ADR-023 (D38).
- `return` unwinds as a `*returnSignal` in the error channel, and a stray one at
  the top level becomes a runtime error until chapter 11: ADR-024 (D39, D40).
- A call depth limit of 1000 turns runaway recursion into "Stack overflow.", and
  the fuzz target skips `fun`: ADR-025 (D41), ADR-022 updated.
- `clock()` reads an injected `now func() time.Time`: ADR-026 (D42).
- The 255 argument and parameter limit is reported and parsing goes on: ADR-027
  (D43).
- Functions keep their declaring environment, by reference: ADR-028 (not a
  numbered decision, it follows from the book's closure section).
- D44, no ADR: the parser's function rule takes no `kind` argument until chapter
  12 needs "method".
- Deviation from the plan: `Callable` embeds `fmt.Stringer` and `Stringify` has
  `case Callable`, so the compiler checks that every callable has `String`.
  `NewInterpreter(stdout, now)` changed in the same commit as `clock` (`feedf9c`),
  and `clock` came before `evaluateCall` because a call needs something to call.
- Concept: SE_03 — first-class functions, closures, lexical scope, control flow in
  a tree walker, recursion and the call stack. SE_08 — interface at the consumer,
  YAGNI on `kind`. SE_10 — injected time, stub versus fake.

## 2026-11-27 · [refactor] Parameterize Function for the recovery tests
- Smell: Duplicate Code. Six tests had the same shape: run a failing program,
  then a second program on the same `Interpreter`, and check what it printed.
- Refactoring: Parameterize Function. One table-driven
  `TestInterpreterIsUnaffectedByAnEarlierFailure`; each case names the construct
  the failure happened in (block, while, for, call, stray return, stack overflow).
- Commits: 9f22828 (before) → d018cff (after). 129 lines out, 68 in.
- Why: the rule of three was long passed, and a seventh copy would have been
  easier to write than to read.
- Protected by: the new test itself, checked by breaking the code it protects:
  without the deferred restore in `executeBlock` five cases failed, without the
  `callDepth` decrement the stack overflow case failed.
- Concept: SE_08 — Duplicate Code, small step. SE_10 — a test is checked by
  breaking what it protects.

## 2026-11-27 · [refactor] Extract Function in the parser and in `evaluateCall`
- Smell: Duplicate Code. `finishCall` and `parameters` both held the same
  7-line "report and keep parsing" block. Refactoring: Extract Function,
  `reportIfAtLimit(count, limit, noun)`. Commits: d018cff → 33822f3.
  Protected by: `TestParseCallArgumentLimit`, `TestParseCallAtTheArgumentLimit`,
  `TestParseFunctionParameterLimit`, `TestParseFunctionAtTheParameterLimit`.
- Smell: Long Function. `evaluateCall` (33 lines) evaluated the callee, evaluated
  the arguments, validated, and kept the depth. Refactoring: Extract Function,
  `evaluateArguments`; now 29 lines with one job per step. Commits: 33822f3 →
  8b6e15f. Protected by: `TestInterpretCall*`, `TestInterpretCallEvaluationOrder`,
  `TestInterpretCallOrderWithSideEffects`.
- Not done on purpose: a generic comma-list helper (only two users);
  `returnSignal.Error()` doubling as the user message (deleted in chapter 11);
  splitting `interpreter_test.go` (1,103 lines) until chapter 11 touches it.
- No test was changed in either commit.
- Concept: SE_08 — one smell, one change, tests green.

## 2026-11-27 · [test] Function tests
- Parser tests keep the sociable style of D15: real scanner, expected tree as
  printed text. Positions of errors are asserted (line and column of the `)`).
  The 255 limits are tested at 255, 256 and 257 with sources built by a helper.
- Interpreter tests: calls, arity, evaluation order (each case has two mistakes,
  the reported one shows which step ran first), return through if, while, for and
  nested blocks, top-level return, depth limit at 999 and 1000, closures, function
  equality, higher-order functions and challenge 3.
- Test doubles: `stubClock` (stub), an advancing clock in one test (fake),
  `bytes.Buffer` (fake), `io.Discard` (dummy). No new kinds.
- Mutation checks: truncating the clock to whole seconds, removing the `callDepth`
  decrement, `>=` to `>` in the depth check, and removing the scope restore each
  made the intended tests fail.
- Red first: the parser tests with the parser change stashed; 10 of 11 closure
  cases (`makeCounter` failed with "Undefined variable 'i'"). The behaviour table
  `6b78789` passed on the first run: it pins behaviour that already worked.
- End to end: `functions` (the book's `fib` 0 to 19), `closures`, `native`,
  `wrong_arity`, `stack_overflow`, `top_level_return` and `function_errors`; the
  real binary exits 70 on the overflow.
- Fuzz: two 25-second runs, about 5.2 million executions of `FuzzInterpret` and
  6.9 million of `FuzzParse`, no failure.
- Concept: SE_10 — characterization tests, boundary tests, mutation checks.

## 2026-11-27 · [bug] A wall-clock assertion in an end-to-end program
- `native.src` printed `clock() - start >= 0`. `clock()` reads wall-clock time,
  which can be stepped backwards (NTP, a VM resume), so the line could print
  `false` with no change to the code: a flaky test waiting to happen. Found in
  review, not by a failure.
- Fix `9f22828`: the program keeps `print clock() > 0;`; subtraction of two
  readings is checked deterministically with the stub clock.
- Concept: SE_10 — non-determinism and flakiness; the wall clock is an input.

## 2026-11-27 · [learned] Go details and limits (chapter 10)
- Go has no do-while. The comma loop in `finishCall` and `parameters` is
  `for { parse; if !match(Comma) { break } }`.
- `errors.As(err, &target)` with `target` of type `*returnSignal` finds the
  signal even when it travels with other errors, and `defer` restores the scope
  and the call depth on the way out.
- `==` on two `any` values panics at run time when the dynamic type is a struct
  holding a func field; with pointers it compares identity.
- `float64(time.Second)` is one second in nanoseconds, so dividing by it replaces
  a magic `1e9`.
- A function and a variable share one namespace (a "Lisp-1"): `fun clock() {}`
  replaces the native, and `f = nil` makes `f()` a call of nil.
- Parameters and the body's variables share one scope: `fun f(a) { var a = 1; }`
  is valid, and the initializer is evaluated before the name is redefined.
- Functions created in a `for` body share the loop variable: the probe printed 3.
- Wrong expectations found while writing tests: four expected error positions
  were off by one column (`true();`, `return -nil;`, and two stack overflow
  positions: the error is at the recursive call, not at the first call). The code
  was right each time.
- Between `1c128d3` and `a05e870` a parsed call panicked in the interpreter
  (`unknown expression *ast.Call`), between `5a1470f` and `f1eccdf` a parsed
  `fun` did, and between `b8c4f50` and `25daa08` a parsed `return` did. Tests and
  build were green at each commit because nothing ran those programs yet.
- Known limits, not fixed: the depth limit bounds depth, not time (`f(60)` with
  two recursive calls per call never finishes); nesting depth in the parser and
  in expressions is unlimited; `PrintRPN` still lacks the newer nodes;
  `return` travels in the error channel (D39).

## 2026-11-27 · [session] Chapter 10, exercises 10.1–10.19, review and refactors
- Done: calls with chaining and the 255 limit, `Callable`, `clock`, `fun`
  declarations, `return`, call depth limit, closures, tests at all layers, review,
  three refactors (four commits with the test fix), ADR-023 to ADR-028 and an
  update to ADR-022.
- Commits: f72dd0e, 11638cc, 1c128d3, 2922595, 04eb172, feedf9c, a05e870,
  5a1470f, f1eccdf, b8c4f50, 25daa08, 5777547, b7f7d2a, 579d27e, 35a363f,
  6b78789, 15a6ef7, f8abff1, 9f22828 (test fix), d018cff, 33822f3, 8b6e15f
  (refactors).
- Coverage: ast 100.0%, scanner 100.0%, token 100.0%, eval 100.0%, parser
  100.0%, cmd/interpretator 96.2%. `go test -race`, `go vet` and
  `golangci-lint` (0 issues) pass.
- Behaviour changes: calls, `fun`, `return` and closures now work; `clock` exists.
  Before, `f(1)` gave "Expect ';' after expression." and `fun` gave "Expect
  expression.".
- Open: quiz (challenge 1 Smalltalk and arity, challenge 3, Lisp-1 versus Lisp-2,
  why recursion works, the scoping leak); stretch challenge 2 (anonymous
  functions) and `break` (D37). Review candidates not done: `( expression )` in
  `ifStatement` and `whileStatement`; the printer's `"(" + Join + ")"`; a
  generic comma-list helper; splitting `interpreter_test.go`; `PrintRPN`; a
  nesting depth limit; Mutable Data of `environment` and `callDepth`; a CI
  workflow. Next: chapter 11, resolving and binding, which fixes the scoping
  leak (the pinned test then expects `global` twice), moves the top-level return
  check out of `Interpret` and needs `globals` again.

## 2026-11-27 · [decision] Resolving and binding: a separate pass (D45–D53)
- The resolver is its own package with a pure `Resolve` and a side table keyed by
  node pointer: ADR-029 (D45, D47, D50).
- The depths are passed to `Interpret`, merged into the interpreter's table, and
  trusted: a wrong depth panics, it is never a user error: ADR-030 (D46, D51).
- The resolver collects errors and the program does not run; `return` outside a
  function moves from run time to resolution; a bool tracks "inside a function":
  ADR-031 (D48, D49, D52, D53).
- ADR-022, ADR-024 and ADR-028 got an update note for chapter 11.
- Deviations from the plan: `Interpret` merges the new depths into the table it
  has (`maps.Copy`) instead of replacing it, so functions from an earlier call keep
  working; `Environment.GetAt` and `AssignAt` are exported and take the name as a
  string, so their tests stay black box. D53 was not planned: the book's checks
  missed an assignment in an own initializer, and the fuzzer found it.
- Concept: SE_03 — static versus dynamic scope, static errors, early binding of
  names. SE_08 — single responsibility and a one-way package dependency. SE_10 —
  a pure stage is testable alone, contracts are checked by fuzzing.

## 2026-11-27 · [refactor] Remove the top-level return conversion
- Smell: Dead Code. Once the resolver rejects `return` outside a function, the
  conversion in `Interpret` and the `return` token kept in `returnSignal` could
  never be reached by a user program.
- Refactoring: Remove Dead Code, with the cases moved to the resolver tests. The
  change also made `returnSignal.Error()` say "the resolver was skipped".
- Commits: d5fa24c (before, wires the resolver in) → f0f51e7 (after).
- Protected by: `TestResolveReturnOutsideAFunction` and the end-to-end case
  `top_level_return`, now exit 65.
- Concept: SE_08 — Dead Code, Beck's fourth rule (fewest elements).

## 2026-11-27 · [refactor] Extract Function in the resolver and in `main`
- Smell: Duplicate Code. `declare`, `define` and `isBeingDeclared` each repeated
  "if there is no scope, do nothing, else take the last one". Refactoring:
  Extract Function, `innermostScope`, which returns nil at top level; reading a nil
  map finds nothing and writing panics, so `declare` and `define` check for nil.
  Commits: 5144333 → f61c13d. Protected by the `TestResolve*` tables, especially
  the global cases of 11.6 and 11.7.
- Smell: Duplicate Code and Long Function. `run` in `main` had three copies of
  "print the error and return exit 65", one per reading stage. Refactoring: Extract
  Function, `analyze` (scan, parse, resolve), so the stages share one exit and
  the comment about why a stage is skipped lives in one place. Commits: f61c13d →
  65e78a7. Protected by `TestRun` and `TestEndToEnd`.
- No test was changed in either commit. 5144333 is a comments-only commit that
  explains why only the innermost scope is checked and links the resolver to
  `Function.Call`.
- Not done on purpose: one shared error type for `parser.Error` and
  `resolver.Error` (five repeated lines, two users), splitting
  `interpreter_test.go`.
- Concept: SE_08 — one smell, one change, tests green.

## 2026-11-27 · [bug] The fuzzer found an assignment in an own initializer
- Input: `{var a=a=0;}`. The resolver rejected reading a local in its own
  initializer but not assigning to it, so the assignment was resolved to a variable
  that is declared and not yet defined. At run time `AssignAt` found no such name
  and panicked.
- The book's Java `assignAt` would have created the variable silently, which hides
  the same mistake. Fix `a8ed2e2`: the check of 11.6 also runs for assignments,
  with its own message, "Can't assign to local variable in its own initializer.".
- Found because `FuzzInterpret` resolves first and `AssignAt` panics on
  disagreement (ADR-030). Protected by
  `TestResolveAssignmentToLocalInItsOwnInitializer`.
- Concept: SE_10 — fuzzing finds contract violations. SE_03 — a variable must be
  defined before it is assigned.

## 2026-11-27 · [test] Resolver tests, behaviour tables and end to end
- Resolver tests are sociable like D15: real scanner and parser, then `Resolve`.
  Depths are checked through `resolveDepths`, a helper that maps "line:column" of
  each use to its depth, so the tests never touch node pointers. Errors are
  checked by exact text and position.
- Mutation checks: removing `endScope`, breaking `isBeingDeclared`, removing the
  duplicate declaration check, and breaking the restore of the "inside a function"
  flag (the first attempt did not compile, the second run was caught) each made the
  intended tests fail. Replacing the depth table in `Interpret` instead of merging passed
  every earlier test, which led to `TestInterpretKeepsTheDepthsOfAnEarlierProgram`
  (`9348d59`).
- Behaviour tables through the whole pipeline: the book's program, a closure over
  a later shadowed name, assignment through a closure, `var a = a;` at global and at
  local level, mutual recursion of globals (`3872dc2`). End to end: `scope_fix`
  and `resolution_errors`; the expected output and error positions were written by
  hand before the binary ran (`6d4fc67`).
- Fuzz: `FuzzResolve` includes loops and functions because the resolver always
  stops; `FuzzInterpret` resolves first. Two 40-second runs, about 3.8 million and
  4.2 million executions, no failure after `a8ed2e2`.
- Tests changed on purpose (D52): the scoping-leak test now expects `global`
  twice; the top-level return, shared-scope and `var a = a + 1` cases moved from
  `eval` to the resolver tests; `top_level_return.out` is exit 65.
- Test doubles: none new. `bytes.Buffer` is still the fake for stdout.
- Concept: SE_10 — sociable tests, mutation checks, tests that change on purpose.

## 2026-11-27 · [learned] Go details and limits (chapter 11)
- A map keyed by an interface value that holds a pointer compares by pointer, so
  two nodes that print the same are two keys and two programs never collide.
- Reading from a nil map returns the zero value, writing to it panics. That decides
  what `innermostScope` may return for top level.
- `maps.Copy(dst, src)` adds src to dst; with a nil src it does nothing, so a nil
  table means "every variable is a global" and does not panic.
- A slice is the stack: `append` to push, `[:len-1]` to pop. No `Stack` type.
- `errors.AsType[*resolver.Error](err)` is the generic form of `errors.As` and
  finds the type inside a joined error without a target variable.
- `defer` restores the "inside a function" flag on every way out of
  `resolveFunction`; the old value is put back, not `false`.
- Order facts: a function's name is defined before its body is walked (so it can
  call itself), a variable is defined after its initializer; the resolver visits
  both branches of an `if` and a loop body once because it reads the program and
  does not run it.
- Known limits, not fixed: unused locals are not reported (challenge 3); a name
  lookup still walks maps, not slots (challenge 4); `resolver.Error` repeats
  `parser.Error`; `FuzzInterpret` still skips `fun` and loops, so depths inside
  function scopes are not fuzzed.

## 2026-11-27 · [session] Chapter 11, exercises 11.1–11.15, review and refactors
- Done: `resolver` package (scopes, blocks, variables, assignment, functions, three
  errors), `Environment.GetAt` and `AssignAt`, depths passed to `Interpret`,
  top-level return moved to resolution, `main` wired as scan, parse, resolve,
  interpret, behaviour, end-to-end and fuzz tests, one fuzz-found bug, three
  review commits, ADR-029 to ADR-031 and three ADR updates. PR #10 merged
  2026-11-28.
- Commits: eb5deb2, 2734200, c72e00c, 45a9c32, e092656, ebcbe3c, 454d650, a5ef62e,
  e1f3807, d5fa24c, f0f51e7, 3872dc2, 6d4fc67, a8ed2e2, 20a0f3f, 9348d59, 5144333,
  f61c13d, 65e78a7; docs c8142c5.
- Coverage on main: ast 100.0%, eval 100.0%, parser 100.0%, resolver 100.0%,
  scanner 100.0%, token 100.0%, cmd/interpretator 96.9%. `go test -race`, `go vet`
  and `golangci-lint` (0 issues) pass.
- Behaviour changes: a closure keeps the variable it was written with (the leak of
  chapter 10 is gone); `fun f(a) { var a; }` and a top-level `return` are now
  errors before the program runs (exit 65); `{ var a = a; }` and `{ var a = a = 0; }`
  are errors.
- Open: quiz (why a function name may be defined before its body is resolved and a
  variable may not, `var a = a;` in other languages, static versus dynamic scope,
  why globals stay late bound); stretch challenges 3 and 4. Next: chapter 12,
  classes.

## 2026-11-29 · [decision] Classes: objects, this, initializers, kinds (D54–D65)
- Classes and instances are pointer values, fields shadow methods, property errors
  are runtime errors at the name token, the class name is bound with one `Define`:
  ADR-032 (D54–D57, D62).
- `this` is a scope that the resolver and `Function.bind` build in step; a method
  read from an instance is bound each time: ADR-033 (D58).
- An initializer always gives back its instance, and the arity of a class is the
  arity of its `init`: ADR-034 (D60, D61).
- The parser's function rule takes a kind, the resolver tracks a `functionKind` and
  a `classKind`: ADR-035 (D59, D63).
- D64: class programs are not fuzzed by `FuzzInterpret`, because a method can recurse
  without a `fun`: ADR-022 updated. D65, no ADR: static methods and getters are
  stretch only. ADR-023, ADR-029 and ADR-031 got an update note.
- Deviations from the plan: D55 landed with the class value (12.7) because a class
  had to print before it was callable. D62 could not be tested until methods existed
  and was decided in 12.14. `ast.InitializerName` was added because `eval` and the
  resolver both need the name. The parser got `this` (12.16) before the resolver so
  the resolver tests could use real sources. Two commits changed two stages at once:
  a get and a set (`d730288`), and the `this` scope with `bind` (`342904f`).
- Concept: SE_03 — objects, identity, encapsulation (open fields), closures as bound
  methods, constructors. SE_08 — Primitive Obsession, two places that change
  together. SE_10 — an observable evaluation order is a testable contract.

## 2026-11-29 · [refactor] Preparing for classes: function kind, resolver kinds, lookUpVariable
- Parser: the function rule was about to be copied for methods. Refactoring:
  Parameterize Function, `function(kind)`, with `functionDeclaration` kept as a thin
  wrapper. Commits: c2c01af (before) → 5b55e28 (after).
- Resolver: Primitive Obsession, a bool `insideFunction` that had to become a kind.
  Refactoring: Replace Type Code, an `int` type with `iota` constants. Commits:
  57a3849 → 0d41e90.
- Eval: `lookUpVariable` took a `*ast.Variable`, but `this` is looked up by a name
  too. Refactoring: Change Function Declaration, it takes the name and the
  expression. Commits: 3fb8a5a → f00af0f.
- Each change is its own commit and no test changed. Protected by `TestParseFunction*`,
  `TestResolveReturnOutsideAFunction` and the `TestResolve*` depth tables,
  `TestInterpret*` for variables and closures.
- Concept: SE_08 — a refactor first, behaviour after, one change per commit.

## 2026-11-29 · [refactor] Review: Magic Literal and Duplicate Code
- Smell: Magic Literal. The string `"this"` was spelled four times, in `Function.bind`,
  twice in `Function.Call`, and in the resolver. If one changed, `GetAt` would panic.
  Refactoring: Replace Magic Literal, `ast.ThisName` next to `ast.InitializerName`.
  Commits: 9ea1604 (before) → 6e2fa2e (after).
- Smell: Duplicate Code. `Function.Call` returned `this` in two branches of one
  switch. Refactoring: Consolidate Duplicate Conditional Fragments, one `if
  f.isInitializer` after the error check. Commits: 6e2fa2e → 5d0547f.
- No test changed. Protected by `TestInterpretInitializerGivesBackThis` and
  `TestInterpretInitializer`; swapping the initializer check with the `returned`
  check made two tests fail.
- Not done on purpose: keeping the instance on `Function` (needed only with static
  methods), one helper for `== ast.InitializerName` (two copies), splitting
  `interpreter_test.go`, a nesting depth limit.
- Concept: SE_08 — Replace Magic Literal, Beck's third rule (no duplication).

## 2026-11-29 · [test] Class tests
- Sociable like D15: real scanner, parser and resolver. `eval` tests run through
  `Interpret`; parser and resolver tests check exact text and positions. The helper
  `resolveDepths` also maps a `this`.
- Behaviour tables: declaration, call, fields, get and set errors, set order,
  methods, `this`, initializers. `TestInterpretClassPrograms` has 17 cases through
  the whole pipeline: independent instances, class identity, a method that names its
  own class, a class as an argument, depth through methods, errors inside `init`.
  It passed on the first run because it pins behaviour that already worked.
- End to end: `classes`, `bound_methods`, `class_runtime_errors` (exit 70) and
  `class_resolution_errors` (exit 65). Output and error positions were written by
  hand before the binary ran, and matched.
- Fuzz: class, `this` and property seeds in `FuzzParse` and `FuzzResolve`, property
  error seeds in `FuzzInterpret`, which skips `class` (D64). 40-second runs, about
  10.9 million, 8.8 million and 8.3 million executions, no failure.
- Mutation checks, each caught: the restore of `currentFunction`, the class name
  `declare` and `define`, the end-of-input guard in the class body, set evaluating
  the value first, `bind` defining `nil` (13 tests), a wrong scope name (5), `bind`
  dropping the initializer flag (4), every method an initializer (6), the wrong
  function kind in the resolver (9), a fields map shared by all instances (23 cases).
- Tests changed on purpose: two expected depths in `TestResolveClassDepth`, 1 → 2.
  The `eval` tests cannot hold `return value;` in an `init`, because their helper
  fails on resolution errors; that case is only in the resolver tests.
- A test showed that the end-of-input guard in the class body does not prevent an
  endless loop (the function rule fails at the end anyway). It only keeps the message
  "Expect '}' after class body.", and the test pins the message.
- Test doubles: none new. `bytes.Buffer` is still the fake for stdout.
- Concept: SE_10 — mutation checks as a measure of a test, tests that pin existing
  behaviour, expected output written before the run.

## 2026-11-29 · [learned] Go details and limits (chapter 12)
- A nil `*ast.FunctionStmt` stored in an `ast.Stmt` is not equal to nil: the
  interface holds a type and a nil pointer. That is why `functionDeclaration` returns
  a plain nil `Stmt` on failure.
- A type satisfies `fmt.Stringer` by its method set. With pointer receivers only
  `*Class` and `*Instance` do, so `case fmt.Stringer` matches the pointers.
- `iota` after a typed constant gives an enumerated type; unexported, because
  nothing outside the package needs it.
- A method read from an instance is a new `*Function` with a new environment: a
  closure over `this`. A map of methods is shared by all instances, the fields map
  is per instance.
- `errors.As` leaves its target nil when nothing matches, so `returned != nil` can
  be tested after it.
- Known limits, not fixed: a nesting depth of about two million (`print a.b.b.b…;`
  or `f()()()…`) still ends in a fatal Go stack overflow, exit 2, as in the chapter 9
  review; each method read allocates; a get on a class is an error until static
  methods exist; two methods with one name are not an error; an initializer is only
  valid after `bind`, which a comment and not a type keeps; `printer` builds Get and
  Set strings by hand; `interpreter_test.go` is 1419 lines.

## 2026-11-29 · [session] Chapter 12, exercises 12.1–12.24, review and refactors
- Done: class declarations, instances, properties, methods, `this` with bound
  methods, initializers; `ast` nodes and printer, parser, resolver kinds and the
  `this` scope, `eval` `Class` and `Instance`; behaviour, end-to-end and fuzz tests;
  a review with two refactors; ADR-032 to ADR-035 and three ADR updates.
- Commits: e8f1caa, c2c01af, 5b55e28, 57a3849, 0d41e90, 9002fe5, 81bf9d9, 8c7fe70,
  9b399fd, d18e99b, b68eceb, d730288, feec67c, c9b522c, 3fb8a5a, f00af0f, 342904f,
  35d3c95, 4d80798, 00bd8dd, 74a85b9, 2bfd1c7, e70468c, 9ea1604, 6e2fa2e, 5d0547f.
- Coverage on `feat/classes`: ast 100.0%, eval 100.0%, parser 100.0%, resolver
  100.0%, scanner 100.0%, token 100.0%, cmd/interpretator 96.9%. `go test -race`,
  `go vet` and `golangci-lint` (0 issues) pass.
- Behaviour changes: `class`, `.name`, `this` and `init` are in the language. New
  errors: "Can't use 'this' outside of a class.", "Can't return a value from an
  initializer.", "Only instances have properties.", "Only instances have fields.",
  "Undefined property 'x'.". `print` shows a class by its name and an instance as
  `Name instance`.
- Open: stretch challenges 1 and 2 (static methods, getters); review findings: the
  initializer needs `bind`, the nesting depth crash, `interpreter_test.go` size.
  Next: chapter 13, inheritance.

## 2026-11-29 · [decision] Inheritance: superclass, super, errors (D66–D78)
- A subclass keeps a pointer to its superclass, the superclass is a `*ast.Variable`,
  method lookup walks the chain, an initializer is inherited like any method, there
  is no root class: ADR-036 (D66, D68, D75, D76).
- `super` is bound once per class declaration, in a scope outside the scope of
  `this`; `executeClass` builds it as a local value and does not swap
  `i.environment`; `super` looks at methods only: ADR-037 (D67, D69, D70, D71, D73,
  D74).
- Errors are static for what the source shows and run time for what a value is:
  ADR-038 (D72). The check "A class can't inherit from itself." protects `GetAt` from
  a crash for local classes.
- D77: `FuzzInterpret` keeps skipping `class`, so no change; ADR-022 updated. D78, no
  ADR: the challenges go to the quiz, BETA `inner` is stretch only. ADR-030, ADR-033,
  ADR-034 and ADR-035 got an update note.
- Deviations from the plan: 13.8 to 13.11 landed in one commit (`d54029e`), because
  the resolver's scope for `super` and the interpreter's environment must match.
  The finding about unchecked type assertions was answered with a comment, not with
  checks: the assertions cannot fail.
- Concept: SE_03 — inheritance and overriding, subtype polymorphism, dynamic dispatch,
  lexical `super` against dynamic `this`, errors as language design, the Liskov
  substitution principle. SE_08 — Mutable Data avoided, Divergent Change. SE_10 —
  tests first, a golden file that catches the wrong semantics.

## 2026-11-29 · [refactor] Review: Long Function, Duplicate Code, Large Class
- Smell: Long Function. `resolveClass` tested `Superclass != nil` three times and
  closed one scope with `defer` and the other by hand. Refactoring: Extract Function,
  `resolveSuperclass` and `resolveMethods`, both scopes opened and closed the same
  way. Commits: 7ed8089 (before) → 228f8cf (after).
- Smell: Duplicate Code. The text "Undefined property 'x'." was built in
  `Instance.get` and in `evaluateSuper`. Refactoring: Extract Function,
  `undefinedProperty`. Commits: 228f8cf → 5fd3efc.
- Smell: Duplicate Code. `== ast.InitializerName` in `executeClass` and in the
  resolver. Refactoring: Extract Function, `FunctionStmt.HasInitializerName`, with its
  own test; it checks the name only, because a plain `fun init` is not an initializer.
  Commits: 5fd3efc → 7cc06b2.
- Smell: Large Class, in tests. `interpreter_test.go` had 1564 lines. Refactoring:
  Move Function, the class and inheritance tests to `class_test.go` and the clock,
  call, function and closure tests to `function_test.go`. Commits: 7cc06b2 → fe06e74 →
  0ad1e3b. The file has 785 lines now; the number of test functions is the same
  before and after, 67 and 50 for the two moves.
- Stale comments fixed in 7ed8089: `executeClass` said every method keeps the current
  environment, `resolveClass` did not mention the superclass.
- No test changed except the new one for `HasInitializerName`. Protected by
  `TestResolveSuper*`, `TestInterpretSuper` and the end-to-end programs; leaving the
  resolver's `subclass` kind unset made the end-to-end test, `TestInterpretSuper`
  and `TestInterpretInheritancePrograms` fail.
- Not done on purpose: a nesting depth limit (a feature with its own decisions, open
  since chapter 9) and the coupling that an initializer is only valid after `bind`
  (it needs the instance on `Function`, which comes with static methods).
- Concept: SE_08 — Extract Function, Beck's third rule, Move Function, one smell and
  one change per commit.

## 2026-11-29 · [test] Inheritance tests
- Sociable like D15, same helpers as chapter 12; `resolveDepths` also maps a `super`.
- Behaviour tables: declaration, superclass errors, inherited methods, inherited
  initializer, `super` (19 cases, incl. the book's A, B, C case printing "A method"),
  and `TestInterpretInheritancePrograms` with 16 cases: initializer chains, the
  template method pattern, subclasses in functions and in methods, a superclass name
  assigned something else. It passed on the first run because it pins behaviour that
  already worked.
- End to end: `inheritance`, `super_chain`, `inheritance_runtime_errors` (exit 70),
  `superclass_not_a_class` (exit 70) and `inheritance_resolution_errors` (exit 65).
  Output, positions and exit codes were written by hand before the binary ran, and
  matched.
- Fuzz: seeds for `<` and `super` in `FuzzParse`, `FuzzResolve` and `FuzzInterpret`.
  40-second runs: about 1.79 million executions of `FuzzParse` and 1.90 million of
  `FuzzResolve`, no failure; `FuzzInterpret` was not run for 40 seconds.
- Mutation checks, each caught: the name comparison for self-inheritance (10
  subtests), the superclass left unresolved (3), the superclass asked before the
  class (4 cases), `this` at `distance` instead of `distance - 1` (panic), the
  superclass of the instance's class instead of the declared one (the book's example,
  the three-level chain, the skipped override, and the golden file shows `B method`),
  a missing `endScope` for the scope of `super` (panic for a local subclass), a
  fields map shared by all instances (the case about two subclasses).
- A test of mine was wrong, not the code: the depth table for a local subclass left
  out the superclass's own entry, because `resolveDepths` lists every use. Fixed in the
  test.
- Test doubles: none new. `bytes.Buffer` is still the fake for stdout.
- Concept: SE_10 — mutation checks as a measure of a test, expected output written
  before the run, tests that pin existing behaviour.

## 2026-11-29 · [learned] Go details and limits (chapter 13)
- `defer` runs last in, first out. A `defer r.endScope()` for the scope of `super`
  worked because the scope of `this` was closed by hand before it, but the mix was
  hard to read; both scopes are now opened and closed explicitly in the same shape.
- A pointer field typed `*ast.Variable` stays a plain nil when there is no
  superclass, with no typed-nil trap, unlike a field typed as the interface.
- Go has no inheritance. The tools are struct embedding (composition) and interfaces;
  the Lox object model here is built on `*Class` values that point at each other.
- A type assertion `x.(*Class)` without the second result panics when it fails; it is
  acceptable only where the value cannot be anything else (here the name `super` is a
  keyword that only `executeClass` defines).
- Recursion in Go is cheap: a chain of one million classes was walked by the
  recursive `findMethod` in 1.2 seconds.
- Known limits, not fixed: a nesting depth of about two million still ends in a fatal
  Go stack overflow; `class A {} { class A < A {} }` is rejected by name although it
  could be read as the outer `A`; an override that changes the arity is accepted and
  fails at the call; `super.name` never finds a field; two classes that name each other
  fail at run time as an undefined variable; each method read allocates; an
  initializer is only valid after `bind`.

## 2026-11-29 · [session] Chapter 13, exercises 13.1–13.14, review and refactors
- Done: superclass clause and `super.name` in the parser and printer, the resolver's
  check and its scope for `super`, the superclass in `Class`, inherited lookup,
  `evaluateSuper`; behaviour, end-to-end and fuzz tests; a review with six refactor
  and docs commits; ADR-036 to ADR-038 and five ADR updates.
- Commits: 25bd48c, d030f97, e443315, e08a4d2, 0c853db, 3051279, 0088dab, d54029e,
  afe1acd, 7099142, b9fee8b, 7ed8089, 228f8cf, 5fd3efc, 7cc06b2, fe06e74, 0ad1e3b.
- Coverage on `feat/inheritance`: ast 100.0%, eval 100.0%, parser 100.0%, resolver
  100.0%, scanner 100.0%, token 100.0%, cmd/interpretator 96.9%. `go test -race`,
  `go vet` and `golangci-lint` (0 issues) pass.
- Behaviour changes: `class A < B` and `super.name` are in the language. New errors:
  "A class can't inherit from itself.", "Superclass must be a class.", "Can't use
  'super' outside of a class.", "Can't use 'super' in a class with no superclass.",
  and three syntax errors for the superclass and `super`.
- Open: stretch BETA `inner` (challenge 2), static methods and getters, the nesting
  depth limit; the quiz of chapter 13. Next: the pull request for `feat/inheritance`.

## 2026-11-30 · [refactor] Long Function found by a linter: `scanToken` and `resolveExpression`
- Found by: `funlen` (limit 40 statements), run over the code that is not tests.
  `scanToken` had 47 statements and `resolveExpression` 43; nothing else was over.
- Smell: Duplicate Code inside a Long Function. The four operators `!`, `=`, `<`,
  `>` each had the same five-line "if the next is `=`, the pair, else the single"
  block. Refactoring: Extract Function, `addPairOrSingle(second, pair, single)`.
  Commits: d42be3c (before) → 6507458 (after).
- Smell: Long Function, ten switch cases that differ only in data. Refactoring:
  Substitute Algorithm, a `singleCharacterTokens` table that `scanToken` looks up
  before the switch. Commits: 6507458 → 807fa44.
- Smell: Long Function. `this` and `super` carry their own class rules inside the
  expression walk. Refactoring: Extract Function, `resolveThis` and `resolveSuper`,
  like `resolveClass` and `resolveFunction` already are. Commits: 807fa44 → 9555076.
- Then the rule was made permanent: `funlen` and `gocyclo` in `.golangci.yml`, test
  files excluded from `funlen` because a case table is long by design (83407cf). CI
  runs the linter on every pull request (d42be3c).
- No test changed. Protected by `TestScanOperators`, `TestScanSingleCharacterTokens`,
  `FuzzScan`, `TestResolveThis*`, `TestResolveSuper*` and the end-to-end programs.
  Mutation checks: making `addPairOrSingle` always add the single token failed 6
  tests; swapping `inClass` for `subclass` in `resolveSuper` failed 18.
- Concept: SE_08 — a smell found by a tool, pinned by existing tests, removed in
  small steps, and then guarded by the tool so it cannot come back.

## 2026-11-30 · [refactor] Remove Comments
- Smell: Comments, used as deodorant. 853 of 3,225 lines of production code were
  comments, most of them restating what the next line does or retelling the book.
- Refactoring: every comment was removed with a small tool that cuts only comment
  tokens found by `go/scanner`, so string literals that contain `//` stay intact.
  Then 13 one-liners were put back where the code cannot say it: a Go trap (`==` on
  a struct with a func field panics, a typed nil in an interface), a hidden coupling
  (`Function.bind` and `resolveMethods` build the same scope), why `maxCallDepth`
  exists, and the two test doubles. Design reasons stay in the ADRs.
- Commit: 5f0b7dc. Production code went from 3,225 to 2,379 lines. Behaviour,
  tests and coverage unchanged; `go vet` and golangci-lint clean.
- Concept: SE_08 — a comment that explains what the code does is a sign the name
  should say it; the "why" belongs in a decision record, not above every line.

## 2026-11-30 · [refactor] Extract `startNewLine` in the scanner
- Smell: Duplicated Code. `line++` and `lineStart = …` were in both `scanToken` and
  `scanString`, logged as a known smell on 2026-10-27. The two copies differed:
  `scanString` set `lineStart` to `current + 1` because it looked at the `\n` before
  consuming it.
- Pin first: `TestScanLinesAndColumnsAcrossNewlines` (37bae96) covers plain code,
  blank lines, CRLF, a newline inside a string, and a token after a multi-line
  string. Green on the old code.
- Refactoring: Extract Function, `startNewLine`, always called after the `\n` is
  consumed, so `scanString` now consumes first and both copies became one (3e38b93).
  No test file changed.
- Mutation check: making `startNewLine` set `lineStart` to `current + 1` failed 14
  subtests, all five new pins among them; dropping `line++` failed the scanner
  suite too.
- Concept: SE_08 — pin, then one small refactoring; SE_10 — characterisation tests
  written before the change, checked by breaking the code.
