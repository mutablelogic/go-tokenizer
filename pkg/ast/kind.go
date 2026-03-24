package ast

///////////////////////////////////////////////////////////////////////////////
// TYPES

// Kind identifies the type of an AST node.
// Each node in the syntax tree has a Kind that describes what it represents,
// such as a document, paragraph, heading, or inline formatting like emphasis.
type Kind uint

///////////////////////////////////////////////////////////////////////////////
// GLOBALS

const (
	Any Kind = iota
	Attr
	Block
	BlockList
	Ident
	Label
	List
	Map
	Ref
	String

	// Markdown kinds
	Document
	Paragraph
	Heading
	CodeBlock
	Blockquote
	ListItem
	Text
	Emphasis      // *italic* or _italic_
	Strong        // **bold** or __bold__
	Strikethrough // ~~deleted~~
	Code          // `code`
	Link          // [text](url)
	Image         // ![alt](url)
	Table
	TableHeader
	TableRow
	TableCell
	HorizontalRule // --- or *** or ___
	LineBreak
)

///////////////////////////////////////////////////////////////////////////////
// STRINGIFY

func (k Kind) String() string {
	switch k {
	case Any:
		return "Any"
	case Attr:
		return "Attr"
	case Block:
		return "Block"
	case BlockList:
		return "BlockList"
	case Ident:
		return "Ident"
	case Label:
		return "Label"
	case List:
		return "List"
	case Map:
		return "Map"
	case Ref:
		return "Ref"
	case String:
		return "String"
	case Document:
		return "Document"
	case Paragraph:
		return "Paragraph"
	case Heading:
		return "Heading"
	case CodeBlock:
		return "CodeBlock"
	case Blockquote:
		return "Blockquote"
	case ListItem:
		return "ListItem"
	case Text:
		return "Text"
	case Emphasis:
		return "Emphasis"
	case Strong:
		return "Strong"
	case Strikethrough:
		return "Strikethrough"
	case Code:
		return "Code"
	case Link:
		return "Link"
	case Image:
		return "Image"
	case Table:
		return "Table"
	case TableHeader:
		return "TableHeader"
	case TableRow:
		return "TableRow"
	case TableCell:
		return "TableCell"
	case HorizontalRule:
		return "HorizontalRule"
	case LineBreak:
		return "LineBreak"
	default:
		return "[?? Invalid Kind value]"
	}
}
