package version

import (
	"runtime/debug"
	"testing"
)

func TestGetCommit(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		settings []debug.BuildSetting
		want     string
	}{
		{
			name:     "full sha",
			settings: []debug.BuildSetting{{Key: "vcs.revision", Value: "1234567890abcdef"}},
			want:     "1234567",
		},
		{
			name:     "exact 7 chars",
			settings: []debug.BuildSetting{{Key: "vcs.revision", Value: "1234567"}},
			want:     "1234567",
		},
		{
			name:     "short revision",
			settings: []debug.BuildSetting{{Key: "vcs.revision", Value: "abc"}},
			want:     "abc",
		},
		{
			name:     "empty revision",
			settings: []debug.BuildSetting{{Key: "vcs.revision", Value: ""}},
			want:     "",
		},
		{
			name:     "missing setting",
			settings: []debug.BuildSetting{{Key: "vcs.modified", Value: "true"}},
			want:     "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := getCommit(&debug.BuildInfo{Settings: tt.settings})
			if got != tt.want {
				t.Errorf("getCommit() = %q, want %q", got, tt.want)
			}
		})
	}
}
