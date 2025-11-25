package markdown

import (
	"fmt"
	"strings"

	// Packages
	ast "github.com/mutablelogic/go-tokenizer/pkg/ast"
)

///////////////////////////////////////////////////////////////////////////////
// TYPES

// Heading is a block-level node for headings (h1-h6).
// In Markdown, headings are created with hash symbols: # H1, ## H2, etc.
// The level indicates the heading depth (1-6).
type Heading struct {
	level    int
	children []ast.Node
}

///////////////////////////////////////////////////////////////////////////////
// LIFECYCLE

// NewHeading creates a new heading node with the specified level (1-6).
// Use Append() to add the heading content.
func NewHeading(level int) *Heading {
	return &Heading{
		level:    level,
		children: make([]ast.Node, 0),
	}
}

///////////////////////////////////////////////////////////////////////////////
// PUBLIC METHODS

// Kind returns the node kind
func (h *Heading) Kind() ast.Kind {
	return ast.Heading
}

// Children returns the child nodes
func (h *Heading) Children() []ast.Node {
	return h.children
}

// Append adds a child node to the heading
func (h *Heading) Append(node ast.Node) {
	h.children = append(h.children, node)
}

// Level returns the heading level (1-6)
func (h *Heading) Level() int {
	return h.level
}

// String returns a string representation of the heading
func (h *Heading) String() string {
	var parts []string
	for _, child := range h.children {
		parts = append(parts, fmt.Sprintf("%v", child))
	}
	return fmt.Sprintf("<h%d>%s</h%d>", h.level, strings.Join(parts, ""), h.level)
}
