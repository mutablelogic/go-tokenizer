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

func Test_Markdown_Link(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "simple link",
			input:    "[click](http://example.com)",
			expected: "<doc><para><a href=\"http://example.com\">click</a></para></doc>",
		},
		{
			name:     "link with text",
			input:    "[click here](http://example.com)",
			expected: "<doc><para><a href=\"http://example.com\">click here</a></para></doc>",
		},
		{
			name:     "link in sentence",
			input:    "Visit [our site](http://example.com) today",
			expected: "<doc><para>Visit <a href=\"http://example.com\">our site</a> today</para></doc>",
		},
		{
			name:     "link at start",
			input:    "[link](http://example.com) at start",
			expected: "<doc><para><a href=\"http://example.com\">link</a> at start</para></doc>",
		},
		{
			name:     "link at end",
			input:    "at end [link](http://example.com)",
			expected: "<doc><para>at end <a href=\"http://example.com\">link</a></para></doc>",
		},
		{
			name:     "multiple links",
			input:    "[one](http://one.com) and [two](http://two.com)",
			expected: "<doc><para><a href=\"http://one.com\">one</a> and <a href=\"http://two.com\">two</a></para></doc>",
		},
		{
			name:     "link in heading",
			input:    "# Hello [World](http://world.com)",
			expected: "<doc><h1>Hello <a href=\"http://world.com\">World</a></h1></doc>",
		},
		{
			name:     "link in blockquote",
			input:    "> Visit [here](http://example.com)",
			expected: "<doc><blockquote><para>Visit <a href=\"http://example.com\">here</a></para></blockquote></doc>",
		},
		{
			name:     "unclosed bracket",
			input:    "[unclosed link",
			expected: "<doc><para>[unclosed link</para></doc>",
		},
		{
			name:     "bracket without url",
			input:    "[text] without url",
			expected: "<doc><para>[text] without url</para></doc>",
		},
		{
			name:     "autolink",
			input:    "<http://example.com>",
			expected: "<doc><para><a href=\"http://example.com\">http://example.com</a></para></doc>",
		},
		{
			name:     "autolink in sentence",
			input:    "Visit <http://example.com> today",
			expected: "<doc><para>Visit <a href=\"http://example.com\">http://example.com</a> today</para></doc>",
		},
		{
			name:     "autolink at start",
			input:    "<http://example.com> at start",
			expected: "<doc><para><a href=\"http://example.com\">http://example.com</a> at start</para></doc>",
		},
		{
			name:     "autolink at end",
			input:    "at end <http://example.com>",
			expected: "<doc><para>at end <a href=\"http://example.com\">http://example.com</a></para></doc>",
		},
		{
			name:     "autolink in heading",
			input:    "# Visit <http://example.com>",
			expected: "<doc><h1>Visit <a href=\"http://example.com\">http://example.com</a></h1></doc>",
		},
		{
			name:     "autolink in blockquote",
			input:    "> Visit <http://example.com>",
			expected: "<doc><blockquote><para>Visit <a href=\"http://example.com\">http://example.com</a></para></blockquote></doc>",
		},
		{
			name:     "unclosed autolink",
			input:    "<http://example.com",
			expected: "<doc><para><http://example.com</para></doc>",
		},
		// Edge cases - inline formatting is now supported inside link text
		{
			name:     "link with emphasis in text",
			input:    "[_italic_ link](http://example.com)",
			expected: "<doc><para><a href=\"http://example.com\"><em>italic</em> link</a></para></doc>",
		},
		{
			name:     "link with strong in text",
			input:    "[__bold__ link](http://example.com)",
			expected: "<doc><para><a href=\"http://example.com\"><strong>bold</strong> link</a></para></doc>",
		},
		{
			name:     "link next to image",
			input:    "[link](http://example.com)![alt](http://img.png)",
			expected: "<doc><para><a href=\"http://example.com\">link</a><img src=\"http://img.png\" alt=\"alt\"/></para></doc>",
		},
		{
			name:     "link with code in text",
			input:    "[`code` link](http://example.com)",
			expected: "<doc><para><a href=\"http://example.com\"><code>code</code> link</a></para></doc>",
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
