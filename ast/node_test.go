package ast

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestContainerCanHaveChildren(t *testing.T) {
	parent := &Container{}
	child := &Leaf{}

	if len(parent.GetChildren()) != 0 {
		t.Error("Parent did not start out without children")
	}

	newChildren := []Node{child}
	parent.SetChildren(newChildren)
	child.Parent = parent

	if !reflect.DeepEqual(parent.GetChildren(), newChildren) {
		t.Error("Failed to set children")
	}
}

func TestLeafCannotHaveChildren(t *testing.T) {
	parent := &Leaf{}
	child := &Leaf{}

	newChildren := []Node{child}

	// Expect that SetChildren panics
	defer func() {
		if r := recover(); r == nil {
			t.Error("Leaf.SetChildren did not panic but was expected to")
		}
	}()

	parent.SetChildren(newChildren)
	child.Parent = parent
}

func TestLeafCanSetEmptyChildren(t *testing.T) {
	parent := &Leaf{}

	parent.SetChildren(nil)
	parent.SetChildren([]Node{})
}

func TestRemoveLeaveFromTree(t *testing.T) {
	// Create a tree to remove nodes from:
	/*
	      grandparent
	           |
	         parent
	        /      \
	 toBeRemoved  sibling
	*/

	grandparent := &Container{}
	parent := &Container{}
	toBeRemoved := &Leaf{}
	sibling := &Leaf{}

	grandparent.SetChildren([]Node{parent})
	parent.Parent = grandparent

	parent.SetChildren(([]Node{toBeRemoved, sibling}))
	toBeRemoved.Parent = parent
	sibling.Parent = parent

	RemoveFromTree(toBeRemoved)

	if !reflect.DeepEqual(grandparent.GetChildren(), []Node{parent}) {
		t.Error("Unexpectedly modified children of grandparent when removing grandchild")
	}

	if !reflect.DeepEqual(parent.GetChildren(), []Node{sibling}) {
		t.Errorf("Unexpected modification of removed node's siblings: %v", parent.GetChildren())
	}

	// The parent reference of the removed node is left intact
	if toBeRemoved.Parent != parent {
		t.Errorf("Unexpectedly modified parent of removed node to: %v", toBeRemoved.Parent)
	}
}

func TestRemoveContainerKeepsItsChildren(t *testing.T) {
	doc := &Document{}
	para := &Paragraph{}
	text := &Text{Leaf: Leaf{Literal: []byte("hi")}}
	AppendChild(para, text)
	AppendChild(doc, para)

	other := &Document{}
	AppendChild(other, para)

	if got := para.GetChildren(); len(got) != 1 || got[0] != Node(text) {
		t.Fatalf("moved paragraph children = %v, want the text node", got)
	}
	if text.GetParent() != para {
		t.Fatal("text node lost its parent when the paragraph was moved")
	}
	if len(doc.GetChildren()) != 0 {
		t.Fatal("paragraph was still a child of the document it was moved from")
	}
	if len(other.GetChildren()) != 1 || other.GetChildren()[0] != Node(para) {
		t.Fatal("paragraph was not attached to its new parent")
	}
}

func TestSiblingLinks(t *testing.T) {
	parent := &Document{}
	first := &Paragraph{}
	second := &Paragraph{}
	third := &Paragraph{}

	AppendChild(parent, first)
	AppendChild(parent, second)
	AppendChild(parent, third)

	if got := GetPrevNode(second); got != first {
		t.Fatalf("GetPrevNode(second) = %v, want first", got)
	}
	if got := GetNextNode(second); got != third {
		t.Fatalf("GetNextNode(second) = %v, want third", got)
	}

	RemoveFromTree(second)

	if got := GetNextNode(first); got != third {
		t.Fatalf("GetNextNode(first) after remove = %v, want third", got)
	}
	if got := GetPrevNode(third); got != first {
		t.Fatalf("GetPrevNode(third) after remove = %v, want first", got)
	}
	if got := GetPrevNode(second); got != nil {
		t.Fatalf("GetPrevNode(removed) = %v, want nil", got)
	}
	if got := GetNextNode(second); got != nil {
		t.Fatalf("GetNextNode(removed) = %v, want nil", got)
	}
}

