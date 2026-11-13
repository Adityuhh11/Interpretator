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

// Exercise 8.12
func TestEnclosedEnvironmentGet(t *testing.T) {
	tests := []struct {
		name  string
		setup func() *eval.Environment
		get   string
		want  any
	}{
		{
			name: "given a name only the outer scope defines, finds it from the inner scope",
			setup: func() *eval.Environment {
				outer := eval.NewEnvironment()
				outer.Define("a", 1.0)
				return eval.NewEnclosedEnvironment(outer)
			},
			get:  "a",
			want: 1.0,
		},
		{
			name: "given a name both scopes define, the inner value shadows the outer one",
			setup: func() *eval.Environment {
				outer := eval.NewEnvironment()
				outer.Define("a", "outer")
				inner := eval.NewEnclosedEnvironment(outer)
				inner.Define("a", "inner")
				return inner
			},
			get:  "a",
			want: "inner",
		},
		{
			name: "given three nested scopes, finds a name defined two levels out",
			setup: func() *eval.Environment {
				global := eval.NewEnvironment()
				global.Define("a", "global")
				middle := eval.NewEnclosedEnvironment(global)
				return eval.NewEnclosedEnvironment(middle)
			},
			get:  "a",
			want: "global",
		},
		{
			name: "given a name defined as nil in the inner scope, the nil shadows the outer value",
			setup: func() *eval.Environment {
				outer := eval.NewEnvironment()
				outer.Define("a", 1.0)
				inner := eval.NewEnclosedEnvironment(outer)
				inner.Define("a", nil)
				return inner
			},
			get:  "a",
			want: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.setup().Get(name(tt.get))

			if err != nil {
				t.Fatalf("Get(%q) error: %v", tt.get, err)
			}
			if got != tt.want {
				t.Errorf("Get(%q) = %#v, want %#v", tt.get, got, tt.want)
			}
		})
	}
}

// Exercise 8.12
func TestEnclosedEnvironmentIsolation(t *testing.T) {
	outer := eval.NewEnvironment()
	inner := eval.NewEnclosedEnvironment(outer)

	inner.Define("a", 1.0)

	if _, err := outer.Get(name("a")); err == nil {
		t.Error("outer.Get found a variable defined in the inner scope, want it undefined")
	}
}

// Exercise 8.12
func TestEnclosedEnvironmentShadowingKeepsOuterValue(t *testing.T) {
	outer := eval.NewEnvironment()
	outer.Define("a", "outer")
	inner := eval.NewEnclosedEnvironment(outer)

	inner.Define("a", "inner")

	got, _ := outer.Get(name("a"))
	if got != "outer" {
		t.Errorf("outer a = %#v, want \"outer\"", got)
	}
}

// Exercise 8.12
func TestEnclosedEnvironmentAssign(t *testing.T) {
	tests := []struct {
		name      string
		shadow    bool
		wantOuter any
		wantInner any
	}{
		{name: "given no shadowing, assigning in the inner scope changes the outer variable", shadow: false, wantOuter: "new", wantInner: "new"},
		{name: "given shadowing, assigning in the inner scope changes only the inner variable", shadow: true, wantOuter: "old", wantInner: "new"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			outer := eval.NewEnvironment()
			outer.Define("a", "old")
			inner := eval.NewEnclosedEnvironment(outer)
			if tt.shadow {
				inner.Define("a", "old")
			}

			err := inner.Assign(name("a"), "new")

			if err != nil {
				t.Fatalf("Assign error: %v", err)
			}
			if got, _ := outer.Get(name("a")); got != tt.wantOuter {
				t.Errorf("outer a = %#v, want %#v", got, tt.wantOuter)
			}
			if got, _ := inner.Get(name("a")); got != tt.wantInner {
				t.Errorf("inner a = %#v, want %#v", got, tt.wantInner)
			}
		})
	}
}

// Exercise 8.12
func TestEnclosedEnvironmentUndefined(t *testing.T) {
	inner := eval.NewEnclosedEnvironment(eval.NewEnvironment())
	want := "1:7 Runtime error at 'a': Undefined variable 'a'."

	_, getErr := inner.Get(name("a"))
	assignErr := inner.Assign(name("a"), 1.0)

	if getErr == nil || getErr.Error() != want {
		t.Errorf("Get error = %v, want %q", getErr, want)
	}
	if assignErr == nil || assignErr.Error() != want {
		t.Errorf("Assign error = %v, want %q", assignErr, want)
	}
}
