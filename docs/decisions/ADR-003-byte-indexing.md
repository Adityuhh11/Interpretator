# ADR-003: Scan bytes, not runes

Date: 2026-10-27

## Context

The book scans Java `char`s. In Go, `source[i]` gives a `byte`, while ranging
over a string gives `rune`s. Source programs for this language are expected to
be ASCII outside of string literals.

## Decision

Index the source by byte. Columns are byte columns.

## Alternatives considered

- **Convert the source to `[]rune`**: correct for Unicode, but every index and
  slice goes through a second representation and costs a copy.
- **Decode with `utf8.DecodeRuneInString` on each step**: correct, more code,
  not needed for the current language.

## Consequences

- Strings with non-ASCII text work, because their bytes are copied as they are.
- Non-ASCII characters outside strings produce one "Unexpected character."
  error per byte, and columns count bytes. This is the known ceiling.
- Moving to runes later changes `advance`, `peek`, `match` and the column
  calculation only.

## Concept

SE_03 — strings and encodings as part of a language's type design. SE_08 —
YAGNI: do not pay for Unicode before the language needs it.
