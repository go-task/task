package fingerprint

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/go-task/task/v3/taskfile/ast"
)

func TestTimestampSymlinkSource(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(dir, "src"), 0o700))
	link := filepath.Join(dir, "src", "link.txt")
	target := filepath.Join(dir, "v2.txt")
	output := filepath.Join(dir, "out.txt")
	require.NoError(t, os.WriteFile(target, []byte("new"), 0o600))
	require.NoError(t, os.WriteFile(output, []byte("old"), 0o600))
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}

	task := &ast.Task{
		Dir:       dir,
		Sources:   []*ast.Glob{{Glob: "src/*"}},
		Generates: []*ast.Glob{{Glob: "out.txt"}},
	}
	checker := NewTimestampChecker(dir, true)
	check := func(upToDate bool, timestamp time.Time) {
		t.Helper()
		got, err := checker.IsUpToDate(task)
		require.NoError(t, err)
		assert.Equal(t, upToDate, got)
		value, err := checker.Value(task)
		require.NoError(t, err)
		assert.Equal(t, timestamp, value)
	}

	// Model a replacement link newer than the output but pointing to an older file.
	info, err := os.Lstat(link)
	require.NoError(t, err)
	linkTime := info.ModTime()
	old := linkTime.Add(-2 * time.Hour)
	built := linkTime.Add(-time.Hour)
	require.NoError(t, os.Chtimes(target, old, old))
	require.NoError(t, os.Chtimes(output, built, built))
	check(false, linkTime)

	built = linkTime.Add(time.Hour)
	require.NoError(t, os.Chtimes(output, built, built))
	check(true, linkTime)

	updated := linkTime.Add(2 * time.Hour).Truncate(time.Second)
	require.NoError(t, os.Chtimes(target, updated, updated))
	check(false, updated)
}
