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

func Test_Markdown_Strong(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "simple strong",
			input:    "__bold__",
			expected: "<doc><para><strong>bold</strong></para></doc>",
		},
		{
			name:     "strong in sentence",
			input:    "This is __bold__ text",
			expected: "<doc><para>This is <strong>bold</strong> text</para></doc>",
		},
		{
			name:     "strong at start",
			input:    "__bold__ at start",
			expected: "<doc><para><strong>bold</strong> at start</para></doc>",
		},
		{
			name:     "strong at end",
			input:    "at end __bold__",
			expected: "<doc><para>at end <strong>bold</strong></para></doc>",
		},
		{
			name:     "multiple strong",
			input:    "__one__ and __two__",
			expected: "<doc><para><strong>one</strong> and <strong>two</strong></para></doc>",
		},
		{
			name:     "strong with multiple words",
			input:    "__multiple words here__",
			expected: "<doc><para><strong>multiple words here</strong></para></doc>",
		},
		{
			name:     "unclosed strong at end of line",
			input:    "__missing end",
			expected: "<doc><para><strong>missing end</strong></para></doc>",
		},
		{
			name:     "unclosed strong at paragraph break",
			input:    "__missing end\n\nnext paragraph",
			expected: "<doc><para><strong>missing end</strong></para><para>next paragraph</para></doc>",
		},
		{
			name:     "unclosed strong with single underscore",
			input:    "__missing_ end",
			expected: "<doc><para><strong>missing_ end</strong></para></doc>",
		},
		{
			name:     "asterisk strong",
			input:    "**bold**",
			expected: "<doc><para><strong>bold</strong></para></doc>",
		},
		{
			name:     "asterisk strong in sentence",
			input:    "This is **bold** text",
			expected: "<doc><para>This is <strong>bold</strong> text</para></doc>",
		},
		{
			name:     "asterisk strong multiple words",
			input:    "**multiple words here**",
			expected: "<doc><para><strong>multiple words here</strong></para></doc>",
		},
		{
			name:     "mixed underscore and asterisk strong",
			input:    "__one__ and **two**",
			expected: "<doc><para><strong>one</strong> and <strong>two</strong></para></doc>",
		},
		{
			name:     "unclosed asterisk strong",
			input:    "**missing end",
			expected: "<doc><para><strong>missing end</strong></para></doc>",
		},
		{
			name:     "asterisk strong with single asterisk inside",
			input:    "**missing* end**",
			expected: "<doc><para><strong>missing* end</strong></para></doc>",
		},
		// Edge cases - inline formatting is now supported inside strong
		{
			name:     "strong in heading",
			input:    "# Hello __World__",
			expected: "<doc><h1>Hello <strong>World</strong></h1></doc>",
		},
		{
			name:     "strong in blockquote",
			input:    "> This is __bold__ quoted",
			expected: "<doc><blockquote><para>This is <strong>bold</strong> quoted</para></blockquote></doc>",
		},
		{
			name:     "adjacent strong spans",
			input:    "__one____two__",
			expected: "<doc><para><strong>one</strong><strong>two</strong></para></doc>",
		},
		{
			name:     "strong with emphasis inside",
			input:    "__bold and _italic_ inside__",
			expected: "<doc><para><strong>bold and <em>italic</em> inside</strong></para></doc>",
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

// Additional edge cases for parseStrong coverage
func Test_Markdown_Strong_NestedFormatting(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		// Nested formatting inside strong (using ** for strong)
		{
			name:     "asterisk strong with code inside",
			input:    "**bold `code` here**",
			expected: "<doc><para><strong>bold <code>code</code> here</strong></para></doc>",
		},
		{
			name:     "asterisk strong with link inside",
			input:    "**bold [link](http://x.com) here**",
			expected: "<doc><para><strong>bold <a href=\"http://x.com\">link</a> here</strong></para></doc>",
		},
		{
			name:     "asterisk strong with autolink inside",
			input:    "**visit <http://x.com> now**",
			expected: "<doc><para><strong>visit <a href=\"http://x.com\">http://x.com</a> now</strong></para></doc>",
		},
		{
			name:     "asterisk strong with image inside",
			input:    "**see ![img](http://i.png) here**",
			expected: "<doc><para><strong>see <img src=\"http://i.png\" alt=\"img\"/> here</strong></para></doc>",
		},
		{
			name:     "asterisk strong with strikethrough inside",
			input:    "**bold ~~del~~ here**",
			expected: "<doc><para><strong>bold <del>del</del> here</strong></para></doc>",
		},
		{
			name:     "asterisk strong with single tilde inside",
			input:    "**has ~ tilde**",
			expected: "<doc><para><strong>has ~ tilde</strong></para></doc>",
		},
		{
			name:     "asterisk strong with underscore emphasis inside",
			input:    "**bold _italic_ here**",
			expected: "<doc><para><strong>bold <em>italic</em> here</strong></para></doc>",
		},
		{
			name:     "asterisk strong with double underscore inside",
			input:    "**bold __nested__ here**",
			expected: "<doc><para><strong>bold <strong>nested</strong> here</strong></para></doc>",
		},
		{
			name:     "asterisk strong with exclamation not followed by bracket",
			input:    "**wow! amazing**",
			expected: "<doc><para><strong>wow! amazing</strong></para></doc>",
		},
		// Nested formatting inside strong (using __ for strong)
		{
			name:     "underscore strong with asterisk emphasis inside",
			input:    "__bold *italic* here__",
			expected: "<doc><para><strong>bold <em>italic</em> here</strong></para></doc>",
		},
		{
			name:     "underscore strong with double asterisk inside",
			input:    "__bold **nested** here__",
			expected: "<doc><para><strong>bold <strong>nested</strong> here</strong></para></doc>",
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
