package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func buildBinary(t *testing.T) string {
	t.Helper()
	name := "interpretator"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	path := filepath.Join(t.TempDir(), name)
	if output, err := exec.Command("go", "build", "-o", path, ".").CombinedOutput(); err != nil {
		t.Fatalf("go build failed: %v\n%s", err, output)
	}
	return path
}

func runBinary(t *testing.T, binary string, args ...string) (stdout, stderr string, exitCode int) {
	t.Helper()
	command := exec.Command(binary, args...)
	var out, errOut bytes.Buffer
	command.Stdout = &out
	command.Stderr = &errOut

	err := command.Run()

	if exitError, isExitError := errors.AsType[*exec.ExitError](err); isExitError {
		exitCode = exitError.ExitCode()
	} else if err != nil {
		t.Fatalf("running %s failed: %v", binary, err)
	}
	return out.String(), errOut.String(), exitCode
}

func readGolden(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading golden file: %v", err)
	}
	return strings.ReplaceAll(string(data), "\r\n", "\n")
}

func TestEndToEnd(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the binary; skipped with -short")
	}
	binary := buildBinary(t)

	tests := []struct {
		name       string
		wantCode   int
		wantStderr string
	}{
		{name: "arithmetic", wantCode: exitOK},
		{name: "variables", wantCode: exitOK},
		{name: "scopes", wantCode: exitOK},
		{name: "control_flow", wantCode: exitOK},
		{name: "fibonacci", wantCode: exitOK},
		{name: "functions", wantCode: exitOK},
		{name: "closures", wantCode: exitOK},
		{name: "lambdas", wantCode: exitOK},
		{name: "lists", wantCode: exitOK},
		{name: "tensors", wantCode: exitOK},
		{name: "sin_mlp", wantCode: exitOK},
		{name: "native", wantCode: exitOK},
		{name: "autograd", wantCode: exitOK},
		{name: "neuron", wantCode: exitOK},
		{
			name:       "backward_on_number",
			wantCode:   exitRuntimeError,
			wantStderr: "3:3 Runtime error at 'backward': Only instances have properties.\n",
		},
		{name: "scope_fix", wantCode: exitOK},
		{name: "classes", wantCode: exitOK},
		{name: "bound_methods", wantCode: exitOK},
		{name: "inheritance", wantCode: exitOK},
		{name: "super_chain", wantCode: exitOK},
		{
			name:       "inheritance_runtime_errors",
			wantCode:   exitRuntimeError,
			wantStderr: "10:11 Runtime error at 'wave': Undefined property 'wave'.\n",
		},
		{
			name:       "superclass_not_a_class",
			wantCode:   exitRuntimeError,
			wantStderr: "3:18 Runtime error at 'NotAClass': Superclass must be a class.\n",
		},
		{
			name:     "inheritance_resolution_errors",
			wantCode: exitDataError,
			wantStderr: "1:14 Error at 'Oops': A class can't inherit from itself.\n" +
				"5:5 Error at 'super': Can't use 'super' in a class with no superclass.\n" +
				"9:1 Error at 'super': Can't use 'super' outside of a class.\n" +
				"12:17 Error at 'Local': A class can't inherit from itself.\n",
		},
		{
			name:       "class_runtime_errors",
			wantCode:   exitRuntimeError,
			wantStderr: "8:11 Runtime error at 'age': Undefined property 'age'.\n",
		},
		{
			name:     "class_resolution_errors",
			wantCode: exitDataError,
			wantStderr: "2:7 Error at 'this': Can't use 'this' outside of a class.\n" +
				"5:5 Error at 'return': Can't return a value from an initializer.\n" +
				"10:9 Error at 'B': Already a variable with this name in this scope.\n",
		},
		{
			name:     "resolution_errors",
			wantCode: exitDataError,
			wantStderr: "3:11 Error at 'a': Can't read local variable in its own initializer.\n" +
				"7:7 Error at 'b': Already a variable with this name in this scope.\n" +
				"9:1 Error at 'return': Can't return from top-level code.\n",
		},
		{
			name:       "wrong_arity",
			wantCode:   exitRuntimeError,
			wantStderr: "5:12 Runtime error at ')': Expected 2 arguments but got 1.\n",
		},
		{
			name:       "stack_overflow",
			wantCode:   exitRuntimeError,
			wantStderr: "3:11 Runtime error at ')': Stack overflow.\n",
		},
		{
			name:       "top_level_return",
			wantCode:   exitDataError,
			wantStderr: "2:1 Error at 'return': Can't return from top-level code.\n",
		},
		{
			name:       "function_errors",
			wantCode:   exitDataError,
			wantStderr: "1:5 Error at '1': Expect function name.\n2:9 Error at ')': Expect parameter name.\n",
		},
		{
			name:       "loop_error",
			wantCode:   exitRuntimeError,
			wantStderr: "3:21 Runtime error at '-': Operand must be a number.\n",
		},
		{
			name:       "control_flow_errors",
			wantCode:   exitDataError,
			wantStderr: "1:10 Error at 'print': Expect ')' after if condition.\n2:15 Error at 'var': Expect expression.\n",
		},
		{
			name:       "remainder",
			wantCode:   exitRuntimeError,
			wantStderr: "12:9 Runtime error at '%': Division by zero.\n",
		},
		{
			name:       "list_errors",
			wantCode:   exitRuntimeError,
			wantStderr: "4:9 Runtime error at '[': Index 3 is out of range for a list of length 3.\n",
		},
		{
			name:       "tensor_errors",
			wantCode:   exitRuntimeError,
			wantStderr: "3:9 Runtime error at '@': Shapes 2x3 and 2x3 can't be multiplied.\n",
		},
		{
			name:       "list_syntax_errors",
			wantCode:   exitDataError,
			wantStderr: "2:7 Error at '=': Lists are immutable.\n3:10 Error at ']': Expect expression.\n",
		},
		{
			name:       "runtime_error",
			wantCode:   exitRuntimeError,
			wantStderr: "2:7 Runtime error at '-': Operand must be a number.\n",
		},
		{
			name:       "syntax_errors",
			wantCode:   exitDataError,
			wantStderr: "1:4 Error at ';': Expect variable name.\n2:10 Error at ';': Expect expression.\n",
		},
	}

	for _, tt := range tests {
		t.Run("given "+tt.name+".src, prints the golden output", func(t *testing.T) {
			source := filepath.Join("testdata", tt.name+".src")
			wantStdout := readGolden(t, filepath.Join("testdata", tt.name+".out"))

			stdout, stderr, code := runBinary(t, binary, source)

			if code != tt.wantCode {
				t.Errorf("exit code = %d, want %d", code, tt.wantCode)
			}
			if stdout != wantStdout {
				t.Errorf("stdout = %q, want %q", stdout, wantStdout)
			}
			if stderr != tt.wantStderr {
				t.Errorf("stderr = %q, want %q", stderr, tt.wantStderr)
			}
		})
	}
}

// The example is a demo, not a golden file: its numbers are for people to read. This test
// only keeps it from rotting: it must run, learn, and draw the plot.
func TestSinMlpExampleRunsAndLearns(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the binary; skipped with -short")
	}
	binary := buildBinary(t)

	stdout, stderr, code := runBinary(t, binary, filepath.Join("..", "..", "examples", "sin_mlp.lox"))

	if code != exitOK || stderr != "" {
		t.Fatalf("exit code = %d, stderr = %q, want a clean run", code, stderr)
	}
	lines := strings.Split(stdout, "\n")
	const lossLines, plotLines = 9, 15
	if got, want := len(lines), 1+lossLines+1+1+plotLines+1; got != want {
		t.Fatalf("output has %d lines, want %d: the losses, a legend and the plot", got, want)
	}
	finalLoss, err := strconv.ParseFloat(lines[lossLines], 64)
	if err != nil || finalLoss >= 0.01 {
		t.Errorf("last printed loss = %q, want a number below 0.01", lines[lossLines])
	}
}
