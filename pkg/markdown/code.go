package markdown

import (
	// Packages
	ast "github.com/mutablelogic/go-tokenizer/pkg/ast"
)

///////////////////////////////////////////////////////////////////////////////
// TYPES

// Code is an inline node for code spans.
// In Markdown, inline code is created with backticks: `code`
// Code nodes are leaf nodes that contain the literal code text.
type Code struct {
	value string
}

///////////////////////////////////////////////////////////////////////////////
// LIFECYCLE

// NewCode creates a new code node with the given content.
// The value represents the code text without the surrounding backticks.
func NewCode(value string) *Code {
	return &Code{
		value: value,
	}
}

///////////////////////////////////////////////////////////////////////////////
// PUBLIC METHODS

// Kind returns the node kind
func (c *Code) Kind() ast.Kind {
	return ast.Code
}

// Children returns the child nodes (code nodes have no children)
func (c *Code) Children() []ast.Node {
	return nil
}

// Value returns the code content
func (c *Code) Value() string {
	return c.value
}

// String returns a string representation of the code
func (c *Code) String() string {
	return "<code>" + c.value + "</code>"
}
