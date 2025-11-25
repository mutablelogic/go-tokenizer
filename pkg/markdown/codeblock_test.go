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

func Test_Markdown_CodeBlock(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "simple code block",
			input:    "```\ncode\n```",
			expected: "<doc><pre>code\n</pre></doc>",
		},
		{
			name:     "code block with language",
			input:    "```go\nfmt.Println()\n```",
			expected: "<doc><pre lang=\"go\">fmt.Println()\n</pre></doc>",
		},
		{
			name:     "code block with multiple lines",
			input:    "```\nline1\nline2\nline3\n```",
			expected: "<doc><pre>line1\nline2\nline3\n</pre></doc>",
		},
		{
			name:     "code block preserves whitespace",
			input:    "```\n  indented\n    more indented\n```",
			expected: "<doc><pre>  indented\n    more indented\n</pre></doc>",
		},
		{
			name:     "code block between paragraphs",
			input:    "Before\n\n```\ncode\n```\n\nAfter",
			expected: "<doc><para>Before</para><pre>code\n</pre><para>After</para></doc>",
		},
		{
			name:     "code block after heading",
			input:    "# Title\n\n```python\nprint(hello)\n```",
			expected: "<doc><h1>Title</h1><pre lang=\"python\">print(hello)\n</pre></doc>",
		},
		{
			name:     "unclosed code block",
			input:    "```\ncode without closing",
			expected: "<doc><pre>code without closing</pre></doc>",
		},
		{
			name:     "empty code block",
			input:    "```\n```",
			expected: "<doc><pre></pre></doc>",
		},
		{
			name:     "code block with backtick inside",
			input:    "```\nuse `code` here\n```",
			expected: "<doc><pre>use `code` here\n</pre></doc>",
		},
		{
			name:     "code block with double backtick inside",
			input:    "```\nuse ``code`` here\n```",
			expected: "<doc><pre>use ``code`` here\n</pre></doc>",
		},
		{
			name:     "code block with special characters",
			input:    "```\n_not italic_ **not bold**\n```",
			expected: "<doc><pre>_not italic_ **not bold**\n</pre></doc>",
		},
		{
			name:     "code block in blockquote context",
			input:    "> Quote\n\n```\ncode\n```",
			expected: "<doc><blockquote><para>Quote</para></blockquote><pre>code\n</pre></doc>",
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
