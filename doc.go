/*
Package tokenizer implements a generic lexical scanner for tokenizing text input.

The tokenizer breaks input text into tokens such as identifiers, numbers, strings,
operators, and punctuation. It supports various number formats (integer, float,
hex, octal, binary) and can be configured with optional features like comment
parsing and newline handling.

# Basic Usage

	scanner := tokenizer.NewScanner(strings.NewReader("hello world"), tokenizer.Pos{})
	for {
		tok := scanner.Next()
		if tok.Kind == tokenizer.EOF {
			break
		}
		fmt.Println(tok)
	}

# Features

The scanner supports optional features that can be enabled:

  - HashComment: Enable # style single-line comments
  - LineComment: Enable // style single-line comments
  - BlockComment: Enable block comments
  - UnderscoreToken: Emit underscores as separate tokens (for markdown parsing)
  - NewlineToken: Emit newlines as separate tokens instead of whitespace

Features are combined using bitwise OR:

	scanner := tokenizer.NewScanner(r, pos, tokenizer.HashComment|tokenizer.LineComment)
*/
package tokenizer
