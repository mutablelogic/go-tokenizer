// Package markdown provides a parser for converting Markdown text into an AST.
// It uses the tokenizer package to scan input and builds a tree of nodes
// representing the document structure.
//
// # Supported Syntax
//
// Currently supported Markdown elements:
//   - Headings: # H1, ## H2, ### H3, etc.
//   - Blockquotes: > quoted text
//   - Paragraphs: Separated by blank lines
//   - Tables: | head | head | pipe-style tables with optional header rows
//   - Unordered lists: - item, * item, or + item
//   - Ordered lists: 1. item or 1) item
//   - Emphasis: _italic_ or *italic*
//   - Strong: __bold__ or **bold**
//   - Strikethrough: ~~deleted~~
//   - Code: `code` using backticks
//   - Fenced code blocks: ```language ... ```
//   - Horizontal rules: ---
//   - Links: [text](url) or <url>
//   - Images: ![alt](url)
//
// # Example
//
//	doc := markdown.Parse(strings.NewReader("# Hello _world_"), tokenizer.Pos{})
//	fmt.Println(doc) // <doc><h1>Hello <em>world</em></h1></doc>
package markdown

import (
	"io"
	"strings"

	// Packages
	tokenizer "github.com/mutablelogic/go-tokenizer"
	ast "github.com/mutablelogic/go-tokenizer/pkg/ast"
)

const (
	features = tokenizer.NewlineToken | tokenizer.UnderscoreToken | tokenizer.SingleQuoteToken | tokenizer.DoubleQuoteToken
)

// inlineAppender is an interface for nodes that can have inline content appended.
// This includes paragraphs, headings, blockquotes, emphasis, strong, etc.
type inlineAppender interface {
	Append(node ast.Node)
}

type tokenReader interface {
	Peak() *tokenizer.Token
	Next() *tokenizer.Token
}

// Parse reads Markdown text from r and returns an AST representing the document.
// The pos parameter specifies the starting position for error reporting.
// Returns a Document node containing the parsed content.
func Parse(r io.Reader, pos tokenizer.Pos) ast.Node {
	scanner := tokenizer.NewScanner(r, pos, features)
	doc := NewDocument()

	for {
		tok := scanner.Next()
		if tok.Kind == tokenizer.EOF {
			break
		}
		// Skip whitespace (spaces and newlines)
		if tok.Kind == tokenizer.Space || tok.Kind == tokenizer.Newline {
			continue
		}
		// Hash at start of line indicates a heading
		if tok.Kind == tokenizer.Hash {
			if h := parseHeading(scanner, 1); h != nil {
				doc.Append(h)
			}
			continue
		}
		// Greater-than at start of line indicates a blockquote
		if tok.Kind == tokenizer.Greater {
			if bq := parseBlockquote(scanner); bq != nil {
				doc.Append(bq)
			}
			continue
		}
		// Check for fenced code block (``` at start of line)
		if tok.Kind == tokenizer.Backtick {
			if cb := tryParseCodeBlock(scanner); cb != nil {
				doc.Append(cb)
				continue
			}
			// Not a code block - fall through to paragraph parsing
		}
		// Check for horizontal rule (--- only, since * and _ have inline meanings)
		if tok.Kind == tokenizer.Minus {
			if rule := tryParseRule(scanner, tok); rule != nil {
				doc.Append(rule)
				continue
			}
			// Check if this is a list item (- followed by space)
			if scanner.Peak().Kind == tokenizer.Space {
				if list := parseList(scanner, tokenizer.Minus); list != nil {
					doc.Append(list)
					continue
				}
			}
			// Not a rule or list - treat as text paragraph
		}
		// Check for unordered list with * or + markers
		if tok.Kind == tokenizer.Plus {
			if scanner.Peak().Kind == tokenizer.Space {
				if list := parseList(scanner, tokenizer.Plus); list != nil {
					doc.Append(list)
					continue
				}
			}
		}
		// Check for unordered list with * marker (must be followed by space to distinguish from emphasis)
		if tok.Kind == tokenizer.Multiply {
			if scanner.Peak().Kind == tokenizer.Space {
				if list := parseList(scanner, tokenizer.Multiply); list != nil {
					doc.Append(list)
					continue
				}
			}
			// Not a list - fall through to paragraph parsing (will be treated as emphasis)
		}
		// Check for ordered list (number followed by . or ) then space)
		if tok.Kind == tokenizer.NumberInteger {
			next := scanner.Peak()
			if next.Kind == tokenizer.Punkt || next.Kind == tokenizer.CloseParen {
				delimiter := scanner.Next() // consume . or )
				if scanner.Peak().Kind == tokenizer.Space {
					if list := parseOrderedList(scanner); list != nil {
						doc.Append(list)
						continue
					}
				}
				// Not a list - create paragraph starting with number + delimiter
				if para := parseParagraphWithPrefix(scanner, tok.Val+delimiter.Val); para != nil {
					doc.Append(para)
				}
				continue
			}
			// Not a list - fall through to paragraph parsing
		}
		// Explicit pipe table row
		if tok.Kind == tokenizer.Pipe {
			if table := parseTable(scanner, tok); table != nil {
				doc.Append(table)
				continue
			}
		}
		// Non-whitespace content starts a paragraph
		if para := parseParagraph(scanner, tok); para != nil {
			doc.Append(para)
		}
	}

	return doc
}

