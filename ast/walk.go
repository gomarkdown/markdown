package ast

import "slices"

// WalkStatus allows NodeVisitor to have some control over the tree traversal.
// It is returned from NodeVisitor and different values allow Node.Walk to
// decide which node to go to next.
type WalkStatus int

const (
	// GoToNext is the default traversal of every node.
	GoToNext WalkStatus = iota
	// SkipChildren tells walker to skip all children of current node.
	SkipChildren
	// Terminate tells walker to terminate the traversal.
	Terminate
)

// NodeVisitor is a callback to be called when traversing the syntax tree.
// Called twice for every node: once with entering=true when the branch is
// first visited, then with entering=false after all the children are done.
type NodeVisitor interface {
	Visit(node Node, entering bool) WalkStatus
}

// NodeVisitorFunc casts a function to match NodeVisitor interface
type NodeVisitorFunc func(node Node, entering bool) WalkStatus

// Walk traverses tree recursively. The visitor can remove the node it visits,
// or a sibling of it, with RemoveFromTree.
func Walk(n Node, visitor NodeVisitor) WalkStatus {
	isContainer := n.AsContainer() != nil
	status := visitor.Visit(n, true) // entering
	if status == Terminate {
		// even if terminating, close container node
		if isContainer {
			visitor.Visit(n, false)
		}
		return status
	}
	if isContainer && status != SkipChildren {
		children := n.GetChildren()
		for i := 0; i < len(children); i++ {
			child := children[i]
			var next Node
			if i+1 < len(children) {
				next = children[i+1]
			}
			status = Walk(child, visitor)
			if status == Terminate {
				return status
			}
			// If the visitor removed children, the ones after them moved
			// forward in the same array. Go on after child, or where it was.
			if left := n.GetChildren(); len(left) < len(children) && sameArray(left, children) {
				children = left
				if at := slices.Index(children, child); at >= 0 {
					i = at
				} else if at := slices.Index(children, next); at >= 0 {
					i = at - 1
				} else if child.GetParent() == n {
					// removed with the next one, not moved into another node
					i--
				}
			}
		}
	}
	if isContainer {
		status = visitor.Visit(n, false) // exiting
		if status == Terminate {
			return status
		}
	}
	return GoToNext
}

// sameArray reports whether a and b, which isn't empty, start at the same
// element of one array.
func sameArray(a, b []Node) bool {
	return cap(a) > 0 && &a[:1][0] == &b[0]
}

// Visit calls visitor function
func (f NodeVisitorFunc) Visit(node Node, entering bool) WalkStatus { return f(node, entering) }

// WalkFunc is like Walk but accepts just a callback function
func WalkFunc(n Node, f NodeVisitorFunc) {
	Walk(n, f)
}
