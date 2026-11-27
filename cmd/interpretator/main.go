package main

import (
	"fmt"
	"io"
	"os"
	"time"

	"github.com/Adityuhh11/Interpretator/eval"
	"github.com/Adityuhh11/Interpretator/parser"
	"github.com/Adityuhh11/Interpretator/resolver"
	"github.com/Adityuhh11/Interpretator/scanner"
)

// Exit codes follow the BSD sysexits convention used by the book.
const (
	exitOK        = 0
	exitUsage     = 64 // wrong command line
	exitDataError = 65 // the source program has errors
	exitNoInput   = 66 // the script file cannot be read

	exitRuntimeError = 70 // the program was valid but failed while running
)

// main only wires the real process to run, so run can be tested with fakes.
func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

// run is the whole program as a function: it gets its input and output as
// parameters instead of using os.Stdin/os.Stdout, so a test can pass in-memory
// fakes. It returns the exit code and never calls os.Exit itself.
func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) > 1 {
		fmt.Fprintln(stderr, "Usage: interpretator [script]")
		return exitUsage
	}

	source, err := readSource(args, stdin)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitNoInput
	}

	tokens, err := scanner.Scan(source)
	if err != nil {
		// Parsing is skipped: after scan errors the tokens cannot be trusted.
		fmt.Fprintln(stderr, err)
		return exitDataError
	}

	statements, err := parser.Parse(tokens)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitDataError
	}

	locals, err := resolver.Resolve(statements)
	if err != nil {
		// The program is not run: a resolution error is as much a mistake in the
		// source as a syntax error, found before anything executes.
		fmt.Fprintln(stderr, err)
		return exitDataError
	}

	if err := eval.NewInterpreter(stdout, time.Now).Interpret(statements, locals); err != nil {
		// A *eval.RuntimeError or a failed write to stdout (D31); both mean exit 70.
		fmt.Fprintln(stderr, err)
		return exitRuntimeError
	}
	return exitOK
}

// readSource reads the script named by the single argument, or all of stdin
// when there is no argument.
func readSource(args []string, stdin io.Reader) (string, error) {
	var data []byte
	var err error
	if len(args) == 1 {
		data, err = os.ReadFile(args[0])
	} else {
		data, err = io.ReadAll(stdin)
	}
	return string(data), err
}
