// Package ast defines the abstract syntax tree node types used by parsers.
// It provides a common Node interface that all AST nodes implement,
// allowing uniform traversal of syntax trees.
package ast

///////////////////////////////////////////////////////////////////////////////
// TYPES

// Node is the interface implemented by all AST nodes.
// It provides methods for inspecting the node's type and accessing child nodes.
type Node interface {
	// Kind returns the type of this node (e.g., Document, Paragraph, Text).
	Kind() Kind

	// Children returns the immediate child nodes of this node.
	// Leaf nodes (like Text) return nil.
	Children() []Node
}

// WalkFunc is the function signature for the callback used by Walk.
// It receives the current node and its depth in the tree (0 for root).
// Return an error to stop walking, or nil to continue.
type WalkFunc func(node Node, depth int) error

///////////////////////////////////////////////////////////////////////////////
// PUBLIC FUNCTIONS

// Walk traverses the AST starting from the given node, calling fn for each node
// in depth-first pre-order (parent before children). The depth parameter indicates
// how deep in the tree the current node is (0 for the root).
// If fn returns an error, walking stops and that error is returned.
func Walk(node Node, fn WalkFunc) error {
	return walk(node, fn, 0)
}

///////////////////////////////////////////////////////////////////////////////
// PRIVATE FUNCTIONS

func walk(node Node, fn WalkFunc, depth int) error {
	if node == nil {
		return nil
	}
	// Visit this node
	if err := fn(node, depth); err != nil {
		return err
	}
	// Visit children
	for _, child := range node.Children() {
		if err := walk(child, fn, depth+1); err != nil {
			return err
		}
	}
	return nil
}
