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

func Test_Markdown_Blockquote(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "simple blockquote",
			input:    "> Quote",
			expected: "<doc><blockquote><para>Quote</para></blockquote></doc>",
		},
		{
			name:     "blockquote with multiple words",
			input:    "> Hello World",
			expected: "<doc><blockquote><para>Hello World</para></blockquote></doc>",
		},
		{
			name:     "blockquote multiline",
			input:    "> Line one\n> Line two",
			expected: "<doc><blockquote><para>Line one Line two</para></blockquote></doc>",
		},
		{
			name:     "blockquote with emphasis",
			input:    "> Hello _World_",
			expected: "<doc><blockquote><para>Hello <em>World</em></para></blockquote></doc>",
		},
		{
			name:     "blockquote with strong",
			input:    "> Hello __World__",
			expected: "<doc><blockquote><para>Hello <strong>World</strong></para></blockquote></doc>",
		},
		{
			name:     "blockquote with code",
			input:    "> Hello `World`",
			expected: "<doc><blockquote><para>Hello <code>World</code></para></blockquote></doc>",
		},
		{
			name:     "blockquote then paragraph",
			input:    "> Quote\n\nParagraph",
			expected: "<doc><blockquote><para>Quote</para></blockquote><para>Paragraph</para></doc>",
		},
		{
			name:     "paragraph then blockquote",
			input:    "Paragraph\n\n> Quote",
			expected: "<doc><para>Paragraph</para><blockquote><para>Quote</para></blockquote></doc>",
		},
		{
			name:     "blockquote with link",
			input:    "> Visit [here](http://example.com)",
			expected: "<doc><blockquote><para>Visit <a href=\"http://example.com\">here</a></para></blockquote></doc>",
		},
		{
			name:     "blockquote with image",
			input:    "> ![logo](http://example.com/logo.png)",
			expected: "<doc><blockquote><para><img src=\"http://example.com/logo.png\" alt=\"logo\"/></para></blockquote></doc>",
		},
		{
			name:     "blockquote with strikethrough",
			input:    "> This is ~~deleted~~ text",
			expected: "<doc><blockquote><para>This is <del>deleted</del> text</para></blockquote></doc>",
		},
		{
			name:     "blockquote with asterisk emphasis",
			input:    "> Hello *World*",
			expected: "<doc><blockquote><para>Hello <em>World</em></para></blockquote></doc>",
		},
		{
			name:     "blockquote with asterisk strong",
			input:    "> Hello **World**",
			expected: "<doc><blockquote><para>Hello <strong>World</strong></para></blockquote></doc>",
		},
		{
			name:     "multiple blockquotes",
			input:    "> First\n\n> Second",
			expected: "<doc><blockquote><para>First</para></blockquote><blockquote><para>Second</para></blockquote></doc>",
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
