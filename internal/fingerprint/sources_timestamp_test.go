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

func TestTimestampCheckerAfterFailure(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	tempDir := filepath.Join(dir, ".task")
	source := filepath.Join(dir, "source.txt")
	require.NoError(t, os.WriteFile(source, []byte("source"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "generated.txt"), []byte("generated"), 0o644))
	hourAgo := time.Now().Add(-time.Hour)
	require.NoError(t, os.Chtimes(source, hourAgo, hourAgo))

	task := &ast.Task{
		Task:      "build",
		Dir:       dir,
		Sources:   []*ast.Glob{{Glob: "./source.txt"}},
		Generates: []*ast.Glob{{Glob: "./generated.txt"}},
	}
	checker := NewTimestampChecker(tempDir, false)

	upToDate, err := checker.IsUpToDate(task)
	require.NoError(t, err)
	require.True(t, upToDate)

	require.NoError(t, checker.OnError(task))

	// A dry check, as with --status, reports the failure and keeps it.
	upToDate, err = NewTimestampChecker(tempDir, true).IsUpToDate(task)
	require.NoError(t, err)
	assert.False(t, upToDate)

	// The next run runs the task again,
	upToDate, err = checker.IsUpToDate(task)
	require.NoError(t, err)
	assert.False(t, upToDate)

	// and once that run did not fail, the task is up to date again.
	upToDate, err = checker.IsUpToDate(task)
	require.NoError(t, err)
	assert.True(t, upToDate)
}
