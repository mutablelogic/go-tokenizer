package markdown

import (
	"fmt"
	"strings"

	// Packages
	ast "github.com/mutablelogic/go-tokenizer/pkg/ast"
)

// Table is a block-level node containing an optional header and zero or more rows.
type Table struct {
	header *TableHeader
	rows   []ast.Node
}

// TableHeader represents the header row of a table.
type TableHeader struct {
	children []ast.Node
}

// TableRow represents a body row in a table.
type TableRow struct {
	children []ast.Node
}

// TableCell represents a single table cell containing inline nodes.
type TableCell struct {
	children []ast.Node
}

func NewTable() *Table {
	return &Table{rows: make([]ast.Node, 0)}
}

func NewTableHeader() *TableHeader {
	return &TableHeader{children: make([]ast.Node, 0)}
}

func NewTableHeaderFromRow(row *TableRow) *TableHeader {
	header := NewTableHeader()
	for _, child := range row.Children() {
		header.Append(child)
	}
	return header
}

func NewTableRow() *TableRow {
	return &TableRow{children: make([]ast.Node, 0)}
}

func NewTableCell() *TableCell {
	return &TableCell{children: make([]ast.Node, 0)}
}

func (t *Table) Kind() ast.Kind {
	return ast.Table
}

func (t *Table) Children() []ast.Node {
	children := make([]ast.Node, 0, len(t.rows)+1)
	if t.header != nil {
		children = append(children, t.header)
	}
	children = append(children, t.rows...)
	return children
}

func (t *Table) Append(node ast.Node) {
	t.rows = append(t.rows, node)
}

func (t *Table) Header() *TableHeader {
	return t.header
}

func (t *Table) SetHeader(header *TableHeader) {
	t.header = header
}

func (t *Table) Rows() []ast.Node {
	return t.rows
}

func (t *Table) String() string {
	parts := make([]string, 0, len(t.rows)+1)
	if t.header != nil {
		parts = append(parts, fmt.Sprintf("%v", t.header))
	}
	for _, row := range t.rows {
		parts = append(parts, fmt.Sprintf("%v", row))
	}
	return "<table>" + strings.Join(parts, "") + "</table>"
}

func (h *TableHeader) Kind() ast.Kind {
	return ast.TableHeader
}

func (h *TableHeader) Children() []ast.Node {
	return h.children
}

func (h *TableHeader) Append(node ast.Node) {
	h.children = append(h.children, node)
}

func (h *TableHeader) String() string {
	parts := make([]string, 0, len(h.children))
	for _, child := range h.children {
		parts = append(parts, "<th>"+fmt.Sprintf("%v", child)+"</th>")
	}
	return "<thead><tr>" + strings.Join(parts, "") + "</tr></thead>"
}

func (r *TableRow) Kind() ast.Kind {
	return ast.TableRow
}

func (r *TableRow) Children() []ast.Node {
	return r.children
}

func (r *TableRow) Append(node ast.Node) {
	r.children = append(r.children, node)
}

func (r *TableRow) String() string {
	parts := make([]string, 0, len(r.children))
	for _, child := range r.children {
		parts = append(parts, "<td>"+fmt.Sprintf("%v", child)+"</td>")
	}
	return "<tr>" + strings.Join(parts, "") + "</tr>"
}

func (c *TableCell) Kind() ast.Kind {
	return ast.TableCell
}

func (c *TableCell) Children() []ast.Node {
	return c.children
}

func (c *TableCell) Append(node ast.Node) {
	c.children = append(c.children, node)
}

func (c *TableCell) String() string {
	parts := make([]string, 0, len(c.children))
	for _, child := range c.children {
		parts = append(parts, fmt.Sprintf("%v", child))
	}
	return strings.Join(parts, "")
}
