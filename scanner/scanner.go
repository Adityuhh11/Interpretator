// Package scanner is the first stage of the pipeline: it turns source text into tokens.
package scanner

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/Adityuhh11/Interpretator/token"
)

type Error struct {
	Line    int
	Column  int
	Message string
}

func (e *Error) Error() string {
	return fmt.Sprintf("%d:%d Error: %s", e.Line, e.Column, e.Message)
}

type Scanner struct {
	source      string
	tokens      []token.Token
	errs        []error
	start       int
	current     int
	line        int
	lineStart   int
	startLine   int
	startColumn int
}

// Scan always returns the tokens it could read, ending with EOF. Every lexical
// error is a *Error with line and column; they come back joined, or nil.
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
	return s.tokens, errors.Join(s.errs...)
}

var singleCharacterTokens = map[byte]token.Type{
	'(': token.LeftParen,
	')': token.RightParen,
	'{': token.LeftBrace,
	'}': token.RightBrace,
	'[': token.LeftBracket,
	']': token.RightBracket,
	',': token.Comma,
	'.': token.Dot,
	'-': token.Minus,
	'+': token.Plus,
	';': token.Semicolon,
	'*': token.Star,
	'%': token.Percent,
	'@': token.At,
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
			for s.peek() != '\n' && !s.isAtEnd() {
				s.advance()
			}
		} else {
			s.addToken(token.Slash, nil)
		}
	case ' ', '\r', '\t':
	case '\n':
		s.startNewLine()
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

func (s *Scanner) addPairOrSingle(second byte, pair, single token.Type) {
	if s.match(second) {
		s.addToken(pair, nil)
		return
	}
	s.addToken(single, nil)
}

func (s *Scanner) reportError(message string) {
	s.errs = append(s.errs, &Error{
		Line:    s.startLine,
		Column:  s.startColumn,
		Message: message,
	})
}

func (s *Scanner) match(expected byte) bool {
	if s.isAtEnd() || s.source[s.current] != expected {
		return false
	}
	s.current++
	return true
}

func (s *Scanner) peek() byte {
	if s.isAtEnd() {
		return 0
	}
	return s.source[s.current]
}

// startNewLine is called right after a '\n' has been consumed.
func (s *Scanner) startNewLine() {
	s.line++
	s.lineStart = s.current
}

func (s *Scanner) scanString() {
	for s.peek() != '"' && !s.isAtEnd() {
		if s.advance() == '\n' {
			s.startNewLine()
		}
	}

	if s.isAtEnd() {
		s.reportError("Unterminated string.")
		return
	}

	s.advance()

	s.addToken(token.String, s.source[s.start+1:s.current-1])
}

func isDigit(c byte) bool {
	return c >= '0' && c <= '9'
}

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

func (s *Scanner) scanNumber() {
	s.consumeDigits()

	if s.peek() == '.' && isDigit(s.peekNext()) {
		s.advance()
		s.consumeDigits()
	}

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
