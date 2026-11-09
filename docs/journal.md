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
