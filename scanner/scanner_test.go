package scanner_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/Adityuhh11/Interpretator/scanner"
	"github.com/Adityuhh11/Interpretator/token"
)

func tok(tokenType token.Type, lexeme string, line, column int) token.Token {
	return token.Token{Type: tokenType, Lexeme: lexeme, Line: line, Column: column}
}

func tokWithLiteral(tokenType token.Type, lexeme string, literal any, line, column int) token.Token {
	return token.Token{Type: tokenType, Lexeme: lexeme, Literal: literal, Line: line, Column: column}
}

func errorText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

type scanCase struct {
	name    string
	source  string
	want    []token.Token
	wantErr string
}

func runScanCases(t *testing.T, cases []scanCase) {
	t.Helper()
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			got, err := scanner.Scan(tt.source)
			if !slices.Equal(got, tt.want) {
				t.Errorf("tokens:\n got %v\nwant %v", got, tt.want)
			}
			if errorText(err) != tt.wantErr {
				t.Errorf("error = %q, want %q", errorText(err), tt.wantErr)
			}
		})
	}
}

// Exercise 4.3
func TestScanEmptySource(t *testing.T) {
	runScanCases(t, []scanCase{
		{
			name:   "given empty source, returns only EOF at 1:1",
			source: "",
			want:   []token.Token{tok(token.EOF, "", 1, 1)},
		},
	})
}

// Exercise 4.4
func TestScanSingleCharacterTokens(t *testing.T) {
	runScanCases(t, []scanCase{
		{"given '(', returns LEFT_PAREN", "(", []token.Token{tok(token.LeftParen, "(", 1, 1), tok(token.EOF, "", 1, 2)}, ""},
		{"given ')', returns RIGHT_PAREN", ")", []token.Token{tok(token.RightParen, ")", 1, 1), tok(token.EOF, "", 1, 2)}, ""},
		{"given '{', returns LEFT_BRACE", "{", []token.Token{tok(token.LeftBrace, "{", 1, 1), tok(token.EOF, "", 1, 2)}, ""},
		{"given '}', returns RIGHT_BRACE", "}", []token.Token{tok(token.RightBrace, "}", 1, 1), tok(token.EOF, "", 1, 2)}, ""},
		{"given ',', returns COMMA", ",", []token.Token{tok(token.Comma, ",", 1, 1), tok(token.EOF, "", 1, 2)}, ""},
		{"given '.', returns DOT", ".", []token.Token{tok(token.Dot, ".", 1, 1), tok(token.EOF, "", 1, 2)}, ""},
		{"given '-', returns MINUS", "-", []token.Token{tok(token.Minus, "-", 1, 1), tok(token.EOF, "", 1, 2)}, ""},
		{"given '+', returns PLUS", "+", []token.Token{tok(token.Plus, "+", 1, 1), tok(token.EOF, "", 1, 2)}, ""},
		{"given ';', returns SEMICOLON", ";", []token.Token{tok(token.Semicolon, ";", 1, 1), tok(token.EOF, "", 1, 2)}, ""},
		{"given '*', returns STAR", "*", []token.Token{tok(token.Star, "*", 1, 1), tok(token.EOF, "", 1, 2)}, ""},
		{
			name:   "given several characters, columns advance one per token",
			source: "(){}",
			want: []token.Token{
				tok(token.LeftParen, "(", 1, 1),
				tok(token.RightParen, ")", 1, 2),
				tok(token.LeftBrace, "{", 1, 3),
				tok(token.RightBrace, "}", 1, 4),
				tok(token.EOF, "", 1, 5),
			},
		},
	})
}

