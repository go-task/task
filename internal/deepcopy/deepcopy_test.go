package deepcopy

import (
	"testing"

	"github.com/elliotchance/orderedmap/v3"
	"github.com/stretchr/testify/require"
)

func TestOrderedMapNil(t *testing.T) {
	t.Parallel()

	var original *orderedmap.OrderedMap[string, int]
	require.Nil(t, OrderedMap(original))
}

func TestOrderedMapEmpty(t *testing.T) {
	t.Parallel()

	original := orderedmap.NewOrderedMap[string, int]()
	copy := OrderedMap(original)
	require.NotNil(t, copy)
	require.NotSame(t, original, copy)
	require.Zero(t, copy.Len())
}