// tryParseRule attempts to parse a horizontal rule (---, ***, ___).
// Returns a Rule node if successful, nil otherwise.
// The first token has already been consumed.
func tryParseRule(scanner *tokenizer.Scanner, first *tokenizer.Token) ast.Node {
	ruleChar := first.Kind
	count := 1

	// Count consecutive rule characters
	for scanner.Peak().Kind == ruleChar {
		scanner.Next()
		count++
	}

	// Need at least 3 characters, and line must end (newline or EOF)
	next := scanner.Peak()
	if count >= 3 && (next.Kind == tokenizer.Newline || next.Kind == tokenizer.EOF) {
		return NewRule()
	}

	// Not a rule - but we've consumed tokens, so we need to handle this
	// by starting a paragraph with the appropriate inline formatting
	// For simplicity, we'll create a paragraph and add the consumed tokens as formatting
	return nil
}

// tryParseCodeBlock attempts to parse a fenced code block (```).
// The first backtick has already been consumed.
// Returns a CodeBlock node if successful, nil otherwise.
func tryParseCodeBlock(scanner *tokenizer.Scanner) ast.Node {
	// Need at least 2 more backticks for a total of 3
	if scanner.Peak().Kind != tokenizer.Backtick {
		return nil
	}
	scanner.Next() // consume second backtick

	if scanner.Peak().Kind != tokenizer.Backtick {
		return nil
	}
	scanner.Next() // consume third backtick

	// Optional language specifier on the same line
	var language string
	if scanner.Peak().Kind == tokenizer.Ident {
		language = scanner.Next().Val
	}

	// Skip to end of opening line
	for scanner.Peak().Kind != tokenizer.Newline && scanner.Peak().Kind != tokenizer.EOF {
		scanner.Next()
	}
	if scanner.Peak().Kind == tokenizer.Newline {
		scanner.Next()
	}

	// Read content until closing ```
	var content strings.Builder
	for {
		// Check for closing fence
		if scanner.Peak().Kind == tokenizer.Backtick {
			scanner.Next() // first backtick
			if scanner.Peak().Kind == tokenizer.Backtick {
				scanner.Next() // second backtick
				if scanner.Peak().Kind == tokenizer.Backtick {
					scanner.Next() // third backtick
					// Skip rest of closing line
					for scanner.Peak().Kind != tokenizer.Newline && scanner.Peak().Kind != tokenizer.EOF {
						scanner.Next()
					}
					break
				}
				// Only 2 backticks - add them to content
				content.WriteString("``")
				continue
			}
			// Only 1 backtick - add it to content
			content.WriteString("`")
			continue
		}

		if scanner.Peak().Kind == tokenizer.EOF {
			// Unclosed code block - still return what we have
			break
		}

		tok := scanner.Next()
		content.WriteString(tok.Val)
	}

	return NewCodeBlock(language, content.String())
}

// parseHeading parses a heading after the initial hash(es).
// level is the number of hashes already consumed.
func parseHeading(scanner *tokenizer.Scanner, level int) ast.Node {
	// Count additional consecutive hashes (cap at 6)
	for scanner.Peak().Kind == tokenizer.Hash {
		scanner.Next()
		level++
	}
	if level > 6 {
		level = 6
	}

	// Skip optional space after hashes
	if scanner.Peak().Kind == tokenizer.Space {
		scanner.Next()
	}

	h := NewHeading(level)

	// Parse heading content until end of line using the unified inline parser
	parseInlineContent(scanner, h, inlineStopAtNewline, tokenizer.EOF)

	return h
}

