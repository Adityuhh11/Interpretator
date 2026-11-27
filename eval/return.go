package eval

import "github.com/Adityuhh11/Interpretator/token"

// returnSignal is how "return" leaves the statements it is nested in (D39). It is
// not a failure of the program, but it travels the same way errors do: every
// execute method already returns its error to the caller at once, so a return
// statement that returns a *returnSignal unwinds through ifs, loops and blocks
// without any of them knowing about it. executeBlock restores the scope on the
// way out because its restore is deferred. Function.Call is the one place that
// stops it and turns it back into a value.
//
// The book uses an exception for this. A panic would also work in Go, but it
// would put control flow where this project says there are none (errors are
// values), and recover is slow.
//
// Ceiling: a non-error travels in the error channel, so a call site that
// inspects errors must know about it. Making execute return (completion, error)
// would separate the two, at the price of changing every execute signature.
type returnSignal struct {
	keyword token.Token // the "return" token, for the error when nobody catches it
	value   any
}

// Error is the text for a return that no function catches, which means it was
// written at the top level of the program.
func (s *returnSignal) Error() string {
	return "Can't return from top-level code."
}

// Compile-time check that *returnSignal is an error.
var _ error = (*returnSignal)(nil)
