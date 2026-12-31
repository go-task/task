package filepathext

import "testing"

func TestIsExtOnly(t *testing.T) {
	tests := []struct {
		path string
		want bool
	}{
		{path: ".yaml", want: true},
		{path: ".yml", want: true},
		{path: "dir/.yml", want: true},
		{path: ".", want: false},
		{path: "./", want: false},
		{path: "foo/.", want: false},
		{path: "", want: false},
		{path: "..", want: false},
		{path: "/", want: false},
		{path: "Taskfile.yml", want: false},
	}

	for _, tt := range tests {
		if got := IsExtOnly(tt.path); got != tt.want {
			t.Errorf("IsExtOnly(%q) = %v, want %v", tt.path, got, tt.want)
		}
	}
}
