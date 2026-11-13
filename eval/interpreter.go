package eval

import (
	"fmt"
	"io"

	"github.com/Adityuhh11/Interpretator/ast"
)

// Interpreter runs statements. It owns the output stream, so a test can pass
// in a buffer instead of the real console (D29).
type Interpreter struct {
	stdout io.Writer
}

// NewInterpreter returns an Interpreter that prints to stdout.
func NewInterpreter(stdout io.Writer) *Interpreter {
	return &Interpreter{stdout: stdout}
}

// Interpret runs statements in order and stops at the first failure. What was
// printed before the failure stays printed. The error is a *RuntimeError, or the
// write error from stdout wrapped with %w (D31).
func (i *Interpreter) Interpret(statements []ast.Stmt) error {
	for _, statement := range statements {
		if err := i.execute(statement); err != nil {
			return err
		}
	}
	return nil
}

func (i *Interpreter) execute(statement ast.Stmt) error {
	switch node := statement.(type) {
	case *ast.ExpressionStmt:
		// The value is thrown away; only the effect and the error matter.
		_, err := i.Evaluate(node.Expression)
		return err
	case *ast.PrintStmt:
		value, err := i.Evaluate(node.Expression)
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintln(i.stdout, Stringify(value)); err != nil {
			return fmt.Errorf("write output: %w", err)
		}
		return nil
	default:
		// Only a bug can reach this, never the user's program. See ADR-005.
		panic(fmt.Sprintf("eval.Interpreter.execute: unknown statement %T", statement))
	}
}
