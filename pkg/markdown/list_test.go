package markdown_test

import (
	"fmt"
	"strings"
	"testing"

	// Packages
	tokenizer "github.com/mutablelogic/go-tokenizer"
	markdown "github.com/mutablelogic/go-tokenizer/pkg/markdown"

	// Namespace imports
	. "github.com/stretchr/testify/assert"
)

func Test_Markdown_List(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		output string
	}{
		// Basic list with dash
		{"single_item_dash", "- item", "<doc><ul><li>item</li></ul></doc>"},
		{"two_items_dash", "- item 1\n- item 2", "<doc><ul><li>item 1</li><li>item 2</li></ul></doc>"},
		{"three_items_dash", "- item 1\n- item 2\n- item 3", "<doc><ul><li>item 1</li><li>item 2</li><li>item 3</li></ul></doc>"},

		// Basic list with plus
		{"single_item_plus", "+ item", "<doc><ul><li>item</li></ul></doc>"},
		{"two_items_plus", "+ item 1\n+ item 2", "<doc><ul><li>item 1</li><li>item 2</li></ul></doc>"},

		// Basic list with asterisk
		{"single_item_asterisk", "* item", "<doc><ul><li>item</li></ul></doc>"},
		{"two_items_asterisk", "* item 1\n* item 2", "<doc><ul><li>item 1</li><li>item 2</li></ul></doc>"},

		// List with inline formatting
		{"list_with_emphasis", "- _italic_ item", "<doc><ul><li><em>italic</em> item</li></ul></doc>"},
		{"list_with_strong", "- __bold__ item", "<doc><ul><li><strong>bold</strong> item</li></ul></doc>"},
		{"list_with_code", "- `code` item", "<doc><ul><li><code>code</code> item</li></ul></doc>"},
		{"list_with_link", "- [link](http://example.com)", "<doc><ul><li><a href=\"http://example.com\">link</a></li></ul></doc>"},
		{"list_with_strikethrough", "- ~~deleted~~ item", "<doc><ul><li><del>deleted</del> item</li></ul></doc>"},

		// List followed by other content
		{"list_then_paragraph", "- item\n\nparagraph", "<doc><ul><li>item</li></ul><para>paragraph</para></doc>"},
		{"paragraph_then_list", "paragraph\n\n- item", "<doc><para>paragraph</para><ul><li>item</li></ul></doc>"},
		{"list_then_heading", "- item\n\n# heading", "<doc><ul><li>item</li></ul><h1>heading</h1></doc>"},

		// Multiple words in list item
		{"list_item_multiple_words", "- first second third", "<doc><ul><li>first second third</li></ul></doc>"},

		// Empty list item
		{"empty_list_item", "- \n- item", "<doc><ul><li></li><li>item</li></ul></doc>"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := markdown.Parse(strings.NewReader(tt.input), tokenizer.Pos{})
			Equal(t, tt.output, fmt.Sprint(doc))
		})
	}
}

func Test_Markdown_List_EdgeCases(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		output string
	}{
		// Dash without space is not a list
		{"dash_no_space", "-item", "<doc><para>-item</para></doc>"},

		// Mixed markers create separate lists (each marker type is its own list)
		// Current behavior: markers must match to continue the list
		{"mixed_markers_dash_plus", "- item 1\n+ item 2", "<doc><ul><li>item 1</li></ul><ul><li>item 2</li></ul></doc>"},

		// List followed by horizontal rule
		{"list_then_rule", "- item\n\n---", "<doc><ul><li>item</li></ul><hr/></doc>"},

		// Horizontal rule looks like list continuation but isn't
		// Three dashes at start of line after list = horizontal rule parsing context
		// This is an edge case - the --- is consumed trying to parse as list continuation
		{"list_then_immediate_rule", "- item\n---", "<doc><ul><li>item</li></ul></doc>"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := markdown.Parse(strings.NewReader(tt.input), tokenizer.Pos{})
			Equal(t, tt.output, fmt.Sprint(doc))
		})
	}
}

func Test_Markdown_OrderedList(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		output string
	}{
		// Basic ordered list with period
		{"single_item_period", "1. item", "<doc><ol><li>item</li></ol></doc>"},
		{"two_items_period", "1. item 1\n2. item 2", "<doc><ol><li>item 1</li><li>item 2</li></ol></doc>"},
		{"three_items_period", "1. item 1\n2. item 2\n3. item 3", "<doc><ol><li>item 1</li><li>item 2</li><li>item 3</li></ol></doc>"},

		// Ordered list with parenthesis
		{"single_item_paren", "1) item", "<doc><ol><li>item</li></ol></doc>"},
		{"two_items_paren", "1) item 1\n2) item 2", "<doc><ol><li>item 1</li><li>item 2</li></ol></doc>"},

		// Ordered list with inline formatting
		{"ordered_with_emphasis", "1. _italic_ item", "<doc><ol><li><em>italic</em> item</li></ol></doc>"},
		{"ordered_with_strong", "1. __bold__ item", "<doc><ol><li><strong>bold</strong> item</li></ol></doc>"},
		{"ordered_with_code", "1. `code` item", "<doc><ol><li><code>code</code> item</li></ol></doc>"},
		{"ordered_with_link", "1. [link](http://example.com)", "<doc><ol><li><a href=\"http://example.com\">link</a></li></ol></doc>"},

		// Ordered list followed by other content
		{"ordered_then_paragraph", "1. item\n\nparagraph", "<doc><ol><li>item</li></ol><para>paragraph</para></doc>"},
		{"paragraph_then_ordered", "paragraph\n\n1. item", "<doc><para>paragraph</para><ol><li>item</li></ol></doc>"},

		// Numbers don't have to be sequential (standard Markdown behavior)
		{"non_sequential_numbers", "1. first\n5. second\n3. third", "<doc><ol><li>first</li><li>second</li><li>third</li></ol></doc>"},

		// Multiple words in list item
		{"ordered_multiple_words", "1. first second third", "<doc><ol><li>first second third</li></ol></doc>"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := markdown.Parse(strings.NewReader(tt.input), tokenizer.Pos{})
			Equal(t, tt.output, fmt.Sprint(doc))
		})
	}
}

func Test_Markdown_OrderedList_EdgeCases(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		output string
	}{
		// Number without delimiter is not a list
		{"number_no_delimiter", "1 item", "<doc><para>1 item</para></doc>"},

		// Number with delimiter but no space is not a list
		{"number_delimiter_no_space", "1.item", "<doc><para>1.item</para></doc>"},

		// Mixed ordered and unordered create separate lists
		{"mixed_ordered_unordered", "1. item 1\n- item 2", "<doc><ol><li>item 1</li></ol><ul><li>item 2</li></ul></doc>"},
		{"mixed_unordered_ordered", "- item 1\n1. item 2", "<doc><ul><li>item 1</li></ul><ol><li>item 2</li></ol></doc>"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := markdown.Parse(strings.NewReader(tt.input), tokenizer.Pos{})
			Equal(t, tt.output, fmt.Sprint(doc))
		})
	}
}
