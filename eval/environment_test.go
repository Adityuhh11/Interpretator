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

// Exercise 8.10. Assigning never creates a variable (ADR-016).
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

// threeScopes is a chain of environments like the one three nested blocks make,
// and returns the innermost. The names are chosen so a wrong distance gives a
// different answer: "a" exists in the global and the middle scope with different
// values, "n" is defined as nil in the middle one.
//
//	inner   c = 100
//	middle  a = 10, n = nil
//	global  a = 1,  b = 2
func threeScopes() *eval.Environment {
	global := eval.NewEnvironment()
	global.Define("a", 1.0)
	global.Define("b", 2.0)
	middle := eval.NewEnclosedEnvironment(global)
	middle.Define("a", 10.0)
	middle.Define("n", nil)
	inner := eval.NewEnclosedEnvironment(middle)
	inner.Define("c", 100.0)
	return inner
}

// Exercise 11.9. GetAt goes exactly distance scopes outward and reads the name
// there. It does not search: the resolver already worked out which scope holds it.
func TestEnvironmentGetAt(t *testing.T) {
	tests := []struct {
		name     string
		distance int
		variable string
		want     any
	}{
		{name: "given distance 0, reads the scope itself", distance: 0, variable: "c", want: 100.0},
		{name: "given distance 1, reads the enclosing scope", distance: 1, variable: "a", want: 10.0},
		{name: "given distance 2, reads the global scope", distance: 2, variable: "a", want: 1.0},
		{name: "given a name only the global scope has, reads it at distance 2", distance: 2, variable: "b", want: 2.0},
		{name: "given a variable that holds nil, returns nil", distance: 1, variable: "n", want: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := threeScopes().GetAt(tt.distance, tt.variable); got != tt.want {
				t.Errorf("GetAt(%d, %q) = %v, want %v", tt.distance, tt.variable, got, tt.want)
			}
		})
	}
}

// Exercise 11.9. A distance that does not lead to the name means the resolver and
// the interpreter disagree. That is a bug in our code, not the user's program, so
// it panics instead of returning an error (ADR-030). Note the second case: "b" exists,
// but not in the scope one step out, and GetAt must not go on searching.
func TestEnvironmentAtPanicsWhenTheDistanceIsWrong(t *testing.T) {
	tests := []struct {
		name string
		call func(*eval.Environment)
	}{
		{name: "given a distance longer than the chain, GetAt panics", call: func(e *eval.Environment) { e.GetAt(3, "a") }},
		{name: "given a name missing at that distance, GetAt panics", call: func(e *eval.Environment) { e.GetAt(1, "b") }},
		{name: "given a name missing in the scope itself, GetAt panics", call: func(e *eval.Environment) { e.GetAt(0, "a") }},
		{name: "given a distance longer than the chain, AssignAt panics", call: func(e *eval.Environment) { e.AssignAt(3, "a", 0.0) }},
		{name: "given a name missing at that distance, AssignAt panics and creates nothing", call: func(e *eval.Environment) { e.AssignAt(0, "a", 0.0) }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("did not panic")
				}
			}()

			tt.call(threeScopes())
		})
	}
}

// Exercise 11.9. AssignAt changes the variable at exactly that distance and no
// other one with the same name.
func TestEnvironmentAssignAt(t *testing.T) {
	tests := []struct {
		name           string
		distance       int
		value          any
		otherDistance  int
		otherUnchanged any
	}{
		{name: "given distance 1, changes the middle a and leaves the global a", distance: 1, value: 99.0, otherDistance: 2, otherUnchanged: 1.0},
		{name: "given distance 2, changes the global a and leaves the middle a", distance: 2, value: 99.0, otherDistance: 1, otherUnchanged: 10.0},
		{name: "given the value nil, stores nil", distance: 1, value: nil, otherDistance: 2, otherUnchanged: 1.0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			environment := threeScopes()

			environment.AssignAt(tt.distance, "a", tt.value)

			if got := environment.GetAt(tt.distance, "a"); got != tt.value {
				t.Errorf("after AssignAt(%d, \"a\", %v), GetAt = %v", tt.distance, tt.value, got)
			}
			if got := environment.GetAt(tt.otherDistance, "a"); got != tt.otherUnchanged {
				t.Errorf("the a at distance %d changed to %v, want %v", tt.otherDistance, got, tt.otherUnchanged)
			}
		})
	}
}