// parseParagraph parses a paragraph starting with the given token
func parseParagraph(scanner *tokenizer.Scanner, first *tokenizer.Token) ast.Node {
	para := NewParagraph()

	// Process the first token using the unified inline parser
	parseInlineToken(scanner, para, first, inlineStopAtBlankLine, tokenizer.EOF)

	// Continue reading tokens until paragraph ends (blank line = newline followed by newline)
	for {
		next := scanner.Peak()
		if next.Kind == tokenizer.EOF {
			break
		}
		if next.Kind == tokenizer.Newline {
			scanner.Next() // consume the newline
			// Check if next token is also newline (blank line) or EOF
			peek := scanner.Peak()
			if peek.Kind == tokenizer.Newline || peek.Kind == tokenizer.EOF {
				break
			}
			// Single newline within paragraph - treat as space
			para.Append(NewText(" "))
			continue
		}
		tok := scanner.Next()
		parseInlineToken(scanner, para, tok, inlineStopAtBlankLine, tokenizer.EOF)
	}

	return para
}

// parseParagraphWithPrefix parses a paragraph starting with a prefix string (e.g., "1.")
// This is used when we've consumed tokens that turn out not to be a list
func parseParagraphWithPrefix(scanner *tokenizer.Scanner, prefix string) ast.Node {
	para := NewParagraph()

	// Add the prefix as text
	para.Append(NewText(prefix))

	// Continue reading tokens until paragraph ends (blank line = newline followed by newline)
	for {
		next := scanner.Peak()
		if next.Kind == tokenizer.EOF {
			break
		}
		if next.Kind == tokenizer.Newline {
			scanner.Next() // consume the newline
			// Check if next token is also newline (blank line) or EOF
			peek := scanner.Peak()
			if peek.Kind == tokenizer.Newline || peek.Kind == tokenizer.EOF {
				break
			}
			// Single newline within paragraph - treat as space
			para.Append(NewText(" "))
			continue
		}
		tok := scanner.Next()
		parseInlineToken(scanner, para, tok, inlineStopAtBlankLine, tokenizer.EOF)
	}

	return para
}

// inlineStopCondition defines when inline parsing should stop
type inlineStopCondition int

const (
	// inlineStopAtNewline stops at newline (for headings)
	inlineStopAtNewline inlineStopCondition = iota
	// inlineStopAtBlankLine stops at blank line (for paragraphs)
	inlineStopAtBlankLine
	// inlineStopAtDelimiter stops at a specific delimiter (for emphasis/strong)
	inlineStopAtDelimiter
)

// parseInlineContent parses inline content and appends it to the target node.
// It stops based on the stopCondition and delimiter.
// This is the unified inline parsing function that handles all inline elements.
func parseInlineContent(scanner tokenReader, target inlineAppender, stopCondition inlineStopCondition, delimiter tokenizer.TokenKind) {
	for {
		next := scanner.Peak()
		if next.Kind == tokenizer.EOF {
			break
		}
		if next.Kind == tokenizer.Newline {
			if stopCondition == inlineStopAtNewline {
				break
			}
			// For other conditions, continue (caller handles blank line detection)
			break
		}
		// Check for delimiter-based stopping (for emphasis/strong/strikethrough)
		if stopCondition == inlineStopAtDelimiter && next.Kind == delimiter {
			break
		}
		tok := scanner.Next()
		parseInlineToken(scanner, target, tok, stopCondition, delimiter)
	}
}

// parseInlineToken processes a single token and appends the resulting node(s) to target.
// This handles all inline formatting: emphasis, strong, code, links, images, etc.
func parseInlineToken(scanner tokenReader, target inlineAppender, tok *tokenizer.Token, stopCondition inlineStopCondition, delimiter tokenizer.TokenKind) {
	if tok == nil {
		return
	}
	switch tok.Kind {
	case tokenizer.Ident, tokenizer.Space:
		target.Append(NewText(tok.Val))

	case tokenizer.Underscore:
		// Check for double underscore (strong)
		if scanner.Peak().Kind == tokenizer.Underscore {
			scanner.Next() // consume second underscore
			target.Append(parseStrong(scanner, tokenizer.Underscore))
		} else {
			target.Append(parseEmphasis(scanner, tokenizer.Underscore))
		}

	case tokenizer.Multiply:
		// Check for double asterisk (strong)
		if scanner.Peak().Kind == tokenizer.Multiply {
			scanner.Next() // consume second asterisk
			target.Append(parseStrong(scanner, tokenizer.Multiply))
		} else {
			target.Append(parseEmphasis(scanner, tokenizer.Multiply))
		}

	case tokenizer.Backtick:
		target.Append(parseCode(scanner))

	case tokenizer.Tilde:
		// Check for double tilde (strikethrough)
		if scanner.Peak().Kind == tokenizer.Tilde {
			scanner.Next() // consume second tilde
			target.Append(parseStrikethrough(scanner))
		} else {
			target.Append(NewText("~"))
		}

	case tokenizer.OpenSquare:
		target.Append(parseLink(scanner))

	case tokenizer.Less:
		target.Append(parseAutolink(scanner))

	case tokenizer.Not:
		// Check for image ![alt](url)
		if scanner.Peak().Kind == tokenizer.OpenSquare {
			scanner.Next() // consume [
			target.Append(parseImage(scanner))
		} else {
			target.Append(NewText("!"))
		}

	default:
		// For any other token, treat as text
		target.Append(NewText(tok.Val))
	}
}

