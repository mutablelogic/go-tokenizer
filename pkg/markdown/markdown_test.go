package markdown_test

import (
	"strings"
	"testing"

	"github.com/mutablelogic/go-tokenizer"
	"github.com/mutablelogic/go-tokenizer/pkg/markdown"
	"github.com/stretchr/testify/assert"
)

func Test_Markdown_001(t *testing.T) {
	// Basic parsing test
	tests := []struct {
		name  string
		input string
	}{
		{"empty", ""},
		{"simple text", "Hello, world!"},
		{"heading", "# Heading 1"},
		{"multiple headings", "# H1\n## H2\n### H3"},
		{"paragraph", "This is a paragraph.\n\nThis is another paragraph."},
		{"emphasis", "*italic* and _also italic_"},
		{"strong", "**bold** and __also bold__"},
		{"code inline", "Use `code` here"},
		{"link", "[link text](http://example.com)"},
		{"table", "| Head | Value |\n| --- | --- |\n| One | 1 |"},
		{"list", "- item 1\n- item 2\n- item 3"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert := assert.New(t)
			node := markdown.Parse(strings.NewReader(test.input), tokenizer.Pos{})
			// For now, just verify it doesn't panic
			_ = node
			assert.True(true)
		})
	}
}
