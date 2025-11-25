package html_test

import (
	"strings"
	"testing"

	"github.com/mutablelogic/go-tokenizer"
	"github.com/mutablelogic/go-tokenizer/pkg/markdown"
	"github.com/mutablelogic/go-tokenizer/pkg/markdown/html"
	"github.com/stretchr/testify/assert"
)

func TestRender_Paragraph(t *testing.T) {
	assert := assert.New(t)
	doc := markdown.Parse(strings.NewReader("Hello world"), tokenizer.Pos{})
	result := html.RenderString(doc)
	assert.Equal("<p>Hello world</p>", result)
}

func TestRender_Heading(t *testing.T) {
	assert := assert.New(t)

	tests := []struct {
		input    string
		expected string
	}{
		{"# H1", "<h1>H1</h1>"},
		{"## H2", "<h2>H2</h2>"},
		{"### H3", "<h3>H3</h3>"},
		{"#### H4", "<h4>H4</h4>"},
		{"##### H5", "<h5>H5</h5>"},
		{"###### H6", "<h6>H6</h6>"},
	}

	for _, tt := range tests {
		doc := markdown.Parse(strings.NewReader(tt.input), tokenizer.Pos{})
		result := html.RenderString(doc)
		assert.Equal(tt.expected, result, "input: %s", tt.input)
	}
}

func TestRender_Emphasis(t *testing.T) {
	assert := assert.New(t)
	doc := markdown.Parse(strings.NewReader("_italic_"), tokenizer.Pos{})
	result := html.RenderString(doc)
	assert.Equal("<p><em>italic</em></p>", result)
}

func TestRender_Strong(t *testing.T) {
	assert := assert.New(t)
	doc := markdown.Parse(strings.NewReader("__bold__"), tokenizer.Pos{})
	result := html.RenderString(doc)
	assert.Equal("<p><strong>bold</strong></p>", result)
}

func TestRender_Strikethrough(t *testing.T) {
	assert := assert.New(t)
	doc := markdown.Parse(strings.NewReader("~~deleted~~"), tokenizer.Pos{})
	result := html.RenderString(doc)
	assert.Equal("<p><del>deleted</del></p>", result)
}

func TestRender_Code(t *testing.T) {
	assert := assert.New(t)
	doc := markdown.Parse(strings.NewReader("`code`"), tokenizer.Pos{})
	result := html.RenderString(doc)
	assert.Equal("<p><code>code</code></p>", result)
}

func TestRender_CodeBlock(t *testing.T) {
	assert := assert.New(t)

	input := "```go\nfunc main() {}\n```"
	doc := markdown.Parse(strings.NewReader(input), tokenizer.Pos{})
	result := html.RenderString(doc)
	assert.Contains(result, `<pre><code class="language-go">`)
	assert.Contains(result, "func main() {}")
	assert.Contains(result, "</code></pre>")
}

func TestRender_CodeBlock_NoLanguage(t *testing.T) {
	assert := assert.New(t)

	input := "```\nsome code\n```"
	doc := markdown.Parse(strings.NewReader(input), tokenizer.Pos{})
	result := html.RenderString(doc)
	assert.Contains(result, "<pre><code>")
	assert.Contains(result, "some code")
}

func TestRender_Link(t *testing.T) {
	assert := assert.New(t)
	doc := markdown.Parse(strings.NewReader("[click here](http://example.com)"), tokenizer.Pos{})
	result := html.RenderString(doc)
	assert.Equal(`<p><a href="http://example.com">click here</a></p>`, result)
}

func TestRender_Image(t *testing.T) {
	assert := assert.New(t)
	doc := markdown.Parse(strings.NewReader("![alt text](http://img.png)"), tokenizer.Pos{})
	result := html.RenderString(doc)
	assert.Equal(`<p><img src="http://img.png" alt="alt text"/></p>`, result)
}

func TestRender_Blockquote(t *testing.T) {
	assert := assert.New(t)
	doc := markdown.Parse(strings.NewReader("> quoted text"), tokenizer.Pos{})
	result := html.RenderString(doc)
	assert.Contains(result, "<blockquote>")
	assert.Contains(result, "<p>quoted text</p>")
	assert.Contains(result, "</blockquote>")
}

func TestRender_UnorderedList(t *testing.T) {
	assert := assert.New(t)
	input := "- item 1\n- item 2\n- item 3"
	doc := markdown.Parse(strings.NewReader(input), tokenizer.Pos{})
	result := html.RenderString(doc)
	assert.Contains(result, "<ul>")
	assert.Contains(result, "<li>item 1</li>")
	assert.Contains(result, "<li>item 2</li>")
	assert.Contains(result, "<li>item 3</li>")
	assert.Contains(result, "</ul>")
}

func TestRender_OrderedList(t *testing.T) {
	assert := assert.New(t)
	input := "1. first\n2. second\n3. third"
	doc := markdown.Parse(strings.NewReader(input), tokenizer.Pos{})
	result := html.RenderString(doc)
	assert.Contains(result, "<ol>")
	assert.Contains(result, "<li>first</li>")
	assert.Contains(result, "<li>second</li>")
	assert.Contains(result, "<li>third</li>")
	assert.Contains(result, "</ol>")
}

func TestRender_HorizontalRule(t *testing.T) {
	assert := assert.New(t)
	doc := markdown.Parse(strings.NewReader("---"), tokenizer.Pos{})
	result := html.RenderString(doc)
	assert.Equal("<hr/>", result)
}

func TestRender_HTMLEscaping(t *testing.T) {
	assert := assert.New(t)
	doc := markdown.Parse(strings.NewReader("Use `<div>` & `</div>` tags"), tokenizer.Pos{})
	result := html.RenderString(doc)
	assert.Contains(result, "&lt;div&gt;")
	assert.Contains(result, "&amp;")
}

func TestRender_Mixed(t *testing.T) {
	assert := assert.New(t)
	input := "# Title\n\nThis is __bold__ and _italic_.\n\n- item 1\n- item 2"
	doc := markdown.Parse(strings.NewReader(input), tokenizer.Pos{})
	result := html.RenderString(doc)

	assert.Contains(result, "<h1>Title</h1>")
	assert.Contains(result, "<strong>bold</strong>")
	assert.Contains(result, "<em>italic</em>")
	assert.Contains(result, "<ul>")
	assert.Contains(result, "<li>item 1</li>")
}

func TestRender_WithIndent(t *testing.T) {
	assert := assert.New(t)
	input := "- item 1\n- item 2"
	doc := markdown.Parse(strings.NewReader(input), tokenizer.Pos{})

	var buf strings.Builder
	r := html.NewRenderer(&buf).WithIndent(true)
	err := r.Render(doc)
	assert.NoError(err)

	result := buf.String()
	assert.Contains(result, "\n")
	assert.Contains(result, "  <li>") // indented list items
}

func TestRender_NestedEmphasis(t *testing.T) {
	assert := assert.New(t)
	doc := markdown.Parse(strings.NewReader("__bold _and italic___"), tokenizer.Pos{})
	result := html.RenderString(doc)
	assert.Contains(result, "<strong>")
	assert.Contains(result, "<em>")
}