// parseEmphasis parses emphasis content after an opening delimiter (_ or *)
// Now supports nested inline formatting (strong, code, links, etc.)
func parseEmphasis(scanner tokenReader, delimiter tokenizer.TokenKind) ast.Node {
	em := NewEmphasis()

	// Read tokens until closing delimiter or end of paragraph
	for {
		// Peek first to check for paragraph-ending tokens without consuming them
		next := scanner.Peak()
		if next.Kind == tokenizer.EOF || next.Kind == tokenizer.Newline {
			break
		}
		if next.Kind == delimiter {
			// Consume the closing delimiter
			scanner.Next()
			break
		}
		// Consume the token and parse nested inline content
		tok := scanner.Next()
		parseInlineToken(scanner, em, tok, inlineStopAtDelimiter, delimiter)
	}

	return em
}

// parseStrong parses strong content after opening double delimiter (__ or **)
// Now supports nested inline formatting (emphasis, code, links, etc.)
func parseStrong(scanner tokenReader, delimiter tokenizer.TokenKind) ast.Node {
	s := NewStrong()
	delimiterChar := "_"
	if delimiter == tokenizer.Multiply {
		delimiterChar = "*"
	}

	// Read tokens until closing double delimiter or end of paragraph
	for {
		// Peek first to check for paragraph-ending tokens without consuming them
		next := scanner.Peak()
		if next.Kind == tokenizer.EOF || next.Kind == tokenizer.Newline {
			break
		}
		if next.Kind == delimiter {
			// Check for double delimiter (closing strong)
			scanner.Next() // consume first delimiter
			if scanner.Peak().Kind == delimiter {
				scanner.Next() // consume second delimiter
				break
			}
			// Single delimiter inside strong
			// Check if it's a valid emphasis start (must be followed by non-space for proper emphasis)
			// For proper nested emphasis like "__bold _italic_ here__", the underscore is followed by text
			peek := scanner.Peak()
			if peek.Kind == tokenizer.Ident || peek.Kind == tokenizer.Space {
				// This could be emphasis if properly bounded
				// For simplicity, treat underscore followed by space as text, otherwise as emphasis
				if peek.Kind == tokenizer.Space {
					s.Append(NewText(delimiterChar))
				} else {
					s.Append(parseEmphasis(scanner, delimiter))
				}
			} else {
				s.Append(NewText(delimiterChar))
			}
			continue
		}
		// Consume the token and parse nested inline content
		tok := scanner.Next()
		// For nested inline, handle specific cases
		switch tok.Kind {
		case tokenizer.Ident, tokenizer.Space:
			s.Append(NewText(tok.Val))
		case tokenizer.Backtick:
			s.Append(parseCode(scanner))
		case tokenizer.Tilde:
			if scanner.Peak().Kind == tokenizer.Tilde {
				scanner.Next()
				s.Append(parseStrikethrough(scanner))
			} else {
				s.Append(NewText("~"))
			}
		case tokenizer.OpenSquare:
			s.Append(parseLink(scanner))
		case tokenizer.Less:
			s.Append(parseAutolink(scanner))
		case tokenizer.Not:
			if scanner.Peak().Kind == tokenizer.OpenSquare {
				scanner.Next()
				s.Append(parseImage(scanner))
			} else {
				s.Append(NewText("!"))
			}
		case tokenizer.Underscore:
			// Handle underscore when we're using asterisk for strong
			if delimiter == tokenizer.Multiply {
				if scanner.Peak().Kind == tokenizer.Underscore {
					scanner.Next()
					s.Append(parseStrong(scanner, tokenizer.Underscore))
				} else {
					s.Append(parseEmphasis(scanner, tokenizer.Underscore))
				}
			} else {
				s.Append(NewText(delimiterChar))
			}
		case tokenizer.Multiply:
			// Handle asterisk when we're using underscore for strong
			if delimiter == tokenizer.Underscore {
				if scanner.Peak().Kind == tokenizer.Multiply {
					scanner.Next()
					s.Append(parseStrong(scanner, tokenizer.Multiply))
				} else {
					s.Append(parseEmphasis(scanner, tokenizer.Multiply))
				}
			} else {
				s.Append(NewText(delimiterChar))
			}
		default:
			s.Append(NewText(tok.Val))
		}
	}

	return s
}