// Exercise 4.4
func TestScanUnexpectedCharacter(t *testing.T) {
	runScanCases(t, []scanCase{
		{
			name:    "given an unknown character, reports it and still returns EOF",
			source:  "@",
			want:    []token.Token{tok(token.EOF, "", 1, 2)},
			wantErr: "1:1 Error: Unexpected character.",
		},
		{
			name:    "given an unknown character before a valid one, keeps scanning",
			source:  "@(",
			want:    []token.Token{tok(token.LeftParen, "(", 1, 2), tok(token.EOF, "", 1, 3)},
			wantErr: "1:1 Error: Unexpected character.",
		},
	})
}

// Exercise 4.4
func TestScanErrorIsStructured(t *testing.T) {
	_, err := scanner.Scan("(@")

	var scanErr *scanner.Error
	if !errors.As(err, &scanErr) {
		t.Fatalf("error %v is not a *scanner.Error", err)
	}
	want := scanner.Error{Line: 1, Column: 2, Message: "Unexpected character."}
	if *scanErr != want {
		t.Errorf("error = %+v, want %+v", *scanErr, want)
	}
}

// Exercise 4.4
func TestErrorString(t *testing.T) {
	err := &scanner.Error{Line: 3, Column: 7, Message: "Boom."}

	if got, want := err.Error(), "3:7 Error: Boom."; got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
}

// Exercise 4.5
func TestScanOperators(t *testing.T) {
	runScanCases(t, []scanCase{
		{"given '!', returns BANG", "!", []token.Token{tok(token.Bang, "!", 1, 1), tok(token.EOF, "", 1, 2)}, ""},
		{"given '!=', returns BANG_EQUAL", "!=", []token.Token{tok(token.BangEqual, "!=", 1, 1), tok(token.EOF, "", 1, 3)}, ""},
		{"given '=', returns EQUAL", "=", []token.Token{tok(token.Equal, "=", 1, 1), tok(token.EOF, "", 1, 2)}, ""},
		{"given '==', returns EQUAL_EQUAL", "==", []token.Token{tok(token.EqualEqual, "==", 1, 1), tok(token.EOF, "", 1, 3)}, ""},
		{"given '<', returns LESS", "<", []token.Token{tok(token.Less, "<", 1, 1), tok(token.EOF, "", 1, 2)}, ""},
		{"given '<=', returns LESS_EQUAL", "<=", []token.Token{tok(token.LessEqual, "<=", 1, 1), tok(token.EOF, "", 1, 3)}, ""},
		{"given '>', returns GREATER", ">", []token.Token{tok(token.Greater, ">", 1, 1), tok(token.EOF, "", 1, 2)}, ""},
		{"given '>=', returns GREATER_EQUAL", ">=", []token.Token{tok(token.GreaterEqual, ">=", 1, 1), tok(token.EOF, "", 1, 3)}, ""},
		{
			name:   "given '!==', takes the longest match then starts a new token",
			source: "!==",
			want: []token.Token{
				tok(token.BangEqual, "!=", 1, 1),
				tok(token.Equal, "=", 1, 3),
				tok(token.EOF, "", 1, 4),
			},
		},
		{
			name:   "given '<' as the last character, does not read past the end",
			source: "<",
			want:   []token.Token{tok(token.Less, "<", 1, 1), tok(token.EOF, "", 1, 2)},
		},
	})
}

// Exercise 4.6
func TestScanSlashAndComments(t *testing.T) {
	runScanCases(t, []scanCase{
		{
			name:   "given a lone '/', returns SLASH",
			source: "/",
			want:   []token.Token{tok(token.Slash, "/", 1, 1), tok(token.EOF, "", 1, 2)},
		},
		{
			name:   "given '//' comment alone, produces no token",
			source: "// nothing here",
			want:   []token.Token{tok(token.EOF, "", 1, 16)},
		},
		{
			name:   "given a comment, scanning resumes on the next line",
			source: "// note\n+",
			want:   []token.Token{tok(token.Plus, "+", 2, 1), tok(token.EOF, "", 2, 2)},
		},
		{
			name:   "given code before a comment, keeps the code token",
			source: "+ // plus",
			want:   []token.Token{tok(token.Plus, "+", 1, 1), tok(token.EOF, "", 1, 10)},
		},
	})
}

