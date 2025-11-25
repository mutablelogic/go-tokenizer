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

func Test_Markdown_Heading(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "h1",
			input:    "# Heading",
			expected: "<doc><h1>Heading</h1></doc>",
		},
		{
			name:     "h2",
			input:    "## Heading",
			expected: "<doc><h2>Heading</h2></doc>",
		},
		{
			name:     "h3",
			input:    "### Heading",
			expected: "<doc><h3>Heading</h3></doc>",
		},
		{
			name:     "h4",
			input:    "#### Heading",
			expected: "<doc><h4>Heading</h4></doc>",
		},
		{
			name:     "h5",
			input:    "##### Heading",
			expected: "<doc><h5>Heading</h5></doc>",
		},
		{
			name:     "h6",
			input:    "###### Heading",
			expected: "<doc><h6>Heading</h6></doc>",
		},
		{
			name:     "h1 with multiple words",
			input:    "# Hello World",
			expected: "<doc><h1>Hello World</h1></doc>",
		},
		{
			name:     "h1 with emphasis",
			input:    "# Hello _World_",
			expected: "<doc><h1>Hello <em>World</em></h1></doc>",
		},
		{
			name:     "h1 with strong",
			input:    "# Hello __World__",
			expected: "<doc><h1>Hello <strong>World</strong></h1></doc>",
		},
		{
			name:     "h1 with code",
			input:    "# Hello `World`",
			expected: "<doc><h1>Hello <code>World</code></h1></doc>",
		},
		{
			name:     "multiple headings",
			input:    "# First\n## Second\n### Third",
			expected: "<doc><h1>First</h1><h2>Second</h2><h3>Third</h3></doc>",
		},
		{
			name:     "heading then paragraph",
			input:    "# Heading\n\nParagraph text",
			expected: "<doc><h1>Heading</h1><para>Paragraph text</para></doc>",
		},
		{
			name:     "paragraph then heading",
			input:    "Paragraph text\n\n# Heading",
			expected: "<doc><para>Paragraph text</para><h1>Heading</h1></doc>",
		},
		{
			name:     "seven hashes becomes h6",
			input:    "####### Heading",
			expected: "<doc><h6>Heading</h6></doc>",
		},
		{
			name:     "many hashes becomes h6",
			input:    "########## Heading",
			expected: "<doc><h6>Heading</h6></doc>",
		},
		// Edge cases
		{
			name:     "heading with link",
			input:    "# Click [here](http://example.com)",
			expected: "<doc><h1>Click <a href=\"http://example.com\">here</a></h1></doc>",
		},
		{
			name:     "heading with image",
			input:    "# Logo ![alt](http://img.png)",
			expected: "<doc><h1>Logo <img src=\"http://img.png\" alt=\"alt\"/></h1></doc>",
		},
		{
			name:     "heading with strikethrough",
			input:    "# Hello ~~World~~",
			expected: "<doc><h1>Hello <del>World</del></h1></doc>",
		},
		{
			name:     "heading with multiple formatting",
			input:    "# __Bold__ and _italic_ and `code`",
			expected: "<doc><h1><strong>Bold</strong> and <em>italic</em> and <code>code</code></h1></doc>",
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
