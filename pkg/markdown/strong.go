package markdown

import (
	"fmt"
	"strings"

	// Packages
	ast "github.com/mutablelogic/go-tokenizer/pkg/ast"
)

///////////////////////////////////////////////////////////////////////////////
// TYPES

// Strong is an inline node for strongly emphasized (bold) text.
// In Markdown, strong emphasis is created with double underscores: __bold__
// The strong node contains child nodes representing the bold content.
type Strong struct {
	children []ast.Node
}

///////////////////////////////////////////////////////////////////////////////
// LIFECYCLE

// NewStrong creates a new empty strong node.
// Use Append() to add the content that should be bold.
func NewStrong() *Strong {
	return &Strong{
		children: make([]ast.Node, 0),
	}
}

///////////////////////////////////////////////////////////////////////////////
// PUBLIC METHODS

// Kind returns the node kind
func (s *Strong) Kind() ast.Kind {
	return ast.Strong
}

// Children returns the child nodes
func (s *Strong) Children() []ast.Node {
	return s.children
}

// Append adds a child node to the strong
func (s *Strong) Append(node ast.Node) {
	s.children = append(s.children, node)
}

// String returns a string representation of the strong
func (s *Strong) String() string {
	var parts []string
	for _, child := range s.children {
		parts = append(parts, fmt.Sprintf("%v", child))
	}
	return "<strong>" + strings.Join(parts, "") + "</strong>"
}