// Exercise 4.6 — YOU WRITE THIS TABLE. Two starter cases are given; add the
// rest of the behaviours listed in the exercise comment in scanner.go.
func TestScanWhitespace(t *testing.T) {
	runScanCases(t, []scanCase{
		{
			name:   "given spaces between tokens, skips them and columns account for them",
			source: "( )",
			want: []token.Token{
				tok(token.LeftParen, "(", 1, 1),
				tok(token.RightParen, ")", 1, 3),
				tok(token.EOF, "", 1, 4),
			},
		},
		{
			name:   "given a newline, the next token is on line 2 at column 1",
			source: "(\n)",
			want: []token.Token{
				tok(token.LeftParen, "(", 1, 1),
				tok(token.RightParen, ")", 2, 1),
				tok(token.EOF, "", 2, 2),
			},
		},
		{
			name:   "given a tab between tokens, skips it and the column counts it as one character",
			source: "(\t)",
			want: []token.Token{
				tok(token.LeftParen, "(", 1, 1),
				tok(token.RightParen, ")", 1, 3),
				tok(token.EOF, "", 1, 4),
			},
		},
		{
			name:   "given a CRLF line ending, counts one line break not two",
			source: "(\r\n)",
			want: []token.Token{
				tok(token.LeftParen, "(", 1, 1),
				tok(token.RightParen, ")", 2, 1),
				tok(token.EOF, "", 2, 2),
			},
		},
		{
			name:   "given an empty line in the middle, the next token is two lines down",
			source: "(\n\n)",
			want: []token.Token{
				tok(token.LeftParen, "(", 1, 1),
				tok(token.RightParen, ")", 3, 1),
				tok(token.EOF, "", 3, 2),
			},
		},
		{
			name:   "given leading spaces on line 2, the column counts from the start of that line",
			source: "(\n  )",
			want: []token.Token{
				tok(token.LeftParen, "(", 1, 1),
				tok(token.RightParen, ")", 2, 3),
				tok(token.EOF, "", 2, 4),
			},
		},
		{
			name:   "given only whitespace, returns just EOF after the last space",
			source: "  ",
			want:   []token.Token{tok(token.EOF, "", 1, 3)},
		},
	})
}

// Exercise 4.7
func TestScanStrings(t *testing.T) {
	runScanCases(t, []scanCase{
		{
			name:   "given a string, literal is the text without quotes",
			source: `"hi"`,
			want: []token.Token{
				tokWithLiteral(token.String, `"hi"`, "hi", 1, 1),
				tok(token.EOF, "", 1, 5),
			},
		},
		{
			name:   "given an empty string, literal is empty but not nil",
			source: `""`,
			want: []token.Token{
				tokWithLiteral(token.String, `""`, "", 1, 1),
				tok(token.EOF, "", 1, 3),
			},
		},
		{
			name:   "given a token after a string, its column follows the closing quote",
			source: `"a"+`,
			want: []token.Token{
				tokWithLiteral(token.String, `"a"`, "a", 1, 1),
				tok(token.Plus, "+", 1, 4),
				tok(token.EOF, "", 1, 5),
			},
		},
		{
			name:   "given a multi-line string, the token starts where the quote opened and later tokens are on the right line",
			source: "\"a\nb\";",
			want: []token.Token{
				tokWithLiteral(token.String, "\"a\nb\"", "a\nb", 1, 1),
				tok(token.Semicolon, ";", 2, 3),
				tok(token.EOF, "", 2, 4),
			},
		},
		{
			name:    "given an unterminated string, reports it at the opening quote and returns EOF",
			source:  `"abc`,
			want:    []token.Token{tok(token.EOF, "", 1, 5)},
			wantErr: "1:1 Error: Unterminated string.",
		},
	})
}

