package task

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/go-task/task/v3/taskfile/ast"
)

func TestOutputForReusesWrappers(t *testing.T) {
	t.Parallel()
	e := NewExecutor()

	p1, err := e.outputFor(ast.Output{Name: "prefixed"})
	require.NoError(t, err)
	p2, err := e.outputFor(ast.Output{Name: "prefixed"})
	require.NoError(t, err)
	assert.Same(t, p1, p2, "same style should return same output wrapper")

	g, err := e.outputFor(ast.Output{Name: "group"})
	require.NoError(t, err)
	assert.NotEqual(t, p1, g, "different style should return different output wrapper")

	_, err = e.outputFor(ast.Output{Name: "prefixd"})
	assert.Error(t, err, "unknown style must fail")
}

func TestResolveOutputStyle(t *testing.T) {
	t.Parallel()

	prefixed := ast.Output{Name: "prefixed"}
	group := ast.Output{Name: "group"}
	interleaved := ast.Output{Name: "interleaved"}

	tests := []struct {
		name      string
		cli       *ast.Output // nil = flag not passed
		taskfile  ast.Output
		task      *ast.Output
		inherited *ast.Output
		want      ast.Output
	}{
		{name: "taskfile fallback", taskfile: group, want: group},
		{name: "inherited beats taskfile", taskfile: group, inherited: &prefixed, want: prefixed},
		{name: "task beats inherited", inherited: &prefixed, task: &group, want: group},
		{name: "cli beats everything", cli: &interleaved, task: &group, inherited: &prefixed, want: interleaved},
		{name: "empty task output is ignored", task: &ast.Output{}, inherited: &prefixed, want: prefixed},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			e := &Executor{Taskfile: &ast.Taskfile{Output: tt.taskfile}}
			if tt.cli != nil {
				e.OutputStyle = *tt.cli
				e.outputFromCLI = true
			}

			got := e.resolveOutputStyle(&ast.Task{Output: tt.task}, &Call{Output: tt.inherited})
			assert.Equal(t, tt.want, got)
		})
	}
}
