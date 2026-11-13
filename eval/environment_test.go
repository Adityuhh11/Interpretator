package eval_test

import (
	"testing"

	"github.com/Adityuhh11/Interpretator/eval"
	"github.com/Adityuhh11/Interpretator/token"
)

func name(lexeme string) token.Token {
	return token.Token{Type: token.Identifier, Lexeme: lexeme, Line: 1, Column: 7}
}

// Exercise 8.6
func TestEnvironmentGet(t *testing.T) {
	tests := []struct {
		name  string
		setup func(*eval.Environment)
		get   string
		want  any
	}{
		{
			name:  "given a defined number, returns it",
			setup: func(e *eval.Environment) { e.Define("a", 1.0) },
			get:   "a",
			want:  1.0,
		},
		{
			name:  "given a defined string, returns it",
			setup: func(e *eval.Environment) { e.Define("a", "hi") },
			get:   "a",
			want:  "hi",
		},
		{
			name:  "given a variable defined as nil, returns nil without an error",
			setup: func(e *eval.Environment) { e.Define("a", nil) },
			get:   "a",
			want:  nil,
		},
		{
			name:  "given a name defined twice, returns the latest value",
			setup: func(e *eval.Environment) { e.Define("a", 1.0); e.Define("a", 2.0) },
			get:   "a",
			want:  2.0,
		},
		{
			name:  "given two variables, returns the one asked for",
			setup: func(e *eval.Environment) { e.Define("a", 1.0); e.Define("b", 2.0) },
			get:   "b",
			want:  2.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			environment := eval.NewEnvironment()
			tt.setup(environment)

			got, err := environment.Get(name(tt.get))

			if err != nil {
				t.Fatalf("Get(%q) error: %v", tt.get, err)
			}
			if got != tt.want {
				t.Errorf("Get(%q) = %#v, want %#v", tt.get, got, tt.want)
			}
		})
	}
}

// Exercise 8.6
func TestEnvironmentGetUndefined(t *testing.T) {
	tests := []struct {
		name  string
		setup func(*eval.Environment)
		get   string
		want  string
	}{
		{
			name:  "given an empty environment, reports the name and its position",
			setup: func(*eval.Environment) {},
			get:   "a",
			want:  "1:7 Runtime error at 'a': Undefined variable 'a'.",
		},
		{
			name:  "given only other variables, reports the missing name",
			setup: func(e *eval.Environment) { e.Define("a", 1.0) },
			get:   "b",
			want:  "1:7 Runtime error at 'b': Undefined variable 'b'.",
		},
		{
			name:  "given a name that differs only in case, treats it as another variable",
			setup: func(e *eval.Environment) { e.Define("a", 1.0) },
			get:   "A",
			want:  "1:7 Runtime error at 'A': Undefined variable 'A'.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			environment := eval.NewEnvironment()
			tt.setup(environment)

			got, err := environment.Get(name(tt.get))

			if err == nil {
				t.Fatalf("Get(%q) = %#v, want error %q", tt.get, got, tt.want)
			}
			if err.Error() != tt.want {
				t.Errorf("Get(%q) error = %q, want %q", tt.get, err.Error(), tt.want)
			}
		})
	}
}

// Exercise 8.10
func TestEnvironmentAssign(t *testing.T) {
	environment := eval.NewEnvironment()
	environment.Define("a", 1.0)

	err := environment.Assign(name("a"), 2.0)

	if err != nil {
		t.Fatalf("Assign error: %v", err)
	}
	got, _ := environment.Get(name("a"))
	if got != 2.0 {
		t.Errorf("Get after Assign = %#v, want 2", got)
	}
}

// Exercise 8.10. Assigning never creates a variable (D30).
func TestEnvironmentAssignUndefined(t *testing.T) {
	environment := eval.NewEnvironment()

	err := environment.Assign(name("a"), 1.0)

	want := "1:7 Runtime error at 'a': Undefined variable 'a'."
	if err == nil || err.Error() != want {
		t.Fatalf("Assign error = %v, want %q", err, want)
	}
	if _, err := environment.Get(name("a")); err == nil {
		t.Error("Get after a failed Assign found a variable, want it to stay undefined")
	}
}
