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
