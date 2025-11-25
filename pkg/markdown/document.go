package markdown

import (
	"fmt"
	"strings"

	// Packages
	ast "github.com/mutablelogic/go-tokenizer/pkg/ast"
)

///////////////////////////////////////////////////////////////////////////////
// TYPES

// Document is the root node of a Markdown AST.
// It contains all block-level elements (paragraphs, headings, etc.) as children.
type Document struct {
	children []ast.Node
}

///////////////////////////////////////////////////////////////////////////////
// LIFECYCLE

// NewDocument creates a new empty document node.
// Use Append() to add child nodes such as paragraphs.
func NewDocument() *Document {
	return &Document{
		children: make([]ast.Node, 0),
	}
}

///////////////////////////////////////////////////////////////////////////////
// PUBLIC METHODS

// Kind returns the node kind
func (d *Document) Kind() ast.Kind {
	return ast.Document
}

// Children returns the child nodes
func (d *Document) Children() []ast.Node {
	return d.children
}

// Append adds a child node to the document
func (d *Document) Append(node ast.Node) {
	d.children = append(d.children, node)
}

// String returns a string representation of the document
func (d *Document) String() string {
	var parts []string
	for _, child := range d.children {
		parts = append(parts, fmt.Sprintf("%v", child))
	}
	return "<doc>" + strings.Join(parts, "") + "</doc>"
}
