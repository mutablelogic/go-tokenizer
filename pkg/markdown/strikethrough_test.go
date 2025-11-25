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

func Test_Markdown_Strikethrough(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "simple strikethrough",
			input:    "~~deleted~~",
			expected: "<doc><para><del>deleted</del></para></doc>",
		},
		{
			name:     "strikethrough in sentence",
			input:    "This is ~~deleted~~ text",
			expected: "<doc><para>This is <del>deleted</del> text</para></doc>",
		},
		{
			name:     "strikethrough at start",
			input:    "~~deleted~~ at start",
			expected: "<doc><para><del>deleted</del> at start</para></doc>",
		},
		{
			name:     "strikethrough at end",
			input:    "at end ~~deleted~~",
			expected: "<doc><para>at end <del>deleted</del></para></doc>",
		},
		{
			name:     "multiple strikethrough",
			input:    "~~one~~ and ~~two~~",
			expected: "<doc><para><del>one</del> and <del>two</del></para></doc>",
		},
		{
			name:     "strikethrough with multiple words",
			input:    "~~multiple words here~~",
			expected: "<doc><para><del>multiple words here</del></para></doc>",
		},
		{
			name:     "unclosed strikethrough",
			input:    "~~missing end",
			expected: "<doc><para><del>missing end</del></para></doc>",
		},
		{
			name:     "strikethrough with single tilde inside",
			input:    "~~has ~ inside~~",
			expected: "<doc><para><del>has ~ inside</del></para></doc>",
		},
		{
			name:     "strikethrough in heading",
			input:    "# Hello ~~World~~",
			expected: "<doc><h1>Hello <del>World</del></h1></doc>",
		},
		{
			name:     "strikethrough in blockquote",
			input:    "> Hello ~~World~~",
			expected: "<doc><blockquote><para>Hello <del>World</del></para></blockquote></doc>",
		},
		// Edge cases - inline formatting is now supported inside strikethrough
		{
			name:     "strikethrough with emphasis inside",
			input:    "~~deleted and _italic_~~",
			expected: "<doc><para><del>deleted and <em>italic</em></del></para></doc>",
		},
		{
			name:     "strikethrough with strong inside",
			input:    "~~deleted and __bold__~~",
			expected: "<doc><para><del>deleted and <strong>bold</strong></del></para></doc>",
		},
		{
			name:     "adjacent strikethrough spans",
			input:    "~~one~~~~two~~",
			expected: "<doc><para><del>one</del><del>two</del></para></doc>",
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
