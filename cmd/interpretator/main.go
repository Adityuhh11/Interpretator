// Command interpretator runs a Lox program from a file, or from stdin when no
// file is given, and reports the outcome through its exit code.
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

// Exit codes follow the BSD sysexits convention, as in the book.
const (
	exitOK        = 0
	exitUsage     = 64
	exitDataError = 65
	exitNoInput   = 66

	exitRuntimeError = 70
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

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
		fmt.Fprintln(stderr, err)
		return exitRuntimeError
	}
	return exitOK
}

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