// parseCode parses code content after an opening backtick
func parseCode(scanner tokenReader) ast.Node {
	var content strings.Builder

	// Read tokens until closing backtick or end of paragraph
	for {
		// Peek first to check for paragraph-ending tokens without consuming them
		next := scanner.Peak()
		if next.Kind == tokenizer.EOF || next.Kind == tokenizer.Newline {
			break
		}
		if next.Kind == tokenizer.Backtick {
			// Consume the closing backtick
			scanner.Next()
			break
		}
		// Consume the token and add to content
		tok := scanner.Next()
		content.WriteString(tok.Val)
	}

	return NewCode(content.String())
}

// parseStrikethrough parses strikethrough content after opening double tilde
// Now supports nested inline formatting (emphasis, strong, code, links, etc.)
func parseStrikethrough(scanner tokenReader) ast.Node {
	s := NewStrikethrough()

	// Read tokens until closing double tilde or end of paragraph
	for {
		// Peek first to check for paragraph-ending tokens without consuming them
		next := scanner.Peak()
		if next.Kind == tokenizer.EOF || next.Kind == tokenizer.Newline {
			break
		}
		if next.Kind == tokenizer.Tilde {
			// Check for double tilde
			scanner.Next() // consume first tilde
			if scanner.Peak().Kind == tokenizer.Tilde {
				scanner.Next() // consume second tilde
				break
			}
			// Single tilde inside strikethrough - treat as text
			s.Append(NewText("~"))
			continue
		}
		// Consume the token and parse nested inline content
		tok := scanner.Next()
		parseInlineToken(scanner, s, tok, inlineStopAtDelimiter, tokenizer.Tilde)
	}

	return s
}

// parseLink parses a link after an opening square bracket [text](url)
// Now supports inline formatting within the link text (emphasis, strong, code, etc.)
func parseLink(scanner tokenReader) ast.Node {
	// First, collect the raw text to handle error cases
	var textBuilder strings.Builder
	var linkTextNodes []ast.Node

	// Create a temporary container to collect inline nodes
	tempContainer := &nodeCollector{}

	// Read link text until closing bracket ]
	for {
		next := scanner.Peak()
		if next.Kind == tokenizer.EOF || next.Kind == tokenizer.Newline {
			// Unclosed bracket - return text as-is
			return NewText("[" + textBuilder.String())
		}
		if next.Kind == tokenizer.CloseSquare {
			scanner.Next() // consume ]
			break
		}
		tok := scanner.Next()
		textBuilder.WriteString(tok.Val)
		// Parse inline formatting within link text
		parseInlineToken(scanner, tempContainer, tok, inlineStopAtDelimiter, tokenizer.CloseSquare)
	}
	linkTextNodes = tempContainer.nodes

	// Expect opening paren for URL
	if scanner.Peak().Kind != tokenizer.OpenParen {
		// No URL part - return text as-is with brackets
		return NewText("[" + textBuilder.String() + "]")
	}
	scanner.Next() // consume (

	// Read URL until closing paren
	var urlBuilder strings.Builder
	for {
		next := scanner.Peak()
		if next.Kind == tokenizer.EOF || next.Kind == tokenizer.Newline {
			// Unclosed paren - return partial text
			return NewText("[" + textBuilder.String() + "](" + urlBuilder.String())
		}
		if next.Kind == tokenizer.CloseParen {
			scanner.Next() // consume )
			break
		}
		tok := scanner.Next()
		urlBuilder.WriteString(tok.Val)
	}

	link := NewLink(urlBuilder.String())
	for _, node := range linkTextNodes {
		link.Append(node)
	}
	return link
}

// nodeCollector is a helper type that collects nodes for temporary storage
type nodeCollector struct {
	nodes []ast.Node
}

