package markdown

import (
	"fmt"
	"strings"

	ast "github.com/mutablelogic/go-tokenizer/pkg/ast"
)

///////////////////////////////////////////////////////////////////////////////
// TYPES

// Blockquote represents a blockquote element in Markdown (> quoted text).
// It can contain paragraphs and other block elements.
type Blockquote struct {
	children []ast.Node
}

///////////////////////////////////////////////////////////////////////////////
// LIFECYCLE

// NewBlockquote creates a new empty Blockquote node.
func NewBlockquote() *Blockquote {
	return &Blockquote{}
}

///////////////////////////////////////////////////////////////////////////////
// PUBLIC METHODS

// Kind returns the AST node kind for this blockquote.
func (b *Blockquote) Kind() ast.Kind {
	return ast.Blockquote
}

// Children returns the child nodes contained within this blockquote.
func (b *Blockquote) Children() []ast.Node {
	return b.children
}

// Append adds a child node to this blockquote.
func (b *Blockquote) Append(child ast.Node) {
	b.children = append(b.children, child)
}

// String returns an HTML representation of the blockquote.
func (b *Blockquote) String() string {
	var buf strings.Builder
	buf.WriteString("<blockquote>")
	for _, child := range b.children {
		buf.WriteString(fmt.Sprint(child))
	}
	buf.WriteString("</blockquote>")
	return buf.String()
}
