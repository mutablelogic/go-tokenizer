package tokenizer

import (
	"fmt"
)

///////////////////////////////////////////////////////////////////////////////
// TYPES

// Pos represents a position in source text, typically within a file.
// Line and Col are zero-indexed internally; add 1 when displaying to users.
// The Path field is optional and can be nil if the source has no associated file.
type Pos struct {
	// Path is an optional pointer to the source file path
	Path *string
	// Line is the zero-indexed line number
	Line uint
	// Col is the zero-indexed column number
	Col uint

	// Record previous position for unread
	x, y uint
}

// PosError wraps an error with positional information from the source.
// This allows error messages to include file, line, and column information.
type PosError struct {
	// Err is the underlying error
	Err error
	// Pos indicates where in the source the error occurred
	Pos Pos
}

///////////////////////////////////////////////////////////////////////////////
// LIFECYCLE

// NewPosError creates a new error with positional information.
// The resulting error implements the error interface and includes
// file, line, and column information in its Error() output.
func NewPosError(err error, pos Pos) error {
	return &PosError{Err: err, Pos: pos}
}

// NewParseError creates a parse error for the given token.
// The error message includes the token's value and position.
func NewParseError(t *Token) error {
	return &PosError{Err: ErrBadParameter.Withf("Parse error near %q", t.Val), Pos: t.Pos}
}

///////////////////////////////////////////////////////////////////////////////
// STRINGIFY

func (p *Pos) String() string {
	if p.Path == nil || *p.Path == "" {
		return fmt.Sprintf("pos<%d:%d>", p.Line+1, p.Col+1)
	} else {
		return fmt.Sprintf("pos<%s:%d:%d>", *p.Path, p.Line+1, p.Col+1)
	}
}

func (e *PosError) Error() string {
	if e.Pos.Path == nil || *e.Pos.Path == "" {
		return fmt.Errorf("%d:%d: %w", e.Pos.Line+1, e.Pos.Col+1, e.Err).Error()
	} else {
		return fmt.Errorf("%s:%d:%d: %w", *e.Pos.Path, e.Pos.Line+1, e.Pos.Col+1, e.Err).Error()
	}
}
