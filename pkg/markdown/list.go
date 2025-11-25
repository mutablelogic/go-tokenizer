package markdown

import (
	"fmt"
	"strings"

	// Packages
	ast "github.com/mutablelogic/go-tokenizer/pkg/ast"
)

// List is a block-level node for both ordered and unordered lists.
// In Markdown, unordered lists are created with dashes, asterisks, or plus signs:
// - item 1
// - item 2
// Ordered lists are created with numbers followed by a period or parenthesis:
// 1. item 1
// 2. item 2
// The list contains ListItem children.
type List struct {
	ordered  bool
	children []ast.Node
}

///////////////////////////////////////////////////////////////////////////////
// LIFECYCLE

// NewList creates a new empty unordered list node.
// Use Append() to add ListItem children.
func NewList() *List {
	return &List{
		ordered:  false,
		children: make([]ast.Node, 0),
	}
}

// NewOrderedList creates a new empty ordered list node.
// Use Append() to add ListItem children.
func NewOrderedList() *List {
	return &List{
		ordered:  true,
		children: make([]ast.Node, 0),
	}
}

///////////////////////////////////////////////////////////////////////////////
// PUBLIC METHODS

// Kind returns the node kind
func (l *List) Kind() ast.Kind {
	return ast.List
}

// Children returns the child nodes (ListItem nodes)
func (l *List) Children() []ast.Node {
	return l.children
}

// Append adds a child node to the list (should be ListItem nodes)
func (l *List) Append(node ast.Node) {
	l.children = append(l.children, node)
}

// Ordered returns true if this is an ordered list
func (l *List) Ordered() bool {
	return l.ordered
}

// String returns a string representation of the list
func (l *List) String() string {
	var parts []string
	for _, child := range l.children {
		parts = append(parts, fmt.Sprintf("%v", child))
	}
	if l.ordered {
		return "<ol>" + strings.Join(parts, "") + "</ol>"
	}
	return "<ul>" + strings.Join(parts, "") + "</ul>"
}
