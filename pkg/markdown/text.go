package markdown

import (
	// Packages
	ast "github.com/mutablelogic/go-tokenizer/pkg/ast"
)

///////////////////////////////////////////////////////////////////////////////
// TYPES

// Text is an inline leaf node containing plain text content.
// Text nodes have no children and represent literal text in the document.
type Text struct {
	value string
}

///////////////////////////////////////////////////////////////////////////////
// LIFECYCLE

// NewText creates a new text node with the given content.
// The value is stored as-is without any processing.
func NewText(value string) *Text {
	return &Text{
		value: value,
	}
}

///////////////////////////////////////////////////////////////////////////////
// PUBLIC METHODS

// Kind returns the node kind
func (t *Text) Kind() ast.Kind {
	return ast.Text
}

// Children returns the child nodes (text nodes have no children)
func (t *Text) Children() []ast.Node {
	return nil
}

// Value returns the text content
func (t *Text) Value() string {
	return t.value
}

// String returns a string representation of the text
func (t *Text) String() string {
	return t.value
}