// Exercise 4.8
func TestScanNumbers(t *testing.T) {
	runScanCases(t, []scanCase{
		{
			name:   "given an integer, literal is its float64 value",
			source: "123",
			want: []token.Token{
				tokWithLiteral(token.Number, "123", 123.0, 1, 1),
				tok(token.EOF, "", 1, 4),
			},
		},
		{
			name:   "given a decimal, the dot belongs to the number",
			source: "12.5",
			want: []token.Token{
				tokWithLiteral(token.Number, "12.5", 12.5, 1, 1),
				tok(token.EOF, "", 1, 5),
			},
		},
		{
			name:   "given a trailing dot, the number ends before it and the dot is its own token",
			source: "12.",
			want: []token.Token{
				tokWithLiteral(token.Number, "12", 12.0, 1, 1),
				tok(token.Dot, ".", 1, 3),
				tok(token.EOF, "", 1, 4),
			},
		},
		{
			name:   "given a leading dot, it is a DOT followed by a number",
			source: ".5",
			want: []token.Token{
				tok(token.Dot, ".", 1, 1),
				tokWithLiteral(token.Number, "5", 5.0, 1, 2),
				tok(token.EOF, "", 1, 3),
			},
		},
		{
			name:   "given two dots, the second one starts a new token",
			source: "1.2.3",
			want: []token.Token{
				tokWithLiteral(token.Number, "1.2", 1.2, 1, 1),
				tok(token.Dot, ".", 1, 4),
				tokWithLiteral(token.Number, "3", 3.0, 1, 5),
				tok(token.EOF, "", 1, 6),
			},
		},
		{
			name:   "given leading zeros, they are part of the lexeme and ignored by the value",
			source: "007",
			want: []token.Token{
				tokWithLiteral(token.Number, "007", 7.0, 1, 1),
				tok(token.EOF, "", 1, 4),
			},
		},
		{
			name:   "given a minus before a number, they are separate tokens",
			source: "-3",
			want: []token.Token{
				tok(token.Minus, "-", 1, 1),
				tokWithLiteral(token.Number, "3", 3.0, 1, 2),
				tok(token.EOF, "", 1, 3),
			},
		},
		{
			name:   "given numbers around an operator, columns follow the lexeme lengths",
			source: "12.5+3",
			want: []token.Token{
				tokWithLiteral(token.Number, "12.5", 12.5, 1, 1),
				tok(token.Plus, "+", 1, 5),
				tokWithLiteral(token.Number, "3", 3.0, 1, 6),
				tok(token.EOF, "", 1, 7),
			},
		},
		{
			name:    "given a number too large for a float64, reports it and returns EOF",
			source:  strings.Repeat("9", 400),
			want:    []token.Token{tok(token.EOF, "", 1, 401)},
			wantErr: "1:1 Error: Invalid number.",
		},
	})
}

