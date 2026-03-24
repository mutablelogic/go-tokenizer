// Package html provides an HTML renderer for Markdown AST nodes.
// It uses the ast.Walk function to traverse the tree and render each node.
package html

import (
	"fmt"
	"html"
	"io"
	"strings"

	"github.com/mutablelogic/go-tokenizer/pkg/ast"
	"github.com/mutablelogic/go-tokenizer/pkg/markdown"
)

///////////////////////////////////////////////////////////////////////////////
// TYPES

// Renderer converts Markdown AST nodes to HTML.
type Renderer struct {
	w      io.Writer
	err    error
	indent bool
}

///////////////////////////////////////////////////////////////////////////////
// LIFECYCLE

// NewRenderer creates a new HTML renderer that writes to w.
func NewRenderer(w io.Writer) *Renderer {
	return &Renderer{w: w}
}

///////////////////////////////////////////////////////////////////////////////
// OPTIONS

// WithIndent enables indented output for readability.
func (r *Renderer) WithIndent(indent bool) *Renderer {
	r.indent = indent
	return r
}

///////////////////////////////////////////////////////////////////////////////
// PUBLIC METHODS

// Render walks the AST and writes HTML to the underlying writer.
// Returns any error encountered during rendering.
func (r *Renderer) Render(node ast.Node) error {
	r.err = nil
	r.renderNode(node, 0)
	return r.err
}

// RenderString renders the AST to a string.
func RenderString(node ast.Node) string {
	var buf strings.Builder
	r := NewRenderer(&buf)
	r.Render(node)
	return buf.String()
}

///////////////////////////////////////////////////////////////////////////////
// PRIVATE METHODS

func (r *Renderer) renderNode(node ast.Node, depth int) {
	if r.err != nil {
		return
	}

	switch n := node.(type) {
	case *markdown.Document:
		r.renderDocument(n, depth)
	case *markdown.Paragraph:
		r.renderParagraph(n, depth)
	case *markdown.Heading:
		r.renderHeading(n, depth)
	case *markdown.Text:
		r.renderText(n)
	case *markdown.Emphasis:
		r.renderEmphasis(n, depth)
	case *markdown.Strong:
		r.renderStrong(n, depth)
	case *markdown.Strikethrough:
		r.renderStrikethrough(n, depth)
	case *markdown.Code:
		r.renderCode(n)
	case *markdown.CodeBlock:
		r.renderCodeBlock(n, depth)
	case *markdown.Link:
		r.renderLink(n, depth)
	case *markdown.Image:
		r.renderImage(n)
	case *markdown.Table:
		r.renderTable(n, depth)
	case *markdown.TableHeader:
		r.renderTableHeader(n, depth)
	case *markdown.TableRow:
		r.renderTableRow(n, depth)
	case *markdown.TableCell:
		r.renderTableCell(n, depth)
	case *markdown.Blockquote:
		r.renderBlockquote(n, depth)
	case *markdown.List:
		r.renderList(n, depth)
	case *markdown.ListItem:
		r.renderListItem(n, depth)
	case *markdown.Rule:
		r.renderRule(n, depth)
	}
}

func (r *Renderer) write(s string) {
	if r.err != nil {
		return
	}
	_, r.err = io.WriteString(r.w, s)
}

func (r *Renderer) writef(format string, args ...any) {
	if r.err != nil {
		return
	}
	_, r.err = fmt.Fprintf(r.w, format, args...)
}

func (r *Renderer) writeIndent(depth int) {
	if r.indent && depth > 0 {
		r.write(strings.Repeat("  ", depth))
	}
}

func (r *Renderer) writeNewline() {
	if r.indent {
		r.write("\n")
	}
}

func (r *Renderer) renderChildren(children []ast.Node, depth int) {
	for _, child := range children {
		r.renderNode(child, depth)
	}
}

func (r *Renderer) renderDocument(n *markdown.Document, depth int) {
	for _, child := range n.Children() {
		r.renderNode(child, depth)
	}
}

func (r *Renderer) renderParagraph(n *markdown.Paragraph, depth int) {
	r.writeIndent(depth)
	r.write("<p>")
	r.renderChildren(n.Children(), depth+1)
	r.write("</p>")
	r.writeNewline()
}

func (r *Renderer) renderHeading(n *markdown.Heading, depth int) {
	r.writeIndent(depth)
	r.writef("<h%d>", n.Level())
	r.renderChildren(n.Children(), depth+1)
	r.writef("</h%d>", n.Level())
	r.writeNewline()
}

func (r *Renderer) renderText(n *markdown.Text) {
	r.write(html.EscapeString(n.Value()))
}

func (r *Renderer) renderEmphasis(n *markdown.Emphasis, depth int) {
	r.write("<em>")
	r.renderChildren(n.Children(), depth)
	r.write("</em>")
}

