# ADR-013: Numbers are always finite, and print without an exponent

Date: 2026-11-12

## Context

Lox numbers are `float64`. In Go, dividing a float by zero at run time does not
panic: `1 / zero` is `+Inf` and `0 / zero` is `NaN`, and `NaN` is not equal to
itself. The book follows Java and lets both through, and its challenge 3 asks
to report division by zero instead. The book also trims Java's trailing `.0`
when printing a number; Go's `fmt` would print `1234567` as `1.234567e+06`.

## Decision

- `/` with a zero right operand is a runtime error, "Division by zero.". It is
  checked after the operand types and before dividing, so `"a" / 0` is a type
  error. Negative zero counts as zero.
- After `+`, `-`, `*` and `/`, a result of `+Inf` or `-Inf` is a runtime error,
  "Number overflow.", reported at the operator (`finiteNumber`). The scanner
  already rejects a number literal that is too large ("Invalid number."), so no
  infinity can enter a program except through arithmetic. With no infinity
  there is no `Inf - Inf`, so no `NaN` exists either, and `==` needs no special
  case for it.
- `Stringify` formats a number with `strconv.FormatFloat(n, 'f', -1, 64)`:
  plain decimal, the fewest digits that read back as the same number, never an
  exponent and never a trailing `.0`. Lox has no integer type, so `6 / 3` is the
  float `2`, shown as `2`.

## How the overflow case was found

The first version only guarded division and claimed that no `Inf` or `NaN`
could exist. Trying to break that claim showed that `1` followed by 200 zeros,
multiplied by itself, evaluated to `+Inf` with no error, and that the
difference of two such products evaluated to `NaN`. The failing tests were
written first (`a312c0f`), then `finiteNumber`.

## Alternatives considered

- **IEEE behaviour like JavaScript and the book**: the least code, but a
  program can print `+Inf` or `NaN`, and `NaN != NaN` surprises.
- **Guard division only**: what the first version did; it leaves overflow open.
- **`%v` or `'g'` formatting**: short, but prints large numbers with an
  exponent.
- **Trim a trailing `.0` like the book**: `FormatFloat` never produces one, so
  that code does not translate.

## Consequences

- Every arithmetic result passes through `finiteNumber`. A new numeric operator
  must do the same, and the overflow tests will catch one that does not.
- A large exact value prints all its digits (`1e308` is 309 digits).
- `0 * -1` is negative zero and prints as `-0`, as in the book. Normalising it
  is a one-line change in `Stringify` if it is ever wanted.

## Concept

SE_03 — errors as language design: the language decides which values exist.
SE_10 — a claim about the program ("no Inf, no NaN") needs a test that tries to
break it; `FuzzEvaluate` asserts that every number is finite. SE_08 — one small
function (`finiteNumber`) instead of the same check at four call sites.
