package markdown_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/mutablelogic/go-tokenizer"
	"github.com/mutablelogic/go-tokenizer/pkg/ast"
	"github.com/mutablelogic/go-tokenizer/pkg/markdown"
	mdhtml "github.com/mutablelogic/go-tokenizer/pkg/markdown/html"
	"github.com/stretchr/testify/assert"
)

func Test_Markdown_Table(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "with header",
			input:    "| Name | Value |\n| --- | --- |\n| One | 1 |\n| Two | 2 |",
			expected: "<doc><table><thead><tr><th>Name</th><th>Value</th></tr></thead><tr><td>One</td><td>1</td></tr><tr><td>Two</td><td>2</td></tr></table></doc>",
		},
		{
			name:     "without header",
			input:    "| One | Two |\n| Three | Four |",
			expected: "<doc><table><tr><td>One</td><td>Two</td></tr><tr><td>Three</td><td>Four</td></tr></table></doc>",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert := assert.New(t)
			doc := markdown.Parse(strings.NewReader(tt.input), tokenizer.Pos{})
			assert.Equal(tt.expected, fmt.Sprintf("%v", doc))
		})
	}
}

func Test_Table_Accessors(t *testing.T) {
	assert := assert.New(t)
	doc := markdown.Parse(strings.NewReader("| Name | Value |\n| --- | --- |\n| One | 1 |"), tokenizer.Pos{})

	children := doc.Children()
	assert.Len(children, 1)
	table, ok := children[0].(*markdown.Table)
	if !assert.True(ok) {
		return
	}

	assert.Equal(ast.Table, table.Kind())
	assert.NotNil(table.Header())
	assert.Len(table.Rows(), 1)

	header := table.Header()
	assert.Equal(ast.TableHeader, header.Kind())
	assert.Len(header.Children(), 2)

	row, ok := table.Rows()[0].(*markdown.TableRow)
	if !assert.True(ok) {
		return
	}
	assert.Equal(ast.TableRow, row.Kind())
	assert.Len(row.Children(), 2)

	cell, ok := row.Children()[0].(*markdown.TableCell)
	if !assert.True(ok) {
		return
	}
	assert.Equal(ast.TableCell, cell.Kind())
	assert.Len(cell.Children(), 1)
}

func Test_Markdown_Table_HTML(t *testing.T) {
	assert := assert.New(t)
	doc := markdown.Parse(strings.NewReader("| Name | Value |\n| --- | --- |\n| One | 1 |"), tokenizer.Pos{})
	html := mdhtml.RenderString(doc)
	assert.Equal("<table><thead><tr><th>Name</th><th>Value</th></tr></thead><tbody><tr><td>One</td><td>1</td></tr></tbody></table>", html)
}
