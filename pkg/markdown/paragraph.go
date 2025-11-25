package markdown

import (
	"fmt"
	"strings"

	// Packages
	ast "github.com/mutablelogic/go-tokenizer/pkg/ast"
)

///////////////////////////////////////////////////////////////////////////////
// TYPES

// Paragraph is a block-level node containing inline content.
// Paragraphs are separated by blank lines in Markdown source.
// They can contain text, emphasis, strong, code, and other inline elements.
type Paragraph struct {
	children []ast.Node
}

///////////////////////////////////////////////////////////////////////////////
// LIFECYCLE

// NewParagraph creates a new empty paragraph node.
// Use Append() to add inline content such as text or emphasis.
func NewParagraph() *Paragraph {
	return &Paragraph{
		children: make([]ast.Node, 0),
	}
}

///////////////////////////////////////////////////////////////////////////////
// PUBLIC METHODS

// Kind returns the node kind
func (p *Paragraph) Kind() ast.Kind {
	return ast.Paragraph
}

// Children returns the child nodes
func (p *Paragraph) Children() []ast.Node {
	return p.children
}

// Append adds a child node to the paragraph
func (p *Paragraph) Append(node ast.Node) {
	p.children = append(p.children, node)
}

// String returns a string representation of the paragraph
func (p *Paragraph) String() string {
	var parts []string
	for _, child := range p.children {
		parts = append(parts, fmt.Sprintf("%v", child))
	}
	return "<para>" + strings.Join(parts, "") + "</para>"
}
