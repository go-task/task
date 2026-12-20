package ast_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v4"

	"github.com/go-task/task/v3/taskfile/ast"
)

func TestGlobParse(t *testing.T) {
	t.Parallel()

	var glob ast.Glob
	require.NoError(t, yaml.Unmarshal([]byte(`ref: .FILES`), &glob))
	assert.Equal(t, ast.Glob{Ref: ".FILES"}, glob)

	for _, content := range []string{`{ref: .FILES, exclude: foo.txt}`, `{}`} {
		assert.Error(t, yaml.Unmarshal([]byte(content), &ast.Glob{}), content)
	}
}
