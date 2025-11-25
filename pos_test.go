package tokenizer_test

import (
	"testing"

	// Packages
	tokenizer "github.com/mutablelogic/go-tokenizer"
	assert "github.com/stretchr/testify/assert"
)

func Test_pos_001(t *testing.T) {
	assert := assert.New(t)
	pos := tokenizer.Pos{}
	assert.Equal("pos<1:1>", pos.String())
}

func Test_pos_002(t *testing.T) {
	assert := assert.New(t)
	path := "test.hcl"
	pos := tokenizer.Pos{Path: &path}
	assert.Equal("pos<test.hcl:1:1>", pos.String())
}
