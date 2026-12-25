package deepcopy

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTraverseStringsFuncMapValues(t *testing.T) {
	t.Parallel()

	suffix := func(s string) (string, error) { return s + "!", nil }

	// Map values of non-nillable kinds must not panic.
	gotStrings, err := TraverseStringsFunc(map[string]string{"a": "b"}, suffix)
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"a": "b!"}, gotStrings)

	// Nil map values must be preserved rather than dropping their keys.
	gotAny, err := TraverseStringsFunc(map[string]any{"a": nil, "b": "x"}, suffix)
	require.NoError(t, err)
	assert.Equal(t, map[string]any{"a": nil, "b": "x!"}, gotAny)
}
