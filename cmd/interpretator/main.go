package main

import (
	"fmt"
	"io"
	"os"
	"time"

	"github.com/Adityuhh11/Interpretator/ast"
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

	statements, locals, err := analyze(source)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitDataError
	}

	if err := eval.NewInterpreter(stdout, time.Now).Interpret(statements, locals); err != nil {
		// A *eval.RuntimeError or a failed write to stdout (ADR-018); both mean exit 70.
		fmt.Fprintln(stderr, err)
		return exitRuntimeError
	}
	return exitOK
}

// analyze is every stage that only reads the program: scan, parse, resolve. Any
// error it returns is a mistake in the source, so the caller exits with
// exitDataError and the program is not run. A stage runs only if the one before
// it succeeded, because its input cannot be trusted otherwise: the parser needs
// valid tokens and the resolver a complete tree.
func analyze(source string) ([]ast.Stmt, map[ast.Expr]int, error) {
	tokens, err := scanner.Scan(source)
	if err != nil {
		return nil, nil, err
	}
	statements, err := parser.Parse(tokens)
	if err != nil {
		return nil, nil, err
	}
	locals, err := resolver.Resolve(statements)
	if err != nil {
		return nil, nil, err
	}
	return statements, locals, nil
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
