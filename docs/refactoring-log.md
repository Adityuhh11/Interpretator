# Refactoring log

Every refactoring in the project, oldest first. Smells and refactorings use the
names from Fowler's *Refactoring* (2nd ed.). "Before → after" are the commits on
either side of the change; the tests named were green on both. The longer story of
each row is in the [journal](journal.md) under the same date.

The workflow is the same in every row:

1. The behaviour is pinned by tests that already pass (or are added first, in their own commit).
2. One smell is removed in one commit. Behaviour and what the tests assert stay the same; when an API changes, the test call sites move with it.
3. The tests are checked by breaking the new code on purpose (a mutation check), so a green run means something.
4. A bug found on the way is a behaviour change, so it gets its own `fix` commit with its own test.

| Date | Smell | Refactoring | Before → after | Protected by |
|---|---|---|---|---|
| 2026-11-03 | Complicated boolean return in `isAlpha` | Simplify conditional (return the condition) | `3b4c1f9` → `e82df90` | `TestScanIdentifiers`, `TestScanNumbers` |
| 2026-11-10 | Duplicated Code: four binary precedence rules were the same 12 lines | Extract Function, then Parameterize Function: `leftAssociative` | `a662f68` → `97855d5` | parser precedence and associativity tests, `FuzzParse` |
| 2026-11-10 | Duplicated Code in tests: two identical case types | Combine into one `parseCase` | `97855d5` → `3f2f4d0` | the whole parser suite |
| 2026-11-13 | Long Function (`evaluateBinary`, ~95 lines) and Duplicated Code (number check six times) | Extract Function and Parameterize Function: `arithmetic`, `divide`, `compare`, `add` | `7d6e1d5`, `5a3564b`, `061fe50` | binary operator tests, `FuzzEvaluate`; coverage 98.6 % → 100 % |
| 2026-11-13 | Duplicated Code in tests: one error message in four tests | Extract Variable (a shared constant) | `096ad8b` | the eval suite |
| 2026-11-13 | (forced by the next feature) `Evaluate` needs the environment | Move Function onto `Interpreter` | `f02ff10` | all eval tests, `FuzzEvaluate` |
| 2026-11-13 | Duplicated Code: "expression then `;`" in two statement rules | Extract Function: `expressionThenSemicolon` | `571f6ed` | `TestParsePrintStatement`, `TestParseStatementErrors` |
| 2026-11-13 | Long Function: `execute` with `print` and `var` inline | Extract Function: `executePrint`, `executeVar` | `2cf3f72` | `TestInterpretPrint`, `TestInterpretVariables` |
| 2026-11-26 | Duplicated Code: `or` and `and` copied the `leftAssociative` loop | Parameterize Function: a `nodeBuilder` argument | `5b605c8` → `af72de7` | `TestParseLogical*`, `TestParsePrecedence` |
| 2026-11-27 | Duplicated Code in tests: six "failure then second program" tests | Parameterize Function: one table-driven test | `9f22828` → `d018cff` | the new test, mutation-checked (5 cases fail without the deferred restore) |
| 2026-11-27 | Duplicated Code: the over-limit report in `finishCall` and `parameters` | Extract Function: `reportIfAtLimit` | `d018cff` → `33822f3` | argument and parameter limit tests |
| 2026-11-27 | Long Function: `evaluateCall` did four jobs | Extract Function: `evaluateArguments` | `33822f3` → `8b6e15f` | `TestInterpretCall*`, evaluation order tests |
| 2026-11-27 | Dead Code: top-level `return` conversion the resolver now prevents | Remove Dead Code | `d5fa24c` → `f0f51e7` | `TestResolveReturnOutsideAFunction`, end-to-end `top_level_return` |
| 2026-11-27 | Duplicated Code: "no scope, else the last one" three times | Extract Function: `innermostScope` | `5144333` → `f61c13d` | the `TestResolve*` tables |
| 2026-11-27 | Duplicated Code and Long Function: three copies of "print error, exit 65" in `run` | Extract Function: `analyze` | `f61c13d` → `65e78a7` | `TestRun`, `TestEndToEnd` |
| 2026-11-28 | (preparatory) the function rule was about to be copied for methods | Parameterize Function: `function(kind)` | `c2c01af` → `5b55e28` | `TestParseFunction*` |
| 2026-11-28 | Primitive Obsession: a bool `insideFunction` that needed more states | Replace Type Code: `functionKind` | `57a3849` → `0d41e90` | `TestResolveReturnOutsideAFunction`, depth tables |
| 2026-11-29 | (preparatory) `lookUpVariable` only took a `*ast.Variable`, `this` needed it too | Change Function Declaration | `3fb8a5a` → `f00af0f` | `TestInterpret*` for variables and closures |
| 2026-11-29 | Magic Literal: `"this"` spelled four times across two packages | Replace Magic Literal: `ast.ThisName` | `9ea1604` → `6e2fa2e` | initializer tests |
| 2026-11-29 | Duplicated Code: two branches returned `this` in `Function.Call` | Consolidate Duplicate Conditional Fragments | `6e2fa2e` → `5d0547f` | `TestInterpretInitializer*`, mutation-checked |
| 2026-11-29 | Long Function: `resolveClass` tested the superclass three times | Extract Function: `resolveSuperclass`, `resolveMethods` | `7ed8089` → `228f8cf` | `TestResolveSuper*`, `TestInterpretSuper`, mutation-checked |
| 2026-11-29 | Duplicated Code: "Undefined property" message built twice | Extract Function: `undefinedProperty` | `228f8cf` → `5fd3efc` | property and `super` tests |
| 2026-11-29 | Duplicated Code: `== ast.InitializerName` twice | Extract Function: `HasInitializerName` | `5fd3efc` → `7cc06b2` | its own new test |
| 2026-11-29 | Large Class in tests: `interpreter_test.go` at 1564 lines | Move Function into `class_test.go` and `function_test.go` | `7cc06b2` → `fe06e74` → `0ad1e3b` | same number of tests before and after |
| 2026-11-30 | Long Function found by `funlen`, Duplicated Code: four one-or-two-character operators | Extract Function: `addPairOrSingle` | `d42be3c` → `6507458` | `TestScanOperators`, mutation-checked (6 fail) |
| 2026-11-30 | Long Function: ten switch cases that differ only in data | Substitute Algorithm: the `singleCharacterTokens` table | `6507458` → `807fa44` | `TestScanSingleCharacterTokens`, `FuzzScan` |
| 2026-11-30 | Long Function found by `funlen`: `resolveExpression` | Extract Function: `resolveThis`, `resolveSuper` | `807fa44` → `9555076` | `TestResolveThis*`, `TestResolveSuper*`, mutation-checked (18 fail) |
| 2026-11-30 | Comments that point nowhere: 39 references to planning ids not in the repository | Rename the references to the committed ADRs | `0392f79` → `46fca6f` | comments only; the full suite |
| 2026-11-30 | Comments (as deodorant): 1,459 comment lines, most restating the code or the book | Remove Comments; keep 13 one-liners for Go traps, hidden coupling and limits | `627e178` → `5f0b7dc` | the full suite, coverage unchanged |
| 2026-11-30 | Duplicated Code: the newline bookkeeping in `scanToken` and `scanString`, first logged as a known smell on 2026-10-27 | Extract Function: `startNewLine`, called after the `\n` is consumed in both places | `37bae96` → `3e38b93` | `TestScanLinesAndColumnsAcrossNewlines` (pinned first in `37bae96`), `TestScanWhitespace`, `TestScanStrings`; mutation-checked (14 subtests fail) |
| 2026-12-02 | Duplicated Code: `divide` and `remainder` both checked the operands and the zero divisor | Extract Function: `divisionOperands` | `3c15fad` → `6ef92c2` | `TestEvaluateBinaryDivide*`, `TestEvaluateBinaryRemainder*`; flipping the zero check fails 41 subtests |
| 2026-12-02 | Duplicated Code: two loops over a slice of expressions (call arguments, soon list elements) | Extract Function: `resolveExpressions` | `4a45be7` → `997c36c` | the resolver's call and function tests; the new list tests were still red at this commit, because the resolver did not know lists yet, and the whole suite is green at `ae9ec01` |
| 2026-12-02 | Long Function found by `funlen`: `resolveExpression` reached 42 statements once list cases were added | Extract Function: `resolveVariable`, `resolveAssign` | `997c36c` → `133d189` | `TestResolveReadOfLocalInItsOwnInitializer`, `TestResolveAssignmentToLocalInItsOwnInitializer`, `TestResolveVariableDepth`; the suite is green at `ae9ec01` and lint reports 0 issues |
| 2026-12-02 | Mysterious Name: `evaluateArguments` was about to evaluate list elements too | Rename Function: `evaluateExpressions` | `a63d8bb` → `bef8740` | private function; the call tests (`TestInterpretCall*`) and the whole `eval` suite after `9b561b0` |
| 2026-12-02 | Duplicated Code: the "is it callable, does the arity match" check was needed by `evaluateCall` and by the list callbacks | Extract Function: `callableFor` | `c741d7f` → `4d4ca8a` | `TestInterpretCall*`, `TestInterpretFunction*`, `TestInterpretLambda*`, `TestInterpretClass*` green on both sides |
| 2026-12-02 | Duplicated Code: `Value` and `Tensor` each had the same iterative depth-first topological sort | Extract Function: generic `topologicalOrder[Node comparable]` in `autograd/graph.go` | `257f008` | `TestBackwardHandlesALongChain`, `TestTensorBackwardHandlesALongChain` and every gradient test green on both sides |

After the `funlen` refactorings the limit was made permanent: `funlen` and `gocyclo`
run in CI on every pull request (`83407cf`, `d42be3c`), so a Long Function is caught
by a tool before review.

## Bug fixes found on the way

A fix changes behaviour, so it is never part of a refactoring commit.

| Date | Bug | Found by | Commit |
|---|---|---|---|
| 2026-11-27 | Functions kept the caller's environment instead of the declaring one, so closures did not work | a closure test | `579d27e` |
| 2026-11-27 | `{var a=a=0;}` panicked: an assignment in a local's own initializer was not reported | `FuzzInterpret` | `a8ed2e2` |
