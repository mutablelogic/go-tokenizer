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

func Test_Markdown_Paragraph(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "empty",
			input:    "",
			expected: "<doc></doc>",
		},
		{
			name:     "single word",
			input:    "Hello",
			expected: "<doc><para>Hello</para></doc>",
		},
		{
			name:     "multiple words",
			input:    "Hello world",
			expected: "<doc><para>Hello world</para></doc>",
		},
		{
			name:     "two paragraphs",
			input:    "First\n\nSecond",
			expected: "<doc><para>First</para><para>Second</para></doc>",
		},
		{
			name:     "paragraph with multiple words",
			input:    "Hello world foo bar",
			expected: "<doc><para>Hello world foo bar</para></doc>",
		},
		{
			name:     "apostrophe in prose",
			input:    "Select a story's top-right link to inspect its component documentation.",
			expected: "<doc><para>Select a story's top-right link to inspect its component documentation.</para></doc>",
		},
		{
			name:     "double quotes in prose",
			input:    "The \"docs\" panel should stay open.",
			expected: "<doc><para>The \"docs\" panel should stay open.</para></doc>",
		},
		{
			name:     "multiple paragraphs multiple words",
			input:    "Hello world\n\nFoo bar baz",
			expected: "<doc><para>Hello world</para><para>Foo bar baz</para></doc>",
		},
		{
			name:     "single newline continues paragraph",
			input:    "Hello\nworld",
			expected: "<doc><para>Hello world</para></doc>",
		},
		{
			name:     "triple newline",
			input:    "First\n\n\nSecond",
			expected: "<doc><para>First</para><para>Second</para></doc>",
		},
		{
			name:     "three paragraphs",
			input:    "First\n\nSecond\n\nThird",
			expected: "<doc><para>First</para><para>Second</para><para>Third</para></doc>",
		},
		{
			name:     "four paragraphs",
			input:    "One\n\nTwo\n\nThree\n\nFour",
			expected: "<doc><para>One</para><para>Two</para><para>Three</para><para>Four</para></doc>",
		},
		{
			name:     "paragraphs with varying content",
			input:    "Short\n\nA longer paragraph here\n\nAnother one\n\nFinal",
			expected: "<doc><para>Short</para><para>A longer paragraph here</para><para>Another one</para><para>Final</para></doc>",
		},
		{
			name:     "paragraphs with line continuations",
			input:    "First line\ncontinues here\n\nSecond para\nalso continues\n\nThird",
			expected: "<doc><para>First line continues here</para><para>Second para also continues</para><para>Third</para></doc>",
		},
		{
			name:     "leading blank lines",
			input:    "\n\nFirst\n\nSecond",
			expected: "<doc><para>First</para><para>Second</para></doc>",
		},
		{
			name:     "trailing blank lines",
			input:    "First\n\nSecond\n\n",
			expected: "<doc><para>First</para><para>Second</para></doc>",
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
