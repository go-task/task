package deepcopy_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/go-task/task/v3/internal/deepcopy"
)

func TestTraverseStringsFuncPreservesUnexportedFields(t *testing.T) {
	t.Parallel()

	type record struct {
		Name string
		Date time.Time
		note string
	}
	original := record{Name: "task", Date: time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC), note: "private"}

	got, err := deepcopy.TraverseStringsFunc(original, func(s string) (string, error) {
		require.Equal(t, "task", s)
		return s + "!", nil
	})
	require.NoError(t, err)
	require.Equal(t, "task!", got.Name)
	require.Equal(t, original.Date, got.Date)
	require.Equal(t, original.note, got.note)
}
