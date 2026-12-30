package ast

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v4"
)

func TestForDeepCopyWithEmptyMatrix(t *testing.T) {
	t.Parallel()

	var f For
	require.NoError(t, yaml.Unmarshal([]byte("var: ITEMS\nmatrix: {}\n"), &f))
	require.NotNil(t, f.Matrix)
	require.Zero(t, f.Matrix.Len())

	copy := f.DeepCopy()
	require.Equal(t, "ITEMS", copy.Var)
	require.NotNil(t, copy.Matrix)
	require.Zero(t, copy.Matrix.Len())
	require.NotSame(t, f.Matrix, copy.Matrix)
}
