# Testing log

What kinds of tests exist, what changed and why, and what the tests were checked against.
Newest entry last. Hashes are the commits in `git log`.

## Test types

| Type | Where | What it checks |
|---|---|---|
| Unit, table-driven, named "given … then …" | every package | one behaviour per row, through the public API |
| Oracle test | `autograd/value_test.go`, `autograd/tensor_test.go` (`checkGradients`) | every analytic gradient against central finite differences, on random shapes from a seeded PCG, 20 trials per case; the loss is `sum(result * W)` with random `W` so each output has a different upstream gradient |
| Fuzz | `FuzzScan`, `FuzzParse`, `FuzzResolve`, `FuzzEvaluate`, `FuzzInterpret`, `FuzzBackward`, `FuzzTensorBackward` | never panics; for graphs: `ErrOverflow` or every gradient finite. `go test` runs the seed corpus of all seven; CI also fuzzes `FuzzInterpret`, `FuzzBackward` and `FuzzTensorBackward` for 20 s each |
| End to end, golden | `cmd/interpretator/testdata/*.src` with `.out` | the real binary, stdout, stderr and exit code; 38 programs |
| Smoke | `TestSinMlpExampleRunsAndLearns` | `examples/sin_mlp.lox` runs, prints its plot and ends below a loss of 0.01 |
| Mutation | `gremlins unleash` on `autograd`, `eval`, `parser`, `scanner` | the tests fail when the code is changed in small ways |

Test doubles: none were added. Time and output were already injected (a fake clock, a
`bytes.Buffer` as stdout). Randomness is not doubled but made an argument: `randn(rows, cols,
seed)` is a pure function of its arguments, so tests and golden files are deterministic.

## 2026-12-02 — tensors, lists, lambdas and the sine network

Counts: 3,440 test results (347 top-level tests and 3,093 subtests) at the end of the day,
from 1,945 (248 and 1,697) before scalar autograd landed. Statement coverage is 100% in
`ast`, `autograd`, `eval`, `parser`, `resolver`, `scanner` and `token`, and 96.9% in `cmd` (the
same as before; the uncovered statements are `main` itself).

Red then green. 34 behaviours were added as a commit with the failing test alone, then the
code (`(red)` in the commit message; the pairs are listed in `tensor-report.md`). CI runs only
on pull requests and on `main`, so a red commit pushed before its pull request existed has no
CI run. Each pair was checked locally instead: at the red commit the package's tests fail, at
the green commit they pass. In #28 the green commit of three pairs comes after one or two
refactoring commits (see the session log: refactor on green is the better order).

Tests that were green on arrival, because they were written after the behaviour they pin, each
with the mutation it was checked against: `62ab2d9` (dropping the gradient reset, making
`Detach` return its receiver, skipping the finiteness check each fail a test), `300e602` (the
first numbers of `randn` for a seed; recorded from the implementation, so it detects change
and does not prove the numbers right), `7dd83da` (`FuzzTensorBackward`: with the finiteness
check removed it finds a gradient of +Inf in under a second, the seed corpus alone does not),
`cbe8785` (the `tensors` and `tensor_errors` golden files, whose expected output was worked
out by hand before the first run) and `2cba21d` (tensor programs added to the `FuzzInterpret`
seeds; 45 s locally, 8.8 million executions, nothing found).

Assertions changed on purpose, each by a decision in an ADR and in a commit of its own or
named in the message: `@` is now the matrix operator, so the five test files that used it as
an example of a character the scanner does not know use `$` (`590f8f8`, 15 lines, no expected
token, message, line or column changed); and the message of `tanh` and `relu` for a wrong
argument became "must be a value or a tensor." in two assertions of
`eval/differentiable_test.go` (`2fba984`).

Tests that were weaker than they looked: the two-layer gradient case first multiplied the
hidden layer by a constant zero matrix, so every gradient was zero and it passed for any
implementation (`4870f6d` replaced the zeros by a real weight matrix); the long-chain test
(200,000 nodes) passes for a recursive walk too; and with zero biases the sine network is an
odd function, so "the prediction at 0 is near 0" would have held without training (the golden
program starts from small random biases).

Mutation testing, `gremlins unleash` with its five operators (arithmetic, negated and
boundary conditionals, increment and decrement, inverted negatives):

| Package | Killed before | Lived before | Killed after | Lived after |
|---|---|---|---|---|
| `autograd` | 153 | 0 | 153 | 0 |
| `eval` | 151 | 3 | 154 | 0 |
| `parser` | 84 | 0 | 84 | 0 |
| `scanner` | 36 | 0 | 36 | 0 |
| total | 424 (99.3%) | 3 | 427 (100%) | 0 |

Two more mutants, `scanner.go:162` (a loop counter that counts down) and `eval.go:75` (a negated
loop condition), make the program loop forever and are reported as timed out, which means
detected but not counted in the percentage. The three survivors were all in `eval/tensor.go`
and were real: `columns >= 0` became `columns > 0` (so `tensor([[], [1]])` gave the wrong
message), and the two `> 1000000` checks of `randn` became `>=` (a tensor of exactly 1,000,000
numbers was refused). `236f82a` adds six rows, and each fails against its mutant when the
mutant is applied by hand. 100% on five operators is not a proof: a mutation that none of the
operators makes (a wrong constant in a message, a missing case) is not tried.

Flaky tests found: none. Slowest test: `sin_mlp.src` in the end-to-end suite, 1.5 s with the
race detector.
