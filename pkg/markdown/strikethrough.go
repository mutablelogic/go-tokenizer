package markdown

import (
	"fmt"
	"strings"

	ast "github.com/mutablelogic/go-tokenizer/pkg/ast"
)

///////////////////////////////////////////////////////////////////////////////
// TYPES

// Strikethrough represents strikethrough text in Markdown (~~deleted~~).
type Strikethrough struct {
	children []ast.Node
}

///////////////////////////////////////////////////////////////////////////////
// LIFECYCLE

// NewStrikethrough creates a new empty Strikethrough node.
func NewStrikethrough() *Strikethrough {
	return &Strikethrough{}
}

///////////////////////////////////////////////////////////////////////////////
// PUBLIC METHODS

// Kind returns the AST node kind for this strikethrough.
func (s *Strikethrough) Kind() ast.Kind {
	return ast.Strikethrough
}

// Children returns the child nodes contained within this strikethrough.
func (s *Strikethrough) Children() []ast.Node {
	return s.children
}

// Append adds a child node to this strikethrough.
func (s *Strikethrough) Append(child ast.Node) {
	s.children = append(s.children, child)
}

// String returns an HTML representation of the strikethrough.
func (s *Strikethrough) String() string {
	var buf strings.Builder
	buf.WriteString("<del>")
	for _, child := range s.children {
		buf.WriteString(fmt.Sprint(child))
	}
	buf.WriteString("</del>")
	return buf.String()
}
