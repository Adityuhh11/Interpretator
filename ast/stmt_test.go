package ast_test

import (
	"testing"

	"github.com/Adityuhh11/Interpretator/ast"
)

// The name "init" is part of the language (ast.InitializerName). The interpreter
// and the resolver both ask whether a method has it, so the question is answered
// once, here. It only looks at the name: whether the function is a method of a
// class, and so really an initializer, is for the caller to know.
func TestFunctionStmtHasInitializerName(t *testing.T) {
	tests := []struct {
		name     string
		function *ast.FunctionStmt
		want     bool
	}{
		{name: "given the name init, is true", function: &ast.FunctionStmt{Name: identifier("init")}, want: true},
		{name: "given another name, is false", function: &ast.FunctionStmt{Name: identifier("cook")}, want: false},
		{name: "given the name in other case, is false because names are case sensitive", function: &ast.FunctionStmt{Name: identifier("Init")}, want: false},
		{name: "given a name that only starts with init, is false", function: &ast.FunctionStmt{Name: identifier("initialize")}, want: false},
		{name: "given an empty name, is false", function: &ast.FunctionStmt{}, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.function.HasInitializerName(); got != tt.want {
				t.Errorf("HasInitializerName() = %v, want %v", got, tt.want)
			}
		})
	}
}
