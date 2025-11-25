package markdown

import (
	ast "github.com/mutablelogic/go-tokenizer/pkg/ast"
)

///////////////////////////////////////////////////////////////////////////////
// TYPES

// Rule represents a horizontal rule in Markdown (---, ***, or ___).
type Rule struct{}

///////////////////////////////////////////////////////////////////////////////
// LIFECYCLE

// NewRule creates a new Rule node.
func NewRule() *Rule {
	return &Rule{}
}

///////////////////////////////////////////////////////////////////////////////
// PUBLIC METHODS

// Kind returns the AST node kind for this rule.
func (r *Rule) Kind() ast.Kind {
	return ast.HorizontalRule
}

// Children returns nil as rules have no children.
func (r *Rule) Children() []ast.Node {
	return nil
}

// String returns an HTML representation of the rule.
func (r *Rule) String() string {
	return "<hr/>"
}
