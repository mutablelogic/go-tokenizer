package tokenizer_test

import (
	"os"
	"path/filepath"
	"testing"

	// Packages
	tokenizer "github.com/mutablelogic/go-tokenizer"
	assert "github.com/stretchr/testify/assert"
)

const (
	EXAMPLES = "../../etc/examples"
)

func Test_examples_001(t *testing.T) {
	var files []string

	assert1 := assert.New(t)
	patterns := []string{"*.hcl", "*.tf"}

	// Find all files
	for _, pattern := range patterns {
		matches, err := filepath.Glob(filepath.Join(EXAMPLES, pattern))
		assert1.NoError(err)
		files = append(files, matches...)
	}

	// Iterate over files
	for _, file := range files {
		t.Run(file, func(t *testing.T) {
			assert := assert.New(t)
			assert.FileExists(file)
			r, err := os.Open(file)
			assert.NoError(err)
			defer r.Close()
			filename := filepath.Base(file)
			scanner := tokenizer.NewScanner(r, tokenizer.Pos{Path: &filename})
			assert.NotNil(scanner)
			tokens, err := scanner.Tokens()
			assert.NoError(err)
			assert.NotNil(tokens)
		})
	}
}