// Exercise 4.9
func TestScanIdentifiers(t *testing.T) {
	runScanCases(t, []scanCase{
		{
			name:   "given a name, returns IDENTIFIER with no literal",
			source: "total",
			want: []token.Token{
				tok(token.Identifier, "total", 1, 1),
				tok(token.EOF, "", 1, 6),
			},
		},
		{
			name:   "given underscores and digits after the first character, they are part of the name",
			source: "_a1_b2",
			want: []token.Token{
				tok(token.Identifier, "_a1_b2", 1, 1),
				tok(token.EOF, "", 1, 7),
			},
		},
		{
			name:   "given a reserved word, returns its keyword token",
			source: "while",
			want: []token.Token{
				tok(token.While, "while", 1, 1),
				tok(token.EOF, "", 1, 6),
			},
		},
		{
			name:   "given a name that starts with a keyword, the longest match wins",
			source: "orchid",
			want: []token.Token{
				tok(token.Identifier, "orchid", 1, 1),
				tok(token.EOF, "", 1, 7),
			},
		},
		{
			name:   "given a keyword with a different case, it is an identifier",
			source: "Print",
			want: []token.Token{
				tok(token.Identifier, "Print", 1, 1),
				tok(token.EOF, "", 1, 6),
			},
		},
		{
			name:   "given a declaration, keyword and name get separate tokens with their own columns",
			source: "var x;",
			want: []token.Token{
				tok(token.Var, "var", 1, 1),
				tok(token.Identifier, "x", 1, 5),
				tok(token.Semicolon, ";", 1, 6),
				tok(token.EOF, "", 1, 7),
			},
		},
		{
			name:   "given a dot between names, the dot is its own token",
			source: "a.b",
			want: []token.Token{
				tok(token.Identifier, "a", 1, 1),
				tok(token.Dot, ".", 1, 2),
				tok(token.Identifier, "b", 1, 3),
				tok(token.EOF, "", 1, 4),
			},
		},
		{
			name:   "given a digit before letters, the number ends where the name begins",
			source: "1abc",
			want: []token.Token{
				tokWithLiteral(token.Number, "1", 1.0, 1, 1),
				tok(token.Identifier, "abc", 1, 2),
				tok(token.EOF, "", 1, 5),
			},
		},
	})
}

// Exercise 4.10
func TestScanMultipleErrors(t *testing.T) {
	runScanCases(t, []scanCase{
		{
			name:    "given two unknown characters on one line, reports both in source order",
			source:  "@#",
			want:    []token.Token{tok(token.EOF, "", 1, 3)},
			wantErr: "1:1 Error: Unexpected character.\n1:2 Error: Unexpected character.",
		},
		{
			name:    "given an unknown character on each of two lines, each error carries its own line",
			source:  "@\n#",
			want:    []token.Token{tok(token.EOF, "", 2, 2)},
			wantErr: "1:1 Error: Unexpected character.\n2:1 Error: Unexpected character.",
		},
		{
			name:   "given an error between two valid tokens, both tokens keep their columns",
			source: "(@)",
			want: []token.Token{
				tok(token.LeftParen, "(", 1, 1),
				tok(token.RightParen, ")", 1, 3),
				tok(token.EOF, "", 1, 4),
			},
			wantErr: "1:2 Error: Unexpected character.",
		},
		{
			name:    "given an error on line 2, the column counts from the start of that line",
			source:  "(\n@",
			want:    []token.Token{tok(token.LeftParen, "(", 1, 1), tok(token.EOF, "", 2, 2)},
			wantErr: "2:1 Error: Unexpected character.",
		},
		{
			name:    "given an unknown character then an unterminated string, reports both and points the second at the opening quote",
			source:  `@ "abc`,
			want:    []token.Token{tok(token.EOF, "", 1, 7)},
			wantErr: "1:1 Error: Unexpected character.\n1:3 Error: Unterminated string.",
		},
		{
			name:    "given an unterminated string spanning lines, reports where it opened and ends on the last line",
			source:  "\"a\nb",
			want:    []token.Token{tok(token.EOF, "", 2, 2)},
			wantErr: "1:1 Error: Unterminated string.",
		},
		{
			name:    "given an invalid number followed by an unknown character, reports both",
			source:  strings.Repeat("9", 400) + "@",
			want:    []token.Token{tok(token.EOF, "", 1, 402)},
			wantErr: "1:1 Error: Invalid number.\n1:401 Error: Unexpected character.",
		},
	})
}

// Exercise 4.12
func FuzzScan(f *testing.F) {
	seeds := []string{"", "(){}", "!=", `"abc`, "12.5", "12.", "// comment", "var x = 1;", "@", "\"a\nb\"", "\r\n"}
	for _, seed := range seeds {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, source string) {
		tokens, _ := scanner.Scan(source)

		last := tokens[len(tokens)-1]
		if last.Type != token.EOF {
			t.Errorf("last token = %v, want EOF", last)
		}
	})
}
