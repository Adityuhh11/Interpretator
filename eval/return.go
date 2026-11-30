package eval

// returnSignal is how "return" leaves the statements it is nested in (ADR-024). It is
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
	value any
}

// Error is only seen when a return reaches Interpret without a function around
// it. The resolver rejects that before the program runs (ADR-030), so this text
// means the resolver was skipped.
func (s *returnSignal) Error() string {
	return "return outside a function: the resolver should have rejected it"
}

// Compile-time check that *returnSignal is an error.
var _ error = (*returnSignal)(nil)