func (c *nodeCollector) Append(node ast.Node) {
	c.nodes = append(c.nodes, node)
}

type sliceTokenReader struct {
	tokens []*tokenizer.Token
	index  int
}

func (r *sliceTokenReader) Peak() *tokenizer.Token {
	if r.index >= len(r.tokens) {
		return tokenizer.NewToken(tokenizer.EOF, "", tokenizer.Pos{})
	}
	return r.tokens[r.index]
}

func (r *sliceTokenReader) Next() *tokenizer.Token {
	tok := r.Peak()
	if tok.Kind != tokenizer.EOF {
		r.index++
	}
	return tok
}

func parseTable(scanner *tokenizer.Scanner, first *tokenizer.Token) ast.Node {
	line := readLineTokens(scanner, first)
	row := parseTableRow(line)
	if row == nil {
		return parseParagraphFromLineTokens(scanner, line)
	}
	consumeLineBreak(scanner)

	table := NewTable()
	if scanner.Peak().Kind != tokenizer.Pipe {
		table.Append(row)
		return table
	}

	nextLine := readLineTokens(scanner, scanner.Next())
	if isTableSeparatorLine(nextLine) {
		table.SetHeader(NewTableHeaderFromRow(row))
		consumeLineBreak(scanner)
	} else if nextRow := parseTableRow(nextLine); nextRow != nil {
		table.Append(row)
		table.Append(nextRow)
		consumeLineBreak(scanner)
	} else {
		table.Append(row)
		return table
	}

	for scanner.Peak().Kind == tokenizer.Pipe {
		line = readLineTokens(scanner, scanner.Next())
		nextRow := parseTableRow(line)
		if nextRow == nil {
			break
		}
		table.Append(nextRow)
		consumeLineBreak(scanner)
	}

	return table
}

func parseParagraphFromLineTokens(scanner *tokenizer.Scanner, tokens []*tokenizer.Token) ast.Node {
	para := NewParagraph()
	appendInlineTokens(para, tokens)

	for {
		next := scanner.Peak()
		if next.Kind == tokenizer.EOF {
			break
		}
		if next.Kind == tokenizer.Newline {
			scanner.Next()
			peek := scanner.Peak()
			if peek.Kind == tokenizer.Newline || peek.Kind == tokenizer.EOF {
				break
			}
			para.Append(NewText(" "))
			continue
		}
		parseInlineToken(scanner, para, scanner.Next(), inlineStopAtBlankLine, tokenizer.EOF)
	}

	return para
}

func appendInlineTokens(target inlineAppender, tokens []*tokenizer.Token) {
	reader := &sliceTokenReader{tokens: tokens}
	for {
		tok := reader.Next()
		if tok.Kind == tokenizer.EOF {
			break
		}
		parseInlineToken(reader, target, tok, inlineStopAtBlankLine, tokenizer.EOF)
	}
}

func readLineTokens(scanner *tokenizer.Scanner, first *tokenizer.Token) []*tokenizer.Token {
	tokens := []*tokenizer.Token{first}
	for {
		next := scanner.Peak()
		if next.Kind == tokenizer.Newline || next.Kind == tokenizer.EOF {
			break
		}
		tokens = append(tokens, scanner.Next())
	}
	return tokens
}

func consumeLineBreak(scanner *tokenizer.Scanner) {
	if scanner.Peak().Kind == tokenizer.Newline {
		scanner.Next()
	}
}

func parseTableRow(tokens []*tokenizer.Token) *TableRow {
	segments, ok := splitTableLine(tokens)
	if !ok {
		return nil
	}
	row := NewTableRow()
	for _, segment := range segments {
		cell := NewTableCell()
		appendInlineTokens(cell, trimSpaceTokens(segment))
		row.Append(cell)
	}
	return row
}

func splitTableLine(tokens []*tokenizer.Token) ([][]*tokenizer.Token, bool) {
	if len(tokens) == 0 || tokens[0].Kind != tokenizer.Pipe {
		return nil, false
	}
	segments := make([][]*tokenizer.Token, 0)
	current := make([]*tokenizer.Token, 0)
	for _, tok := range tokens {
		if tok.Kind == tokenizer.Pipe {
			segments = append(segments, current)
			current = make([]*tokenizer.Token, 0)
			continue
		}
		current = append(current, tok)
	}
	segments = append(segments, current)
	if len(segments) < 3 {
		return nil, false
	}
	segments = segments[1:]
	if tokens[len(tokens)-1].Kind == tokenizer.Pipe {
		segments = segments[:len(segments)-1]
	}
	if len(segments) == 0 {
		return nil, false
	}
	return segments, true
}

