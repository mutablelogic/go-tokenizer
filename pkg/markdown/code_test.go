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

func Test_Markdown_Code(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "simple code",
			input:    "`code`",
			expected: "<doc><para><code>code</code></para></doc>",
		},
		{
			name:     "code in sentence",
			input:    "Use `code` here",
			expected: "<doc><para>Use <code>code</code> here</para></doc>",
		},
		{
			name:     "code at start",
			input:    "`code` at start",
			expected: "<doc><para><code>code</code> at start</para></doc>",
		},
		{
			name:     "code at end",
			input:    "at end `code`",
			expected: "<doc><para>at end <code>code</code></para></doc>",
		},
		{
			name:     "multiple code",
			input:    "`one` and `two`",
			expected: "<doc><para><code>one</code> and <code>two</code></para></doc>",
		},
		{
			name:     "code with spaces",
			input:    "`code with spaces`",
			expected: "<doc><para><code>code with spaces</code></para></doc>",
		},
		{
			name:     "unclosed code at end of line",
			input:    "`missing end",
			expected: "<doc><para><code>missing end</code></para></doc>",
		},
		{
			name:     "unclosed code at paragraph break",
			input:    "`missing end\n\nnext paragraph",
			expected: "<doc><para><code>missing end</code></para><para>next paragraph</para></doc>",
		},
		{
			name:     "unclosed code at EOF",
			input:    "text `unclosed",
			expected: "<doc><para>text <code>unclosed</code></para></doc>",
		},
		// Edge cases
		{
			name:     "code in heading",
			input:    "# Hello `World`",
			expected: "<doc><h1>Hello <code>World</code></h1></doc>",
		},
		{
			name:     "code in blockquote",
			input:    "> Use `code` here",
			expected: "<doc><blockquote><para>Use <code>code</code> here</para></blockquote></doc>",
		},
		{
			name:     "code with special chars preserved",
			input:    "`**not bold** _not italic_`",
			expected: "<doc><para><code>**not bold** _not italic_</code></para></doc>",
		},
		{
			name:     "adjacent code spans",
			input:    "`one``two`",
			expected: "<doc><para><code>one</code><code>two</code></para></doc>",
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
