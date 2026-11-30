// Package scanner turns source text into tokens.
package scanner

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/Adityuhh11/Interpretator/token"
)

// Error is a problem in the source program, reported as a value (never a panic).
type Error struct {
	Line    int
	Column  int
	Message string
}

func (e *Error) Error() string {
	return fmt.Sprintf("%d:%d Error: %s", e.Line, e.Column, e.Message)
}

// Scanner walks the source once, left to right. start/startLine/startColumn
// are fixed when a token begins so a multi-line string is still reported where
// it began, even though line has moved on by the time it is finished.
type Scanner struct {
	source      string
	tokens      []token.Token
	errs        []error
	start       int // index where the current token began
	current     int // index of the next character to read
	line        int
	lineStart   int // index of the first character of the current line
	startLine   int
	startColumn int
}

// Scan is the package's public API: source text in, tokens and a combined
// error out.
func Scan(source string) ([]token.Token, error) {
	return newScanner(source).scanTokens()
}

func newScanner(source string) *Scanner {
	return &Scanner{
		source: source,
		tokens: []token.Token{},
		errs:   []error{},
		line:   1,
	}
}

func (s *Scanner) isAtEnd() bool {
	return s.current >= len(s.source)
}

func (s *Scanner) advance() byte {
	element := s.source[s.current]
	s.current++
	return element
}

func (s *Scanner) addToken(tokenType token.Type, literal any) {
	s.tokens = append(s.tokens, token.Token{
		Type:    tokenType,
		Lexeme:  s.source[s.start:s.current],
		Literal: literal,
		Line:    s.startLine,
		Column:  s.startColumn,
	})
}

func (s *Scanner) scanTokens() ([]token.Token, error) {
	for !s.isAtEnd() {
		s.start = s.current
		s.startLine = s.line
		s.startColumn = s.current - s.lineStart + 1
		s.scanToken()
	}
	s.tokens = append(s.tokens, token.Token{
		Type:    token.EOF,
		Lexeme:  "",
		Literal: nil,
		Line:    s.line,
		Column:  s.current - s.lineStart + 1,
	})
	// errors.Join returns nil when there are no errors.
	return s.tokens, errors.Join(s.errs...)
}

// singleCharacterTokens are the characters that are a whole token by themselves,
// whatever follows them. It is only read, never written.
var singleCharacterTokens = map[byte]token.Type{
	'(': token.LeftParen,
	')': token.RightParen,
	'{': token.LeftBrace,
	'}': token.RightBrace,
	',': token.Comma,
	'.': token.Dot,
	'-': token.Minus,
	'+': token.Plus,
	';': token.Semicolon,
	'*': token.Star,
}

func (s *Scanner) scanToken() {
	c := s.advance()
	if tokenType, found := singleCharacterTokens[c]; found {
		s.addToken(tokenType, nil)
		return
	}
	switch c {
	case '!':
		s.addPairOrSingle('=', token.BangEqual, token.Bang)
	case '>':
		s.addPairOrSingle('=', token.GreaterEqual, token.Greater)
	case '<':
		s.addPairOrSingle('=', token.LessEqual, token.Less)
	case '=':
		s.addPairOrSingle('=', token.EqualEqual, token.Equal)
	case '/':
		if s.match('/') {
			// Stop BEFORE the '\n' (peek, not advance) so the '\n' case below
			// still counts the line.
			for s.peek() != '\n' && !s.isAtEnd() {
				s.advance()
			}
		} else {
			s.addToken(token.Slash, nil)
		}
	case ' ', '\r', '\t':
		// Dropped: no addToken, so whitespace never becomes a token.
	case '\n':
		// advance already moved current past the '\n', so current is where
		// the new line starts.
		s.line++
		s.lineStart = s.current
	case '"':
		s.scanString()
	default:
		if isDigit(c) {
			s.scanNumber()
		} else if isAlpha(c) {
			s.scanIdentifier()
		} else {
			s.reportError("Unexpected character.")
		}
	}
}

// addPairOrSingle adds pair when the next character is second, consuming it, and
// single otherwise: "!=" is one token, while "!" followed by anything else is two.
func (s *Scanner) addPairOrSingle(second byte, pair, single token.Type) {
	if s.match(second) {
		s.addToken(pair, nil)
		return
	}
	s.addToken(single, nil)
}

// reportError records an error at the position where the current token began
// and lets scanning continue.
func (s *Scanner) reportError(message string) {
	s.errs = append(s.errs, &Error{
		Line:    s.startLine,
		Column:  s.startColumn,
		Message: message,
	})
}

// match consumes the next character only if it equals expected, so "!=" is
// one token but the character after a lone "!" is left for the next token.
func (s *Scanner) match(expected byte) bool {
	// The end check must come first: with "<" as the last character,
	// s.source[s.current] would be out of range.
	if s.isAtEnd() || s.source[s.current] != expected {
		return false
	}
	s.current++
	return true
}

// peek looks at the next character without consuming it. It returns 0 at the
// end so callers can loop without extra bounds checks.
func (s *Scanner) peek() byte {
	if s.isAtEnd() {
		return 0
	}
	return s.source[s.current]
}

// scanString runs after the opening quote has been consumed.
func (s *Scanner) scanString() {
	for s.peek() != '"' && !s.isAtEnd() {
		if s.peek() == '\n' {
			s.line++
			// peek has not consumed the '\n' yet, so the next line begins one
			// character after current.
			s.lineStart = s.current + 1
		}
		s.advance()
	}

	if s.isAtEnd() {
		// reportError uses startLine/startColumn, so the error points at the
		// opening quote.
		s.reportError("Unterminated string.")
		return
	}

	s.advance() // the closing quote

	// The lexeme keeps the quotes; the literal drops them. For "" the slice is
	// an empty string, which is "" and not nil.
	s.addToken(token.String, s.source[s.start+1:s.current-1])
}

func isDigit(c byte) bool {
	return c >= '0' && c <= '9'
}

// peekNext looks two characters ahead of the one just consumed, without moving.
// It checks current+1 itself: isAtEnd only guards current, and current can be
// the last valid index while current+1 is already out of range.
func (s *Scanner) peekNext() byte {
	if s.current+1 >= len(s.source) {
		return 0
	}
	return s.source[s.current+1]
}

func (s *Scanner) consumeDigits() {
	for isDigit(s.peek()) {
		s.advance()
	}
}

// scanNumber runs after the first digit has been consumed.
func (s *Scanner) scanNumber() {
	s.consumeDigits()

	// The dot belongs to the number only if a digit follows it, so "12." is
	// NUMBER then DOT, and "1.2.3" is NUMBER(1.2), DOT, NUMBER(3).
	if s.peek() == '.' && isDigit(s.peekNext()) {
		s.advance()
		s.consumeDigits()
	}

	// Digits-only text can still fail: 400 nines overflows float64.
	value, err := strconv.ParseFloat(s.source[s.start:s.current], 64)
	if err != nil {
		s.reportError("Invalid number.")
		return
	}
	s.addToken(token.Number, value)
}

func isAlpha(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '_'
}

func isAlphaNumeric(c byte) bool {
	return isAlpha(c) || isDigit(c)
}

func (s *Scanner) scanIdentifier() {
	for isAlphaNumeric(s.peek()) {
		s.advance()
	}
	text := s.source[s.start:s.current]
	s.addToken(token.LookupIdentifier(text), nil)
}
