package markdown

import (
	// Packages
	ast "github.com/mutablelogic/go-tokenizer/pkg/ast"
)

///////////////////////////////////////////////////////////////////////////////
// TYPES

// CodeBlock is a block node for fenced code blocks.
// In Markdown, fenced code blocks are created with triple backticks:
// ```language
// code here
// ```
// The language is optional and specifies syntax highlighting.
type CodeBlock struct {
	language string
	content  string
}

///////////////////////////////////////////////////////////////////////////////
// LIFECYCLE

// NewCodeBlock creates a new code block node with the given language and content.
// The language may be empty if not specified.
func NewCodeBlock(language, content string) *CodeBlock {
	return &CodeBlock{
		language: language,
		content:  content,
	}
}

///////////////////////////////////////////////////////////////////////////////
// PUBLIC METHODS

// Kind returns the node kind
func (c *CodeBlock) Kind() ast.Kind {
	return ast.CodeBlock
}

// Children returns the child nodes (code blocks have no children)
func (c *CodeBlock) Children() []ast.Node {
	return nil
}

// Language returns the language specifier (may be empty)
func (c *CodeBlock) Language() string {
	return c.language
}

// Content returns the code content
func (c *CodeBlock) Content() string {
	return c.content
}

// String returns a string representation of the code block
func (c *CodeBlock) String() string {
	if c.language != "" {
		return "<pre lang=\"" + c.language + "\">" + c.content + "</pre>"
	}
	return "<pre>" + c.content + "</pre>"
}