func isTableSeparatorLine(tokens []*tokenizer.Token) bool {
	segments, ok := splitTableLine(tokens)
	if !ok {
		return false
	}
	for _, segment := range segments {
		segment = trimSpaceTokens(segment)
		if len(segment) == 0 {
			return false
		}
		if segment[0].Kind == tokenizer.Colon {
			segment = segment[1:]
		}
		if len(segment) > 0 && segment[len(segment)-1].Kind == tokenizer.Colon {
			segment = segment[:len(segment)-1]
		}
		if len(segment) < 3 {
			return false
		}
		for _, tok := range segment {
			if tok.Kind != tokenizer.Minus {
				return false
			}
		}
	}
	return true
}

func trimSpaceTokens(tokens []*tokenizer.Token) []*tokenizer.Token {
	start, end := 0, len(tokens)
	for start < end && tokens[start].Kind == tokenizer.Space {
		start++
	}
	for end > start && tokens[end-1].Kind == tokenizer.Space {
		end--
	}
	return tokens[start:end]
}

// parseAutolink parses an autolink after an opening angle bracket <url>
func parseAutolink(scanner tokenReader) ast.Node {
	var urlBuilder strings.Builder

	// Read URL until closing angle bracket >
	for {
		next := scanner.Peak()
		if next.Kind == tokenizer.EOF || next.Kind == tokenizer.Newline || next.Kind == tokenizer.Space {
			// Unclosed or invalid autolink - return as text
			return NewText("<" + urlBuilder.String())
		}
		if next.Kind == tokenizer.Greater {
			scanner.Next() // consume >
			break
		}
		tok := scanner.Next()
		urlBuilder.WriteString(tok.Val)
	}

	url := urlBuilder.String()
	link := NewLink(url)
	link.Append(NewText(url))
	return link
}

// parseImage parses an image after ![ has been detected
// The ! and [ have already been consumed.
func parseImage(scanner tokenReader) ast.Node {
	var altBuilder strings.Builder

	// Read alt text until closing bracket ]
	for {
		next := scanner.Peak()
		if next.Kind == tokenizer.EOF || next.Kind == tokenizer.Newline {
			// Unclosed bracket - return text as-is
			return NewText("![" + altBuilder.String())
		}
		if next.Kind == tokenizer.CloseSquare {
			scanner.Next() // consume ]
			break
		}
		tok := scanner.Next()
		altBuilder.WriteString(tok.Val)
	}

	// Expect opening paren for URL
	if scanner.Peak().Kind != tokenizer.OpenParen {
		// No URL part - return text as-is with brackets
		return NewText("![" + altBuilder.String() + "]")
	}
	scanner.Next() // consume (

	// Read URL until closing paren
	var urlBuilder strings.Builder
	for {
		next := scanner.Peak()
		if next.Kind == tokenizer.EOF || next.Kind == tokenizer.Newline {
			// Unclosed paren - return partial text
			return NewText("![" + altBuilder.String() + "](" + urlBuilder.String())
		}
		if next.Kind == tokenizer.CloseParen {
			scanner.Next() // consume )
			break
		}
		tok := scanner.Next()
		urlBuilder.WriteString(tok.Val)
	}

	return NewImage(altBuilder.String(), urlBuilder.String())
}

// parseBlockquote parses a blockquote after the initial > character.
// Blockquotes can span multiple lines, each starting with >.
func parseBlockquote(scanner *tokenizer.Scanner) ast.Node {
	bq := NewBlockquote()

	// Skip optional space after >
	if scanner.Peak().Kind == tokenizer.Space {
		scanner.Next()
	}

	// Parse the first line of the blockquote as inline content
	para := NewParagraph()
	parseInlineContent(scanner, para, inlineStopAtNewline, tokenizer.EOF)

	// Continue reading subsequent > lines
	for {
		// Consume the newline
		if scanner.Peak().Kind == tokenizer.Newline {
			scanner.Next()
		}

		// Check if next line continues the blockquote
		if scanner.Peak().Kind != tokenizer.Greater {
			break
		}
		scanner.Next() // consume >

		// Skip optional space after >
		if scanner.Peak().Kind == tokenizer.Space {
			scanner.Next()
		}

		// Check for blank blockquote line (just > with nothing after)
		if scanner.Peak().Kind == tokenizer.Newline || scanner.Peak().Kind == tokenizer.EOF {
			continue
		}

		// Add space between lines
		para.Append(NewText(" "))

		// Parse this line's content using the unified inline parser
		parseInlineContent(scanner, para, inlineStopAtNewline, tokenizer.EOF)
	}

	bq.Append(para)
	return bq
}

