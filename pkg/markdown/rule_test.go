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

func Test_Markdown_Rule(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "dashes rule",
			input:    "---",
			expected: "<doc><hr/></doc>",
		},
		{
			name:     "long dashes rule",
			input:    "----------",
			expected: "<doc><hr/></doc>",
		},
		{
			name:     "rule between paragraphs",
			input:    "Before\n\n---\n\nAfter",
			expected: "<doc><para>Before</para><hr/><para>After</para></doc>",
		},
		{
			name:     "rule after heading",
			input:    "# Heading\n\n---",
			expected: "<doc><h1>Heading</h1><hr/></doc>",
		},
		{
			name:     "multiple rules",
			input:    "---\n\n---\n\n---",
			expected: "<doc><hr/><hr/><hr/></doc>",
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
