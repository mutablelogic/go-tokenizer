package markdown

import (
	"fmt"
	"strings"

	// Packages
	ast "github.com/mutablelogic/go-tokenizer/pkg/ast"
)

///////////////////////////////////////////////////////////////////////////////
// TYPES

// Emphasis is an inline node for emphasized (italic) text.
// In Markdown, emphasis is created with single underscores: _italic_
// The emphasis node contains child nodes representing the emphasized content.
type Emphasis struct {
	children []ast.Node
}

///////////////////////////////////////////////////////////////////////////////
// LIFECYCLE

// NewEmphasis creates a new empty emphasis node.
// Use Append() to add the content that should be emphasized.
func NewEmphasis() *Emphasis {
	return &Emphasis{
		children: make([]ast.Node, 0),
	}
}

///////////////////////////////////////////////////////////////////////////////
// PUBLIC METHODS

// Kind returns the node kind
func (e *Emphasis) Kind() ast.Kind {
	return ast.Emphasis
}

// Children returns the child nodes
func (e *Emphasis) Children() []ast.Node {
	return e.children
}

// Append adds a child node to the emphasis
func (e *Emphasis) Append(node ast.Node) {
	e.children = append(e.children, node)
}

// String returns a string representation of the emphasis
func (e *Emphasis) String() string {
	var parts []string
	for _, child := range e.children {
		parts = append(parts, fmt.Sprintf("%v", child))
	}
	return "<em>" + strings.Join(parts, "") + "</em>"
}
