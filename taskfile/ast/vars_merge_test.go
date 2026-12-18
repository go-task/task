package ast

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v4"
)

// YAML merge defaults should be available as ordinary Task variables.
// Explicit values override merged values regardless of where << appears.
func TestVarsUnmarshalYAMLMergeKeys(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		input   string
		want    map[string]any
		wantErr bool
	}{
		{name: "simple alias merge", input: `first: &defaults
  FOO: hello
  BAR: original
merged:
  <<: *defaults
  BAR: override
`, want: map[string]any{"FOO": "hello", "BAR": "override"}},
		{name: "explicit value precedes merge", input: `first: &defaults
  FOO: default
  BAR: inherited
merged:
  FOO: explicit
  <<: *defaults
`, want: map[string]any{"FOO": "explicit", "BAR": "inherited"}},
		{name: "merge sequence keeps first occurrence", input: `first: &first
  A: first
  SHARED: first
second: &second
  B: second
  SHARED: second
merged:
  <<: [*first, *second]
  A: override
`, want: map[string]any{"A": "override", "B": "second", "SHARED": "first"}},
		{name: "literal mapping merge", input: `merged:
  <<:
    A: from-inline
  B: extra
`, want: map[string]any{"A": "from-inline", "B": "extra"}},
		{name: "root-level direct alias", input: `first: &defaults
  A: inherited
merged: *defaults
`, want: map[string]any{"A": "inherited"}},
		{name: "individual variable alias", input: `merged:
  A: &a
    value: hello
  B: *a
`, want: map[string]any{"A": "hello", "B": "hello"}},
		{name: "quoted merge key is literal", input: `merged:
  "<<": literal
`, want: map[string]any{"<<": "literal"}},
		{name: "invalid scalar merge", input: `merged:
  <<: invalid
`, wantErr: true},
		{name: "invalid sequence merge", input: `first: &defaults
  A: good
merged:
  <<: [*defaults, invalid]
`, wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			var parsed struct {
				First  *Vars
				Second *Vars
				Merged *Vars
			}
			err := yaml.Unmarshal([]byte(test.input), &parsed)
			if test.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.NotNil(t, parsed.Merged)
			assert.Equal(t, test.want, parsed.Merged.ToCacheMap())
		})
	}
}
