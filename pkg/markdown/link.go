package markdown

import (
	"fmt"
	"strings"

	ast "github.com/mutablelogic/go-tokenizer/pkg/ast"
)

///////////////////////////////////////////////////////////////////////////////
// TYPES

// Link represents a hyperlink in Markdown ([text](url)).
type Link struct {
	url      string
	children []ast.Node
}

///////////////////////////////////////////////////////////////////////////////
// LIFECYCLE

// NewLink creates a new Link node with the given URL.
func NewLink(url string) *Link {
	return &Link{url: url}
}

///////////////////////////////////////////////////////////////////////////////
// PUBLIC METHODS

// Kind returns the AST node kind for this link.
func (l *Link) Kind() ast.Kind {
	return ast.Link
}

// Children returns the child nodes (link text) contained within this link.
func (l *Link) Children() []ast.Node {
	return l.children
}

// Append adds a child node to this link's text content.
func (l *Link) Append(child ast.Node) {
	l.children = append(l.children, child)
}

// URL returns the link's destination URL.
func (l *Link) URL() string {
	return l.url
}

// String returns an HTML representation of the link.
func (l *Link) String() string {
	var buf strings.Builder
	buf.WriteString(fmt.Sprintf("<a href=%q>", l.url))
	for _, child := range l.children {
		buf.WriteString(fmt.Sprint(child))
	}
	buf.WriteString("</a>")
	return buf.String()
}
