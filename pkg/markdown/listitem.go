package markdown

import (
	"fmt"
	"strings"

	// Packages
	ast "github.com/mutablelogic/go-tokenizer/pkg/ast"
)

// ListItem is a block-level node representing a single item in a list.
// In Markdown, list items start with a marker (-, *, +) followed by content.
// List items can contain inline formatting like emphasis, strong, code, etc.
type ListItem struct {
	children []ast.Node
}

///////////////////////////////////////////////////////////////////////////////
// LIFECYCLE

// NewListItem creates a new empty list item node.
// Use Append() to add the item content.
func NewListItem() *ListItem {
	return &ListItem{
		children: make([]ast.Node, 0),
	}
}

///////////////////////////////////////////////////////////////////////////////
// PUBLIC METHODS

// Kind returns the node kind
func (li *ListItem) Kind() ast.Kind {
	return ast.ListItem
}

// Children returns the child nodes
func (li *ListItem) Children() []ast.Node {
	return li.children
}

// Append adds a child node to the list item
func (li *ListItem) Append(node ast.Node) {
	li.children = append(li.children, node)
}

// String returns a string representation of the list item
func (li *ListItem) String() string {
	var parts []string
	for _, child := range li.children {
		parts = append(parts, fmt.Sprintf("%v", child))
	}
	return "<li>" + strings.Join(parts, "") + "</li>"
}
