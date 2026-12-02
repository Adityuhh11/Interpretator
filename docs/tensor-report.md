# Tensor report

Date: 2026-12-02. Lox gained anonymous functions, immutable lists with `map`, `filter` and
`reduce`, and a two-dimensional tensor type with automatic differentiation and an `@`
operator. A Lox program built from classes trains a small neural network that learns sin(x).
All eight steps (0 to 7) are finished and merged; the things that did not go as asked are in
[What did not go as asked](#what-did-not-go-as-asked).

## Pull requests

Every pull request was merged with `gh pr merge --merge --admin` after its CI run on the
pull-request head was green. "CI on main" is the run after the merge.

| Step | Pull request | What | Size | CI on the PR head | CI on main |
|---|---|---|---|---|---|
| 0 | [#24](https://github.com/Adityuhh11/Interpretator/pull/24) | scalar automatic differentiation (ADR-039) | +1148 −6, 20 files | [success](https://github.com/Adityuhh11/Interpretator/actions/runs/46939753027) | [success](https://github.com/Adityuhh11/Interpretator/actions/runs/46941661697) |
| 1 | [#27](https://github.com/Adityuhh11/Interpretator/pull/27) | anonymous functions (ADR-041) | +417 −3, 16 files | [success](https://github.com/Adityuhh11/Interpretator/actions/runs/46949629997) | [success](https://github.com/Adityuhh11/Interpretator/actions/runs/46948890585) |
| 2 | [#28](https://github.com/Adityuhh11/Interpretator/pull/28) | immutable lists, `map`, `filter`, `reduce` (ADR-042) | +1029 −53, 28 files | [success](https://github.com/Adityuhh11/Interpretator/actions/runs/46951219582) | [success](https://github.com/Adityuhh11/Interpretator/actions/runs/46951738875) |
| 3 | [#29](https://github.com/Adityuhh11/Interpretator/pull/29) | ADR-043, the tensor decision (docs only) | +283 −1, 3 files | [success](https://github.com/Adityuhh11/Interpretator/actions/runs/46952330620) | [success](https://github.com/Adityuhh11/Interpretator/actions/runs/46952843980) |
| 4 | [#30](https://github.com/Adityuhh11/Interpretator/pull/30) | `autograd.Tensor` in Go | +1541 −30, 7 files | [success](https://github.com/Adityuhh11/Interpretator/actions/runs/46956755690) | [success](https://github.com/Adityuhh11/Interpretator/actions/runs/46957285728) |
| 5 | [#31](https://github.com/Adityuhh11/Interpretator/pull/31) | tensors and `@` in Lox | +766 −27, 23 files | [success](https://github.com/Adityuhh11/Interpretator/actions/runs/46959740364) | [success](https://github.com/Adityuhh11/Interpretator/actions/runs/46960306860) |
| 6 | [#32](https://github.com/Adityuhh11/Interpretator/pull/32) | the sine network, golden test and demo | +316 −1, 6 files | [success](https://github.com/Adityuhh11/Interpretator/actions/runs/46961410055) | [success](https://github.com/Adityuhh11/Interpretator/actions/runs/46961972344) |
| 7 | [#33](https://github.com/Adityuhh11/Interpretator/pull/33) | mutation testing, concepts map, session and testing logs | +272 −2, 4 files | [success](https://github.com/Adityuhh11/Interpretator/actions/runs/46970000775) | [success](https://github.com/Adityuhh11/Interpretator/actions/runs/46970582050) |
| — | this report | `docs/tensor-report.md` | | | |

CI on main for #33: [success](https://github.com/Adityuhh11/Interpretator/actions/runs/46970582050).

## Red and green commit pairs

There are 34 pairs in #27 to #32: a commit with the failing test alone (`(red)` in
the message), then the commit that makes it pass. #24 has none, because it landed scalar
autograd that was already written, and #29 and #33 add no behaviour.

**There is no CI run for any red or green commit.** The workflow runs on pull requests and on
pushes to `main` only, and I pushed the commits of each branch before opening its pull
request, so GitHub never ran CI on a red commit. The only CI runs are the ones in the table
above, on each pull request's last commit and on `main`. Instead I checked every pair locally
in a clean worktree: at the red commit the tests of the affected package fail, at the green
commit they pass. All 34 pairs behave that way. For five of them the next commit
after the red one is not the green one (a refactoring or another pair sits between), so the
table names the commit that actually turns the test green.

| PR | Red | Green | Behaviour |
|---|---|---|---|
| #27 | `2026d47` | `d93e8d5` | 'fun (' starts a lambda expression, in statements and everywhere an expression goes |
| #27 | `06cd4ce` | `a1ca2c3` | a lambda is resolved like a named function: scopes, parameters, return, this |
| #27 | `1ca74c5` | `3b8ad38` | a lambda is a closure and a first-class value that prints as <fn> |
| #28 | `fd17d72` | `46888bc` | '[' and ']' scan to bracket tokens |
| #28 | `cd08fdb` | `98b7a6a` | list literals, subscripts and the rejection of index assignment |
| #28 | `4a45be7` | `ae9ec01` | variables inside list literals and subscripts are resolved |
| #28 | `a63d8bb` | `9b561b0` | list literals, subscripts, structural equality, truthiness and printing |
| #28 | `ac269de` | `a7f3416` | len, range, append and concat on immutable lists |
| #28 | `c741d7f` | `48d505a` | map, filter and reduce take any callable and report arity and call errors |
| #30 | `cd9fc80` | `be70459` | a tensor keeps its shape and its numbers in row-major order |
| #30 | `bee1dd0` | `9d8593e` | a tensor's numbers cannot be changed through the slices going in or out |
| #30 | `94d6db2` | `0ab7f5e` | NewTensor rejects invalid shapes, too many numbers and non-finite numbers |
| #30 | `2ab55d4` | `6870f59` | a tensor starts with a zero gradient, Grad is a copy, Detach gives a fresh leaf |
| #30 | `8e11dbf` | `1b5aa81` | Add, Sub and Mul work element by element on tensors of the same shape |
| #30 | `9879be2` | `8029b8f` | elementwise operations broadcast a 1x1 and a 1xc row, and reject every other mismatch with a ShapeError |
| #30 | `c3f2d91` | `0dc2fad` | an elementwise result that is not finite is ErrOverflow |
| #30 | `a1cc26b` | `d21a0d1` | MatMul multiplies matrices and rejects shapes, results above the ceiling and overflow |
| #30 | `148994d` | `9917069` | Tanh and ReLU apply to every element and keep the shape |
| #30 | `1624411` | `05089cd` | Sum and Mean reduce a tensor to a 1x1 tensor and report overflow |
| #30 | `2d46503` | `6ed079b` | Backward through +, - and * on the same shape matches central finite differences on random shapes |
| #30 | `9042a2a` | `c0d4d8b` | Backward needs a 1x1 result and says so with a ShapeError |
| #30 | `0b67b46` | `4c6070b` | Backward through broadcasting of a 1x1 and a 1xc row matches finite differences |
| #30 | `72b0288` | `395fbeb` | Backward through MatMul on random non-square shapes matches finite differences |
| #30 | `a430d04` | `267cb90` | Backward through Tanh, ReLU and Mean matches finite differences, and relu at 0 has gradient 0 |
| #30 | `4870f6d` | `267cb90` | make the two-layer gradient case use a real second weight matrix instead of zeros |
| #30 | `2ee0239` | `ff8d465` | Randn is a pure function of its arguments and draws standard normal numbers |
| #31 | `34597ac` | `451d75f` | @ is a token that binds like * and / |
| #31 | `d0ba06d` | `d2fe413` | tensor(), column() and the reading surface of a tensor |
| #31 | `f4b6e94` | `04b29fb` | + - * and @ on tensors, broadcasting and every operator error |
| #31 | `2fba984` | `0a32edf` | tanh and relu accept tensors, sum and mean reduce them, and the argument message names tensors |
| #31 | `0e1a29b` | `9d8c696` | backward, grad and detach on tensors, including the functional gradient step |
| #31 | `5454b21` | `edca242` | GradTensor is a new history-free tensor holding a copy of the gradient |
| #31 | `4a4a3ce` | `9d96cb2` | linspace builds a list of evenly spaced numbers and randn a seeded tensor |
| #32 | `d76e2f6` | `89c38ef` | sin_mlp.out lists the eleven facts a trained network must satisfy |

Commits marked "green on arrival" are tests written after the behaviour, each with the
mutation it was checked against; they are listed in `docs/testing-log.md`.

## Tests

| | Before #24 (`588abf9`) | Now (`f293c13`) |
|---|---|---|
| Test results (`--- PASS` lines of `go test -v ./...`) | 1,945 (248 top level, 1,697 subtests) | 3,440 (347 top level, 3,093 subtests) |

Now, by package, with statement coverage: `autograd` 835 (100.0%), `eval` 1,388 (100.0%),
`parser` 649 (100.0%), `resolver` 268 (100.0%), `ast` 110 (100.0%), `scanner` 100 (100.0%),
`token` 26 (100.0%), `cmd/interpretator` 64 (96.9%; the uncovered statements are `main`
itself, as before). All pass with `-race`. There are 38 end-to-end programs (28 before
#24), ten of them new: `autograd`, `neuron`, `backward_on_number`, `lambdas`, `lists`, `list_errors`, `list_syntax_errors`,
`tensors`, `tensor_errors`, `sin_mlp`, plus a smoke test of `examples/sin_mlp.lox`.

Fuzzing: `FuzzTensorBackward` is new (about 2.1 million executions in a 40 s local run, none
failing; with the finiteness check removed it finds a failing input in under a second, the seed
corpus alone does not). CI runs it for 20 s next to `FuzzBackward` and `FuzzInterpret`. Tensor,
list and lambda programs were added to the `FuzzInterpret` seeds (45 s locally, 8.8 million
executions, nothing found).

## Mutation testing

`gremlins unleash` on `autograd`, `eval`, `parser` and `scanner`, five operators (arithmetic,
negated conditionals, boundary conditionals, increment and decrement, inverted negatives).

| Package | Killed before | Lived before | Killed after | Lived after |
|---|---|---|---|---|
| `autograd` | 153 | 0 | 153 | 0 |
| `eval` | 151 | 3 | 154 | 0 |
| `parser` | 84 | 0 | 84 | 0 |
| `scanner` | 36 | 0 | 36 | 0 |
| total | 424 (99.3%) | 3 | 427 (100%) | 0 |

Two further mutants make the program loop forever (`scanner.go:162`, `eval.go:75`); gremlins
reports them as timed out, meaning detected, and does not count them in the percentage. The
three survivors were real and all in `eval/tensor.go`: `columns >= 0` became `columns > 0`, so
`tensor([[], [1]])` gave the wrong message, and the two `> 1000000` checks of `randn` became
`>=`, so a tensor of exactly 1,000,000 numbers was refused. `236f82a` adds six rows; each fails
against its mutant, which I checked by hand. The run takes 11 to 13 minutes because gremlins
measures the coverage of the whole module. 100% on five operators is not a proof of anything
beyond those operators.

## The sine network

`examples/sin_mlp.lox` and `cmd/interpretator/testdata/sin_mlp.src`: `1 -> 16 -> tanh -> 16 ->
tanh -> 1`, 64 points of sin on [−π, π], mean squared error, plain gradient descent with a
functional update (`(w - lr * w.grad).detach()`), learning rate 0.15, **4,000 training steps**.
Sine is a Taylor series built with `reduce`, because Lox has no `sin`.

| | |
|---|---|
| initial loss | 0.8598 |
| **final loss** | **0.00101** (about 850 times smaller) |
| prediction at π/2 | within 0.018 of 1 |
| prediction at 0 | within 0.0051 of 0 |
| largest error on 25 points in [−3, 3] | 0.057 |
| golden program, binary, 3 runs | 1.04 s, 0.63 s, 0.73 s |
| demo, binary, 2 runs | 0.62 s, 0.63 s |
| end-to-end test of `sin_mlp` with `-race` | 1.46 s (whole end-to-end suite 2.80 s) |

The golden output has eleven lines, each `true`, and never prints a raw float. Hyperparameters
were chosen by running: learning rate 0.3 overflows, 0.1 for 3,000 steps leaves a largest error
of 0.17 (above the 0.15 threshold), 0.1, 0.15 and 0.2 for 4,000 steps would all pass the thresholds, and 0.15 (the
largest margin on the tightest threshold) was kept. Timings are from a Windows 11 development machine, not from CI.

## What did not go as asked

- **No CI run on red commits** (see above). The brief asked for the failing test alone, pushed
  so that CI shows red. The commits were pushed, but the workflow does not run on branch
  pushes, so there is nothing to link. The local check is real but is not CI.
- **Three refactorings in #28 were made while a red test was waiting** (the resolver and
  evaluator preparations before the list code). No previously green test changed, but the better
  order is refactor on green, then add the red test.
- **Tests green on arrival**: not every behaviour was red first. The ones that were not are the
  characterization tests of `Backward`'s reset, `Detach` and the long chain, the pin of `randn`'s
  first numbers, `FuzzTensorBackward`, the `tensors` and `tensor_errors` golden files, the fuzz
  seeds, and the mutation-killing rows. Each says "green on arrival" in its message.
- **Two statements that were wrong at the time.** The description of #31 says a tensor of a
  million numbers built from lists is not tested at Lox level; it is (`tensor(range(1000).map(...))`
  in `TestInterpretTensorConstruction`). The description of #33 named a private notes file; I
  edited it out of the description.
- **Decisions I took where the ADR was silent, instead of stopping to ask.** (1) `sin` is a Taylor
  series written in Lox rather than a new native, to avoid a language feature nobody asked for.
  (2) `autograd.Tensor.GradTensor()` was added, which ADR-043 does not name, so that `t.grad` has
  no error branch no program can reach (red/green pair `5454b21` and `edca242`). (3) `linspace`
  reuses the 1,000,000 ceiling of `range`. (4) The shape of the sine network and its
  hyperparameters. None changes a rule of the language; each is easy to reverse.
- **The commands behind `make test` and `make lint`** were run directly, because `make` is not
  installed on this machine: `go vet ./...`, `go test -race -cover ./...`, `golangci-lint run ./...`
  (v2.13.2) and a gofmt check. CI, which runs the same, was green on every pull request.
- **Mutation testing**: the first attempt aborted on a bad exclusion pattern and produced no
  numbers; the numbers above are from the second run, which also scanned a leftover
  git worktree inside the repository folder (261 mutants, all "not covered", excluded from the table);
  the "after" run excluded that folder.
- **Not done**: `docs/metrics.md` (weekly coverage) and `docs/review-log.md` were not created,
  because no review took place; `docs/journal.md`, the repository's existing log, was not
  updated, and the new `docs/session-log.md` and `docs/testing-log.md` hold this work instead.
  There is no test that swaps `Tanh` for another subclass to show substitutability; the concepts
  map says only that the program runs with the two subclasses it has.
