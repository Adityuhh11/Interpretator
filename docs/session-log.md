# Session log

One short paragraph per work session: what was built, which mistakes were made, what was
learned. The decisions behind the code are in [decisions](decisions/), the evidence for the
tests in [testing-log.md](testing-log.md), and the refactorings in
[refactoring-log.md](refactoring-log.md).

## 2026-12-02

Built, in seven pull requests that each merged green: scalar automatic differentiation
(#24, ADR-039), anonymous functions (#27, ADR-041), immutable lists with `map`, `filter` and
`reduce` (#28, ADR-042), the decision for tensors (#29, ADR-043, no code), `autograd.Tensor`
with broadcasting, matrix product and a backward pass (#30), tensors and the `@` operator in
Lox (#31), and a neural network written in Lox that learns sin(x) (#32). Mistakes and what they
taught: the expected line and column in several red tests were wrong (a parser parameter limit,
a nested list, lambda errors) and were found only when the green code ran, so a red test that
fails for the right reason has to be checked by reading the failure, not only by seeing it fail;
a first parser rule for lambdas would have broken the existing "Expect function name." errors,
so the rule became "`fun` followed by `(`" and ADR-041 was updated to say so; a test of
the two-layer gradient multiplied by a constant zero matrix and passed trivially, which a
finite-difference oracle cannot notice by itself (the case now uses a real weight matrix); the
200,000-node chain test cannot tell an iterative graph walk from a recursive one because Go
grows its stack, so it pins that deep chains work and does not prove the walk is iterative;
three refactoring commits in #28 were made while a red test for the same feature was still
failing, which is the wrong order (refactor on green, then add the red test); and red commits
pushed to a branch before its pull request existed never got a CI run, because the workflow
runs only on pull requests and on `main`, so each red/green pair was verified locally instead.
In the sine network, a first learning rate of 0.3 overflowed, 0.1 for 3,000 steps left a
largest error of 0.17 above the 0.15 threshold, and zero biases made the network an odd
function so that "prediction at 0 is near 0" held by construction; the shipped run uses 0.15,
4,000 steps and small random biases. Mutation testing with gremlins found three real survivors
in `eval/tensor.go` (an empty first row in `tensor()`, and the exact one-million-number
boundary of `randn` for rows and columns), all killed with new rows.