func (r *Renderer) renderStrong(n *markdown.Strong, depth int) {
	r.write("<strong>")
	r.renderChildren(n.Children(), depth)
	r.write("</strong>")
}

func (r *Renderer) renderStrikethrough(n *markdown.Strikethrough, depth int) {
	r.write("<del>")
	r.renderChildren(n.Children(), depth)
	r.write("</del>")
}

func (r *Renderer) renderCode(n *markdown.Code) {
	r.write("<code>")
	r.write(html.EscapeString(n.Value()))
	r.write("</code>")
}

func (r *Renderer) renderCodeBlock(n *markdown.CodeBlock, depth int) {
	r.writeIndent(depth)
	if lang := n.Language(); lang != "" {
		r.writef("<pre><code class=\"language-%s\">", html.EscapeString(lang))
	} else {
		r.write("<pre><code>")
	}
	r.write(html.EscapeString(n.Content()))
	r.write("</code></pre>")
	r.writeNewline()
}

func (r *Renderer) renderLink(n *markdown.Link, depth int) {
	r.writef("<a href=\"%s\">", html.EscapeString(n.URL()))
	r.renderChildren(n.Children(), depth)
	r.write("</a>")
}

func (r *Renderer) renderImage(n *markdown.Image) {
	r.writef("<img src=\"%s\" alt=\"%s\"/>",
		html.EscapeString(n.URL()),
		html.EscapeString(n.Alt()))
}

func (r *Renderer) renderTable(n *markdown.Table, depth int) {
	r.writeIndent(depth)
	r.write("<table>")
	r.writeNewline()
	if n.Header() != nil {
		r.renderTableHeader(n.Header(), depth+1)
	}
	if rows := n.Rows(); len(rows) > 0 {
		r.writeIndent(depth + 1)
		r.write("<tbody>")
		r.writeNewline()
		for _, row := range rows {
			r.renderNode(row, depth+2)
		}
		r.writeIndent(depth + 1)
		r.write("</tbody>")
		r.writeNewline()
	}
	r.writeIndent(depth)
	r.write("</table>")
	r.writeNewline()
}

func (r *Renderer) renderTableHeader(n *markdown.TableHeader, depth int) {
	r.writeIndent(depth)
	r.write("<thead>")
	r.writeNewline()
	r.writeIndent(depth + 1)
	r.write("<tr>")
	for _, cell := range n.Children() {
		r.write("<th>")
		if tableCell, ok := cell.(*markdown.TableCell); ok {
			r.renderChildren(tableCell.Children(), depth+2)
		} else {
			r.renderNode(cell, depth+2)
		}
		r.write("</th>")
	}
	r.write("</tr>")
	r.writeNewline()
	r.writeIndent(depth)
	r.write("</thead>")
	r.writeNewline()
}

func (r *Renderer) renderTableRow(n *markdown.TableRow, depth int) {
	r.writeIndent(depth)
	r.write("<tr>")
	for _, cell := range n.Children() {
		r.write("<td>")
		if tableCell, ok := cell.(*markdown.TableCell); ok {
			r.renderChildren(tableCell.Children(), depth+1)
		} else {
			r.renderNode(cell, depth+1)
		}
		r.write("</td>")
	}
	r.write("</tr>")
	r.writeNewline()
}

func (r *Renderer) renderTableCell(n *markdown.TableCell, depth int) {
	r.renderChildren(n.Children(), depth)
}

func (r *Renderer) renderBlockquote(n *markdown.Blockquote, depth int) {
	r.writeIndent(depth)
	r.write("<blockquote>")
	r.writeNewline()
	for _, child := range n.Children() {
		r.renderNode(child, depth+1)
	}
	r.writeIndent(depth)
	r.write("</blockquote>")
	r.writeNewline()
}

func (r *Renderer) renderList(n *markdown.List, depth int) {
	r.writeIndent(depth)
	if n.Ordered() {
		r.write("<ol>")
	} else {
		r.write("<ul>")
	}
	r.writeNewline()
	for _, child := range n.Children() {
		r.renderNode(child, depth+1)
	}
	r.writeIndent(depth)
	if n.Ordered() {
		r.write("</ol>")
	} else {
		r.write("</ul>")
	}
	r.writeNewline()
}

func (r *Renderer) renderListItem(n *markdown.ListItem, depth int) {
	r.writeIndent(depth)
	r.write("<li>")
	r.renderChildren(n.Children(), depth+1)
	r.write("</li>")
	r.writeNewline()
}

func (r *Renderer) renderRule(_ *markdown.Rule, depth int) {
	r.writeIndent(depth)
	r.write("<hr/>")
	r.writeNewline()
}
