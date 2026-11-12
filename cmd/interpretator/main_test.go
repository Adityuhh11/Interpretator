package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeScript creates a real file in a per-test temp directory (removed by the
// testing package) and returns its path.
func writeScript(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "script.src")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("writing script: %v", err)
	}
	return path
}

// Exercise 4.11. The stdin is a fake (strings.Reader) and stdout and stderr are
// spies (bytes.Buffer) that record what run wrote, so no real console is used.
func TestRun(t *testing.T) {
	tests := []struct {
		name       string
		args       func(t *testing.T) []string
		stdin      string
		wantCode   int
		wantStdout string
		wantStderr string
	}{
		{
			name:       "given no arguments, evaluates stdin and prints the result",
			args:       func(*testing.T) []string { return nil },
			stdin:      "1 + 2 * 3",
			wantCode:   exitOK,
			wantStdout: "7\n",
		},
		{
			name:       "given a script path, evaluates that file and ignores stdin",
			args:       func(t *testing.T) []string { return []string{writeScript(t, "(1 + 2) * 3")} },
			stdin:      "@",
			wantCode:   exitOK,
			wantStdout: "9\n",
		},
		{
			name:       "given string concatenation, prints the joined text without quotes",
			args:       func(*testing.T) []string { return nil },
			stdin:      `"con" + "cat"`,
			wantCode:   exitOK,
			wantStdout: "concat\n",
		},
		{
			name:       "given a fraction, prints it without an exponent",
			args:       func(*testing.T) []string { return nil },
			stdin:      "7 / 2",
			wantCode:   exitOK,
			wantStdout: "3.5\n",
		},
		{
			name:       "given nil, prints nil",
			args:       func(*testing.T) []string { return nil },
			stdin:      "nil",
			wantCode:   exitOK,
			wantStdout: "nil\n",
		},
		{
			name:       "given a division by zero, reports it on stderr, prints no result and exits 70",
			args:       func(*testing.T) []string { return nil },
			stdin:      "1 / 0",
			wantCode:   exitRuntimeError,
			wantStderr: "1:3 Runtime error at '/': Division by zero.\n",
		},
		{
			name:       "given a type error, reports it with its position on stderr and exits 70",
			args:       func(*testing.T) []string { return nil },
			stdin:      `-"a"`,
			wantCode:   exitRuntimeError,
			wantStderr: "1:1 Runtime error at '-': Operand must be a number.\n",
		},
		{
			name:       "given empty source, reports expected expression on stderr and exits 65",
			args:       func(*testing.T) []string { return nil },
			stdin:      "",
			wantCode:   exitDataError,
			wantStderr: "1:1 Error at end: Expect expression.\n",
		},
		{
			name:       "given a syntax error, reports it with its position on stderr, prints no tree and exits 65",
			args:       func(*testing.T) []string { return nil },
			stdin:      "(1 +",
			wantCode:   exitDataError,
			wantStderr: "1:5 Error at end: Expect expression.\n",
		},
		{
			name:       "given source with scan errors, reports them on stderr, skips parsing and exits 65",
			args:       func(*testing.T) []string { return nil },
			stdin:      "(@#",
			wantCode:   exitDataError,
			wantStderr: "1:2 Error: Unexpected character.\n1:3 Error: Unexpected character.\n",
		},
		{
			name:       "given two arguments, prints usage on stderr and exits 64",
			args:       func(*testing.T) []string { return []string{"a.src", "b.src"} },
			wantCode:   exitUsage,
			wantStderr: "Usage: interpretator [script]\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer

			gotCode := run(tt.args(t), strings.NewReader(tt.stdin), &stdout, &stderr)

			if gotCode != tt.wantCode {
				t.Errorf("exit code = %d, want %d", gotCode, tt.wantCode)
			}
			if stdout.String() != tt.wantStdout {
				t.Errorf("stdout = %q, want %q", stdout.String(), tt.wantStdout)
			}
			if stderr.String() != tt.wantStderr {
				t.Errorf("stderr = %q, want %q", stderr.String(), tt.wantStderr)
			}
		})
	}
}

// Exercise 4.11. The exact wording of a missing-file error comes from the
// operating system, so this case checks the exit code, the path and that
// nothing was printed to stdout.
func TestRunMissingScriptFile(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "does-not-exist.src")
	var stdout, stderr bytes.Buffer

	gotCode := run([]string{missing}, strings.NewReader(""), &stdout, &stderr)

	if gotCode != exitNoInput {
		t.Errorf("exit code = %d, want %d", gotCode, exitNoInput)
	}
	if stdout.Len() != 0 {
		t.Errorf("stdout = %q, want empty", stdout.String())
	}
	if !strings.Contains(stderr.String(), "does-not-exist.src") {
		t.Errorf("stderr = %q, want it to name the missing file", stderr.String())
	}
}
