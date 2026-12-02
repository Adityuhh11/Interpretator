package autograd

// topologicalOrder returns root and everything it is made of, each once, with every node
// after the nodes it is made of. It is iterative because a loop in a Lox program can build
// a chain deeper than the Go stack allows.
func topologicalOrder[Node comparable](root Node, parentsOf func(Node) []Node) []Node {
	type visit struct {
		node Node
		next int
	}
	var order []Node
	seen := map[Node]bool{root: true}
	stack := []visit{{node: root}}
	for len(stack) > 0 {
		top := &stack[len(stack)-1]
		parents := parentsOf(top.node)
		if top.next == len(parents) {
			order = append(order, top.node)
			stack = stack[:len(stack)-1]
			continue
		}
		parent := parents[top.next]
		top.next++
		if !seen[parent] {
			seen[parent] = true
			stack = append(stack, visit{node: parent})
		}
	}
	return order
}
