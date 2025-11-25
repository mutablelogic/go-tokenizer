package markdown

import (
	"fmt"

	ast "github.com/mutablelogic/go-tokenizer/pkg/ast"
)

///////////////////////////////////////////////////////////////////////////////
// TYPES

// Image represents an image in Markdown (![alt](url)).
type Image struct {
	url string
	alt string
}

///////////////////////////////////////////////////////////////////////////////
// LIFECYCLE

// NewImage creates a new Image node with the given alt text and URL.
func NewImage(alt, url string) *Image {
	return &Image{alt: alt, url: url}
}

///////////////////////////////////////////////////////////////////////////////
// PUBLIC METHODS

// Kind returns the AST node kind for this image.
func (i *Image) Kind() ast.Kind {
	return ast.Image
}

// Children returns the child nodes (images have no children).
func (i *Image) Children() []ast.Node {
	return nil
}

// URL returns the image's source URL.
func (i *Image) URL() string {
	return i.url
}

// Alt returns the image's alt text.
func (i *Image) Alt() string {
	return i.alt
}

// String returns an HTML representation of the image.
func (i *Image) String() string {
	return fmt.Sprintf("<img src=%q alt=%q/>", i.url, i.alt)
}
