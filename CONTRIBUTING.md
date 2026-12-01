# Contributing to Interpretator

Interpretator is a small project with one maintainer. A few short rules keep your time well spent.

## Ways to help

- Report a program that crashes the interpreter or prints a wrong result.
- Fix a README line or a doc that no longer matches the code.
- Fix a bug or add a language feature, after the step below.

## Open an issue first

Say what you want to change and why, and wait for a "yes" before you spend time on it.
Typos and one-line fixes are the exception: send those straight away.

## Set up

You need Go 1.27 or newer.

```sh
make build
make test
make lint
```

## Make the change

- Branch from `main`. One thing per pull request, in small commits: `<gitmoji> type(scope): summary`.
- Fix a bug test-first. Keep refactoring commits apart from behaviour changes.
- In short: one package does one job and imports only earlier stages of the pipeline, user mistakes are errors with line and column,
  comments say why, standard library only. The full list is in [`AGENTS.md`](AGENTS.md).

## Using AI tools

Allowed. You are the author: you have read and run every line and can answer the review.
Say in the pull request when an assistant wrote a large part. No unrequested sweeps across files.

## Send the pull request

CI must pass. A review asking for changes is normal, not a rejection.
