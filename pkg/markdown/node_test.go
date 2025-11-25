package markdown_test

import (
	"strings"
	"testing"

	"github.com/mutablelogic/go-tokenizer"
	"github.com/mutablelogic/go-tokenizer/pkg/ast"
	"github.com/mutablelogic/go-tokenizer/pkg/markdown"
	"github.com/stretchr/testify/assert"
)

// Test node accessor methods for coverage

func Test_Document_Accessors(t *testing.T) {
	assert := assert.New(t)
	doc := markdown.Parse(strings.NewReader("Hello"), tokenizer.Pos{})

	assert.Equal(ast.Document, doc.Kind())
	assert.NotNil(doc.Children())
	assert.Len(doc.Children(), 1)
}

func Test_Paragraph_Accessors(t *testing.T) {
	assert := assert.New(t)
	doc := markdown.Parse(strings.NewReader("Hello world"), tokenizer.Pos{})

	children := doc.Children()
	assert.Len(children, 1)
	para := children[0]

	assert.Equal(ast.Paragraph, para.Kind())
	assert.NotNil(para.Children())
}

func Test_Heading_Accessors(t *testing.T) {
	assert := assert.New(t)
	doc := markdown.Parse(strings.NewReader("## Heading"), tokenizer.Pos{})

	children := doc.Children()
	assert.Len(children, 1)
	h := children[0]

	assert.Equal(ast.Heading, h.Kind())
	assert.NotNil(h.Children())
}

func Test_Emphasis_Accessors(t *testing.T) {
	assert := assert.New(t)
	doc := markdown.Parse(strings.NewReader("_italic_"), tokenizer.Pos{})

	para := doc.Children()[0]
	em := para.Children()[0]

	assert.Equal(ast.Emphasis, em.Kind())
	assert.NotNil(em.Children())
}

func Test_Strong_Accessors(t *testing.T) {
	assert := assert.New(t)
	doc := markdown.Parse(strings.NewReader("__bold__"), tokenizer.Pos{})

	para := doc.Children()[0]
	strong := para.Children()[0]

	assert.Equal(ast.Strong, strong.Kind())
	assert.NotNil(strong.Children())
}

func Test_Code_Accessors(t *testing.T) {
	assert := assert.New(t)
	doc := markdown.Parse(strings.NewReader("`code`"), tokenizer.Pos{})

	para := doc.Children()[0]
	code := para.Children()[0]

	assert.Equal(ast.Code, code.Kind())
	assert.Nil(code.Children())

	if c, ok := code.(*markdown.Code); ok {
		assert.Equal("code", c.Value())
	} else {
		t.Error("Expected *markdown.Code type")
	}
}

func Test_CodeBlock_Accessors(t *testing.T) {
	assert := assert.New(t)
	input := "```go\nfunc main() {}\n```"
	doc := markdown.Parse(strings.NewReader(input), tokenizer.Pos{})

	children := doc.Children()
	assert.Len(children, 1)
	cb := children[0]

	assert.Equal(ast.CodeBlock, cb.Kind())
	assert.Nil(cb.Children())

	if c, ok := cb.(*markdown.CodeBlock); ok {
		assert.Contains(c.Content(), "func main()")
	} else {
		t.Error("Expected *markdown.CodeBlock type")
	}
}

func Test_Link_Accessors(t *testing.T) {
	assert := assert.New(t)
	doc := markdown.Parse(strings.NewReader("[click](http://example.com)"), tokenizer.Pos{})

	para := doc.Children()[0]
	link := para.Children()[0]

	assert.Equal(ast.Link, link.Kind())
	assert.NotNil(link.Children())
}

func Test_Image_Accessors(t *testing.T) {
	assert := assert.New(t)
	doc := markdown.Parse(strings.NewReader("![alt text](http://img.png)"), tokenizer.Pos{})

	para := doc.Children()[0]
	img := para.Children()[0]

	assert.Equal(ast.Image, img.Kind())
	assert.Nil(img.Children())
}

func Test_Blockquote_Accessors(t *testing.T) {
	assert := assert.New(t)
	doc := markdown.Parse(strings.NewReader("> quoted"), tokenizer.Pos{})

	children := doc.Children()
	assert.Len(children, 1)
	bq := children[0]

	assert.Equal(ast.Blockquote, bq.Kind())
	assert.NotNil(bq.Children())
}

func Test_Rule_Accessors(t *testing.T) {
	assert := assert.New(t)
	doc := markdown.Parse(strings.NewReader("---"), tokenizer.Pos{})

	children := doc.Children()
	assert.Len(children, 1)
	rule := children[0]

	assert.Equal(ast.HorizontalRule, rule.Kind())
	assert.Nil(rule.Children())
}

func Test_Strikethrough_Accessors(t *testing.T) {
	assert := assert.New(t)
	doc := markdown.Parse(strings.NewReader("~~deleted~~"), tokenizer.Pos{})

	para := doc.Children()[0]
	del := para.Children()[0]

	assert.Equal(ast.Strikethrough, del.Kind())
	assert.NotNil(del.Children())
}

func Test_Text_Accessors(t *testing.T) {
	assert := assert.New(t)
	doc := markdown.Parse(strings.NewReader("hello"), tokenizer.Pos{})

	para := doc.Children()[0]
	text := para.Children()[0]

	assert.Equal(ast.Text, text.Kind())
	assert.Nil(text.Children())

	if t, ok := text.(*markdown.Text); ok {
		assert.Equal("hello", t.Value())
	}
}

// Test exported type-specific methods

func Test_Link_URL_Method(t *testing.T) {
	assert := assert.New(t)
	doc := markdown.Parse(strings.NewReader("[click](http://example.com)"), tokenizer.Pos{})

	para := doc.Children()[0]
	link := para.Children()[0]

	// Type assert to *markdown.Link to access URL()
	if l, ok := link.(*markdown.Link); ok {
		assert.Equal("http://example.com", l.URL())
	} else {
		t.Error("Expected *markdown.Link type")
	}
}

func Test_Image_URL_Alt_Methods(t *testing.T) {
	assert := assert.New(t)
	doc := markdown.Parse(strings.NewReader("![alt text](http://img.png)"), tokenizer.Pos{})

	para := doc.Children()[0]
	img := para.Children()[0]

	// Type assert to *markdown.Image to access URL() and Alt()
	if i, ok := img.(*markdown.Image); ok {
		assert.Equal("http://img.png", i.URL())
		assert.Equal("alt text", i.Alt())
	} else {
		t.Error("Expected *markdown.Image type")
	}
}
