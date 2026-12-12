package task

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/go-task/task/v3/taskfile/ast"
)

func TestSourceGlobKey(t *testing.T) {
	t.Parallel()

	on := true
	off := false
	ordered := []*ast.Glob{
		{Glob: "src/*.txt"},
		{Glob: "src/two.txt", Negate: true},
	}
	same := []*ast.Glob{
		{Glob: "src/*.txt"},
		{Glob: "src/two.txt", Negate: true},
	}
	negated := []*ast.Glob{
		{Glob: "src/*.txt", Negate: true},
		{Glob: "src/two.txt", Negate: true},
	}
	reordered := []*ast.Glob{
		{Glob: "src/two.txt", Negate: true},
		{Glob: "src/*.txt"},
	}

	base := &ast.Task{Dir: "a", UseGitignore: &on, Sources: ordered}
	tests := []struct {
		name  string
		a, b  *ast.Task
		equal bool
	}{
		{
			name:  "same dir gitignore and ordered globs",
			a:     base,
			b:     &ast.Task{Dir: "a", UseGitignore: &on, Sources: same},
			equal: true,
		},
		{
			name: "dir differs",
			a:    base,
			b:    &ast.Task{Dir: "b", UseGitignore: &on, Sources: same},
		},
		{
			name: "gitignore differs",
			a:    base,
			b:    &ast.Task{Dir: "a", UseGitignore: &off, Sources: same},
		},
		{
			name: "negate differs",
			a:    base,
			b:    &ast.Task{Dir: "a", UseGitignore: &on, Sources: negated},
		},
		{
			name: "glob order differs",
			a:    base,
			b:    &ast.Task{Dir: "a", UseGitignore: &on, Sources: reordered},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			gotA, gotB := sourceGlobKey(tt.a), sourceGlobKey(tt.b)
			if tt.equal {
				assert.Equal(t, gotA, gotB)
				return
			}
			assert.NotEqual(t, gotA, gotB)
		})
	}
}

func TestCollectSourcesDifferentDirs(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(root, "a", "src"), 0o755))
	require.NoError(t, os.MkdirAll(filepath.Join(root, "b", "src"), 0o755))
	aFile := filepath.Join(root, "a", "src", "one.txt")
	bFile := filepath.Join(root, "b", "src", "two.txt")
	require.NoError(t, os.WriteFile(aFile, []byte("a"), 0o644))
	require.NoError(t, os.WriteFile(bFile, []byte("b"), 0o644))
	writeTaskfile(t, root, `
version: '3'
tasks:
  one:
    dir: a
    sources:
      - src/*.txt
    cmds:
      - echo one
  two:
    dir: b
    sources:
      - src/*.txt
    cmds:
      - echo two
`)

	got := collect(t, root, "one", "two")
	assert.ElementsMatch(t, slash(aFile, bFile), slash(got...))
}

func TestCollectSourcesSeesNewFileOnNextCall(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(root, "src"), 0o755))
	first := filepath.Join(root, "src", "a.txt")
	require.NoError(t, os.WriteFile(first, []byte("a"), 0o644))
	writeTaskfile(t, root, `
version: '3'
tasks:
  default:
    sources:
      - src/**/*.txt
    cmds:
      - echo default
`)

	e := executorAt(t, root)
	firstGot, err := e.collectSources([]*Call{{Task: "default"}})
	require.NoError(t, err)
	assert.ElementsMatch(t, slash(first), slash(firstGot...))

	require.NoError(t, os.MkdirAll(filepath.Join(root, "src", "sub"), 0o755))
	second := filepath.Join(root, "src", "sub", "b.txt")
	require.NoError(t, os.WriteFile(second, []byte("b"), 0o644))

	secondGot, err := e.collectSources([]*Call{{Task: "default"}})
	require.NoError(t, err)
	assert.ElementsMatch(t, slash(first, second), slash(secondGot...))
}

func TestCollectSourcesDuplicateTasksKeepFiles(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(root, "src"), 0o755))
	one := filepath.Join(root, "src", "one.txt")
	two := filepath.Join(root, "src", "two.txt")
	require.NoError(t, os.WriteFile(one, []byte("1"), 0o644))
	require.NoError(t, os.WriteFile(two, []byte("2"), 0o644))
	writeTaskfile(t, root, `
version: '3'
tasks:
  a:
    sources:
      - src/*.txt
    cmds:
      - echo a
  b:
    sources:
      - src/*.txt
    cmds:
      - echo b
  c:
    deps: [a]
    sources:
      - src/*.txt
    cmds:
      - echo c
`)

	got := collect(t, root, "a", "b", "c")
	assert.ElementsMatch(t, slash(one, two), slash(got...))
}

func TestCollectSourcesExcludeUnionsWithSharedGlob(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(root, "src"), 0o755))
	one := filepath.Join(root, "src", "one.txt")
	two := filepath.Join(root, "src", "two.txt")
	require.NoError(t, os.WriteFile(one, []byte("1"), 0o644))
	require.NoError(t, os.WriteFile(two, []byte("2"), 0o644))
	writeTaskfile(t, root, `
version: '3'
tasks:
  a:
    sources:
      - src/*.txt
    cmds:
      - echo a
  b:
    sources:
      - src/*.txt
      - exclude: src/two.txt
    cmds:
      - echo b
`)

	// a matches both files. b's exclude is last-write-wins inside Globs, so
	// only one.txt. UniqueJoin of the two scans is both files.
	got := collect(t, root, "a", "b")
	assert.ElementsMatch(t, slash(one, two), slash(got...))
}

func writeTaskfile(t *testing.T, dir, contents string) {
	t.Helper()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "Taskfile.yml"), []byte(contents), 0o644))
}

func executorAt(t *testing.T, dir string) *Executor {
	t.Helper()
	e := NewExecutor(WithDir(dir), WithSilent(true))
	require.NoError(t, e.Setup())
	return e
}

func collect(t *testing.T, dir string, tasks ...string) []string {
	t.Helper()
	calls := make([]*Call, len(tasks))
	for i, name := range tasks {
		calls[i] = &Call{Task: name}
	}
	got, err := executorAt(t, dir).collectSources(calls)
	require.NoError(t, err)
	return got
}

// slash normalizes separators, since Globs returns forward slashes on Windows.
func slash(paths ...string) []string {
	out := make([]string, len(paths))
	for i, p := range paths {
		out[i] = filepath.ToSlash(p)
	}
	return out
}
