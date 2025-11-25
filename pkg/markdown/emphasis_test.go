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

func Test_Markdown_Emphasis(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "simple emphasis",
			input:    "_italic_",
			expected: "<doc><para><em>italic</em></para></doc>",
		},
		{
			name:     "emphasis in sentence",
			input:    "This is _italic_ text",
			expected: "<doc><para>This is <em>italic</em> text</para></doc>",
		},
		{
			name:     "emphasis at start",
			input:    "_italic_ at start",
			expected: "<doc><para><em>italic</em> at start</para></doc>",
		},
		{
			name:     "emphasis at end",
			input:    "at end _italic_",
			expected: "<doc><para>at end <em>italic</em></para></doc>",
		},
		{
			name:     "multiple emphasis",
			input:    "_one_ and _two_",
			expected: "<doc><para><em>one</em> and <em>two</em></para></doc>",
		},
		{
			name:     "emphasis with multiple words",
			input:    "_multiple words here_",
			expected: "<doc><para><em>multiple words here</em></para></doc>",
		},
		{
			name:     "unclosed emphasis at end of line",
			input:    "_missing end",
			expected: "<doc><para><em>missing end</em></para></doc>",
		},
		{
			name:     "unclosed emphasis at paragraph break",
			input:    "_missing end\n\n_next paragraph",
			expected: "<doc><para><em>missing end</em></para><para><em>next paragraph</em></para></doc>",
		},
		{
			name:     "unclosed emphasis at EOF",
			input:    "text _unclosed",
			expected: "<doc><para>text <em>unclosed</em></para></doc>",
		},
		{
			name:     "asterisk emphasis",
			input:    "*italic*",
			expected: "<doc><para><em>italic</em></para></doc>",
		},
		{
			name:     "asterisk emphasis in sentence",
			input:    "This is *italic* text",
			expected: "<doc><para>This is <em>italic</em> text</para></doc>",
		},
		{
			name:     "asterisk emphasis multiple words",
			input:    "*multiple words here*",
			expected: "<doc><para><em>multiple words here</em></para></doc>",
		},
		{
			name:     "mixed underscore and asterisk emphasis",
			input:    "_one_ and *two*",
			expected: "<doc><para><em>one</em> and <em>two</em></para></doc>",
		},
		{
			name:     "unclosed asterisk emphasis",
			input:    "*missing end",
			expected: "<doc><para><em>missing end</em></para></doc>",
		},
		{
			name:     "emphasis in heading",
			input:    "# Hello _World_",
			expected: "<doc><h1>Hello <em>World</em></h1></doc>",
		},
		{
			name:     "emphasis in blockquote",
			input:    "> Hello _World_",
			expected: "<doc><blockquote><para>Hello <em>World</em></para></blockquote></doc>",
		},
		{
			name:     "adjacent emphasis spans",
			input:    "_one__two_",
			expected: "<doc><para><em>one</em><em>two</em></para></doc>",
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