// parseList parses an unordered list after a list marker (-, *, +) has been detected.
// The marker has already been consumed, but the space after it has not.
func parseList(scanner *tokenizer.Scanner, marker tokenizer.TokenKind) ast.Node {
	list := NewList()

	// Consume the space after the first marker
	if scanner.Peak().Kind == tokenizer.Space {
		scanner.Next()
	}

	// Parse the first list item
	item := parseListItem(scanner)
	list.Append(item)

	// Continue reading subsequent list items with the same marker
	for {
		// Check for newline
		if scanner.Peak().Kind == tokenizer.Newline {
			scanner.Next() // consume newline
		}

		// Check if next line continues the list (same marker followed by space)
		if scanner.Peak().Kind != marker {
			break
		}

		// For minus, we need to distinguish between list item and horizontal rule
		if marker == tokenizer.Minus {
			// Peek ahead to see if this is a horizontal rule (---)
			scanner.Next() // consume first -
			if scanner.Peak().Kind == tokenizer.Minus {
				// Could be a rule - check for third minus
				scanner.Next() // consume second -
				if scanner.Peak().Kind == tokenizer.Minus {
					// This is a horizontal rule, not a list item
					// We need to put tokens back somehow, but we can't
					// Instead, break and let the rule be parsed in the next iteration
					// Actually, we've consumed tokens, so we need to handle this differently
					// For now, count remaining dashes and check
					count := 2
					for scanner.Peak().Kind == tokenizer.Minus {
						scanner.Next()
						count++
					}
					// If it ends with newline/EOF and we have 3+, it was a rule
					// But we've already added it to the list context
					// This is a known edge case - for now, treat as end of list
					break
				}
				// Only two dashes - this is a list item starting with "-"
				item := NewListItem()
				item.Append(NewText("-"))
				// Skip space if present
				if scanner.Peak().Kind == tokenizer.Space {
					scanner.Next()
				}
				parseInlineContent(scanner, item, inlineStopAtNewline, tokenizer.EOF)
				list.Append(item)
				continue
			}
			// Single dash followed by something else
			if scanner.Peak().Kind != tokenizer.Space {
				// Not a list item, end the list
				break
			}
			scanner.Next() // consume space
		} else {
			// For + or * markers, just consume marker and space
			scanner.Next() // consume marker
			if scanner.Peak().Kind != tokenizer.Space {
				// Not a list item, end the list
				break
			}
			scanner.Next() // consume space
		}

		// Parse this list item
		item := parseListItem(scanner)
		list.Append(item)
	}

	return list
}

// parseListItem parses a single list item's content.
// The marker and space have already been consumed.
func parseListItem(scanner *tokenizer.Scanner) *ListItem {
	item := NewListItem()

	// Parse inline content until end of line
	parseInlineContent(scanner, item, inlineStopAtNewline, tokenizer.EOF)

	return item
}

// parseOrderedList parses an ordered list after a number and delimiter (. or )) have been detected.
// The number and delimiter have already been consumed, but the space after has not.
func parseOrderedList(scanner *tokenizer.Scanner) ast.Node {
	list := NewOrderedList()

	// Consume the space after the first marker
	if scanner.Peak().Kind == tokenizer.Space {
		scanner.Next()
	}

	// Parse the first list item
	item := parseListItem(scanner)
	list.Append(item)

	// Continue reading subsequent list items
	for {
		// Check for newline
		if scanner.Peak().Kind == tokenizer.Newline {
			scanner.Next() // consume newline
		}

		// Check if next line continues the list (number followed by . or ) then space)
		if scanner.Peak().Kind != tokenizer.NumberInteger {
			break
		}
		scanner.Next() // consume number

		// Check for delimiter (. or ))
		next := scanner.Peak()
		if next.Kind != tokenizer.Punkt && next.Kind != tokenizer.CloseParen {
			// Not a list item, end the list
			break
		}
		scanner.Next() // consume delimiter

		// Check for space
		if scanner.Peak().Kind != tokenizer.Space {
			// Not a list item, end the list
			break
		}
		scanner.Next() // consume space

		// Parse this list item
		item := parseListItem(scanner)
		list.Append(item)
	}

	return list
}
