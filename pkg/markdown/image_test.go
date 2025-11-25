package markdown_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/mutablelogic/go-tokenizer"
	"github.com/mutablelogic/go-tokenizer/pkg/ast"
	"github.com/mutablelogic/go-tokenizer/pkg/markdown"
	"github.com/stretchr/testify/assert"
)

func Test_Markdown_Image(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "simple image",
			input:    "![alt](http://example.com/img.png)",
			expected: "<doc><para><img src=\"http://example.com/img.png\" alt=\"alt\"/></para></doc>",
		},
		{
			name:     "image with alt text",
			input:    "![my image](http://example.com/img.png)",
			expected: "<doc><para><img src=\"http://example.com/img.png\" alt=\"my image\"/></para></doc>",
		},
		{
			name:     "image in sentence",
			input:    "Here is ![an image](http://example.com/img.png) inline",
			expected: "<doc><para>Here is <img src=\"http://example.com/img.png\" alt=\"an image\"/> inline</para></doc>",
		},
		{
			name:     "image at start",
			input:    "![img](http://example.com/img.png) at start",
			expected: "<doc><para><img src=\"http://example.com/img.png\" alt=\"img\"/> at start</para></doc>",
		},
		{
			name:     "image at end",
			input:    "at end ![img](http://example.com/img.png)",
			expected: "<doc><para>at end <img src=\"http://example.com/img.png\" alt=\"img\"/></para></doc>",
		},
		{
			name:     "image in heading",
			input:    "# Title ![logo](http://example.com/logo.png)",
			expected: "<doc><h1>Title <img src=\"http://example.com/logo.png\" alt=\"logo\"/></h1></doc>",
		},
		{
			name:     "image in blockquote",
			input:    "> ![img](http://example.com/img.png)",
			expected: "<doc><blockquote><para><img src=\"http://example.com/img.png\" alt=\"img\"/></para></blockquote></doc>",
		},
		{
			name:     "unclosed bracket",
			input:    "![unclosed image",
			expected: "<doc><para>![unclosed image</para></doc>",
		},
		{
			name:     "bracket without url",
			input:    "![alt] without url",
			expected: "<doc><para>![alt] without url</para></doc>",
		},
		{
			name:     "exclamation without bracket",
			input:    "Hello! World",
			expected: "<doc><para>Hello! World</para></doc>",
		},
		{
			name:     "multiple images in paragraph",
			input:    "![one](http://one.png) and ![two](http://two.png)",
			expected: "<doc><para><img src=\"http://one.png\" alt=\"one\"/> and <img src=\"http://two.png\" alt=\"two\"/></para></doc>",
		},
		{
			name:     "image with empty alt",
			input:    "![](http://example.com/img.png)",
			expected: "<doc><para><img src=\"http://example.com/img.png\" alt=\"\"/></para></doc>",
		},
		{
			name:     "image next to link",
			input:    "![img](http://img.png) [link](http://link.com)",
			expected: "<doc><para><img src=\"http://img.png\" alt=\"img\"/> <a href=\"http://link.com\">link</a></para></doc>",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert := assert.New(t)
			doc := markdown.Parse(strings.NewReader(test.input), tokenizer.Pos{})

			assert.NotNil(doc)
			assert.Equal(ast.Document, doc.Kind())
			assert.Equal(test.expected, fmt.Sprint(doc))
		})
	}
}
