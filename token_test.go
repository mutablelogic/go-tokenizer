package tokenizer_test

import (
	"testing"

	// Packages
	tokenizer "github.com/mutablelogic/go-tokenizer"
	assert "github.com/stretchr/testify/assert"
)

func Test_Token_001(t *testing.T) {
	assert := assert.New(t)
	t.Run("Any", func(t *testing.T) {
		tok := tokenizer.NewToken(tokenizer.Any, "hello", tokenizer.Pos{Path: nil, Line: 0, Col: 0})
		assert.NotNil(tok)
		assert.Equal(tokenizer.Any, tok.Kind)
		assert.Equal("hello", tok.Val)
		assert.Equal("pos<1:1>", tok.Pos.String())
	})
	t.Run("String", func(t *testing.T) {
		tok := tokenizer.NewToken(tokenizer.String, "hello", tokenizer.Pos{Path: nil, Line: 0, Col: 0})
		assert.NotNil(tok)
		assert.Equal(tokenizer.String, tok.Kind)
		assert.Equal("hello", tok.Val)
		assert.Equal("pos<1:1>", tok.Pos.String())
	})
	t.Run("Expr", func(t *testing.T) {
		tok := tokenizer.NewToken(tokenizer.Expr, "hello", tokenizer.Pos{Path: nil, Line: 0, Col: 0})
		assert.NotNil(tok)
		assert.Equal(tokenizer.Expr, tok.Kind)
		assert.Equal("hello", tok.Val)
		assert.Equal("pos<1:1>", tok.Pos.String())
	})
}