func TestRemoveLastChild(t *testing.T) {
	parent := &Document{}
	first := &Paragraph{}
	second := &Paragraph{}
	third := &Paragraph{}
	AppendChild(parent, first)
	AppendChild(parent, second)
	AppendChild(parent, third)

	RemoveFromTree(third)
	if got := parent.GetChildren(); len(got) != 2 || got[0] != Node(first) || got[1] != Node(second) {
		t.Fatalf("children after remove = %v, want first and second", got)
	}
	if got := GetNextNode(second); got != nil {
		t.Fatalf("GetNextNode(second) after remove = %v, want nil", got)
	}
	if got := GetPrevNode(third); got != nil {
		t.Fatalf("GetPrevNode(removed) = %v, want nil", got)
	}

	AppendChild(parent, third)
	if got := GetNextNode(second); got != third {
		t.Fatalf("GetNextNode(second) after append = %v, want third", got)
	}
	if got := GetPrevNode(third); got != second {
		t.Fatalf("GetPrevNode(third) after append = %v, want second", got)
	}

	RemoveFromTree(third)
	RemoveFromTree(second)
	RemoveFromTree(first)
	if got := parent.GetChildren(); len(got) != 0 {
		t.Fatalf("children after removing all = %v, want none", got)
	}
}

func TestWalkVisitorRemovesNodes(t *testing.T) {
	// each case removes the nodes in remove while it visits the node at
	tests := []struct{ at, remove, want string }{
		{"a", "a", "abcde"},
		{"b", "b", "abcde"},
		{"e", "e", "abcde"},
		{"b", "c", "abde"},
		{"d", "e", "abcd"},
		{"c", "a", "abcde"},
		{"c", "ab", "abcde"},
		{"c", "bc", "abcde"},
		{"b", "bc", "abde"},
		{"a", "abcde", "a"},
	}
	for _, test := range tests {
		parent := &Paragraph{}
		nodes := map[string]Node{}
		for _, name := range strings.Split("abcde", "") {
			nodes[name] = &Text{Leaf: Leaf{Literal: []byte(name)}}
			AppendChild(parent, nodes[name])
		}
		visited := ""
		WalkFunc(parent, func(n Node, entering bool) WalkStatus {
			if n.AsLeaf() == nil {
				return GoToNext
			}
			name := string(n.AsLeaf().Literal)
			visited += name
			if name == test.at {
				for _, r := range strings.Split(test.remove, "") {
					RemoveFromTree(nodes[r])
				}
			}
			return GoToNext
		})
		if visited != test.want {
			t.Errorf("remove %q at %q: visited %q, want %q", test.remove, test.at, visited, test.want)
		}
	}

	// every child, the case of a document filter
	parent := &Paragraph{}
	for range 4 {
		AppendChild(parent, &Text{})
	}
	WalkFunc(parent, func(n Node, entering bool) WalkStatus {
		if _, ok := n.(*Text); ok {
			RemoveFromTree(n)
		}
		return GoToNext
	})
	if left := len(parent.GetChildren()); left != 0 {
		t.Errorf("%d children left, want 0", left)
	}
}

func TestWalkVisitorWrapsNodes(t *testing.T) {
	parent := &Paragraph{}
	for _, name := range strings.Split("abc", "") {
		AppendChild(parent, &Text{Leaf: Leaf{Literal: []byte(name)}})
	}
	visited := ""
	WalkFunc(parent, func(n Node, entering bool) WalkStatus {
		if n.AsLeaf() == nil {
			return GoToNext
		}
		if visited == "" {
			// move a and b into a new node in their place
			wrapper := &Emph{}
			wrapper.SetParent(parent)
			next := GetNextNode(n)
			AppendChild(wrapper, n)
			AppendChild(wrapper, next)
			parent.SetChildren(slices.Insert(parent.GetChildren(), 0, Node(wrapper)))
		}
		visited += string(n.AsLeaf().Literal)
		return GoToNext
	})
	if visited != "ac" {
		t.Errorf("visited %q, want %q", visited, "ac")
	}
}

func TestRemoveFromTreeClearsUnusedChildren(t *testing.T) {
	parent := &Document{}
	first, second, third := &Paragraph{}, &Paragraph{}, &Paragraph{}
	AppendChild(parent, first)
	AppendChild(parent, second)
	AppendChild(parent, third)

	for _, child := range []Node{second, third, first} {
		RemoveFromTree(child)
		children := parent.GetChildren()
		if tail := children[len(children):cap(children)]; len(tail) > 0 && tail[0] != nil {
			t.Errorf("child slot %d still holds a node after removal", len(children))
		}
	}
}
