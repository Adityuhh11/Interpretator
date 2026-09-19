# ADR-001: Tree-walking interpreter chosen over bytecode VM for MVP

Date: 2026-09-19

## Context

Need to pick an execution strategy for the toy language's MVP. Options considered
were a tree-walking interpreter (walk the AST directly) or a bytecode VM
(compile AST to bytecode, run on a custom VM).

## Decision

Build a tree-walking interpreter first. A bytecode VM may follow later if time
allows.

## Alternatives considered

- **Bytecode VM first**: faster end result, more idiomatic for a "real" language,
  but significantly more upfront complexity (compiler pass, VM, opcode design)
  before anything is runnable.

## Consequences

- Faster path to a working end-to-end language (lexer → parser → eval).
- Slower execution than a VM, acceptable for this project's scope.
- Bytecode VM stays available as a stretch goal without blocking the MVP.
