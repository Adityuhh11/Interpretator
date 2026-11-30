package eval

// returnSignal carries a return value up through the error channel until Function.Call catches it.
type returnSignal struct {
	value any
}

func (s *returnSignal) Error() string {
	return "return outside a function: the resolver should have rejected it"
}

var _ error = (*returnSignal)(nil)
