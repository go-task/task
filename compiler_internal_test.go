package task

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/go-task/task/v3/internal/filepathext"
	"github.com/go-task/task/v3/taskfile"
	"github.com/go-task/task/v3/taskfile/ast"
)

func TestGetSpecialVarsRemote(t *testing.T) {
	t.Parallel()

	uwd := t.TempDir()
	uwdSlash := filepath.ToSlash(uwd)
	localProj := filepath.Join(uwd, "proj")
	localProjSlash := filepath.ToSlash(localProj)
	localTaskfile := filepath.Join(localProj, "Taskfile.yml")
	localTaskfileSlash := filepath.ToSlash(localTaskfile)
	absTaskDir := filepath.Join(uwd, "opt", "work")
	absTaskDirSlash := filepath.ToSlash(absTaskDir)

	tests := []struct {
		name             string
		entrypoint       string
		compilerDir      string
		taskDir          string
		taskfileLocation string
		wantRootTaskfile string
		wantRootDir      string
		wantTaskfile     string
		wantTaskfileDir  string
		wantTaskDir      string
	}{
		{
			name:             "local entrypoint, local task",
			entrypoint:       localTaskfile,
			compilerDir:      localProj,
			taskDir:          "",
			taskfileLocation: localTaskfile,
			wantRootTaskfile: localTaskfileSlash,
			wantRootDir:      localProjSlash,
			wantTaskfile:     localTaskfileSlash,
			wantTaskfileDir:  localProjSlash,
			wantTaskDir:      localProjSlash,
		},
		{
			name:             "https entrypoint, empty task.dir",
			entrypoint:       "https://taskfile.dev/Taskfile.yml",
			compilerDir:      "",
			taskDir:          "",
			taskfileLocation: "https://taskfile.dev/Taskfile.yml",
			wantRootTaskfile: "https://taskfile.dev/Taskfile.yml",
			wantRootDir:      "",
			wantTaskfile:     "https://taskfile.dev/Taskfile.yml",
			wantTaskfileDir:  "",
			wantTaskDir:      uwdSlash,
		},
		{
			name:             "https entrypoint, relative task.dir",
			entrypoint:       "https://taskfile.dev/Taskfile.yml",
			compilerDir:      "",
			taskDir:          "subdir",
			taskfileLocation: "https://taskfile.dev/Taskfile.yml",
			wantRootTaskfile: "https://taskfile.dev/Taskfile.yml",
			wantRootDir:      "",
			wantTaskfile:     "https://taskfile.dev/Taskfile.yml",
			wantTaskfileDir:  "",
			wantTaskDir:      filepath.ToSlash(filepathext.SmartJoin(uwd, "subdir")),
		},
		{
			name:             "https entrypoint, absolute task.dir",
			entrypoint:       "https://taskfile.dev/Taskfile.yml",
			compilerDir:      "",
			taskDir:          absTaskDir,
			taskfileLocation: "https://taskfile.dev/Taskfile.yml",
			wantRootTaskfile: "https://taskfile.dev/Taskfile.yml",
			wantRootDir:      "",
			wantTaskfile:     "https://taskfile.dev/Taskfile.yml",
			wantTaskfileDir:  "",
			wantTaskDir:      absTaskDirSlash,
		},
		{
			name:             "git entrypoint",
			entrypoint:       "https://github.com/foo/bar.git//Taskfile.yml?ref=main",
			compilerDir:      "",
			taskDir:          "",
			taskfileLocation: "https://github.com/foo/bar.git//Taskfile.yml?ref=main",
			wantRootTaskfile: "https://github.com/foo/bar.git//Taskfile.yml?ref=main",
			wantRootDir:      "",
			wantTaskfile:     "https://github.com/foo/bar.git//Taskfile.yml?ref=main",
			wantTaskfileDir:  "",
			wantTaskDir:      uwdSlash,
		},
		{
			name:             "local root, remote included task",
			entrypoint:       localTaskfile,
			compilerDir:      localProj,
			taskDir:          "",
			taskfileLocation: "https://taskfile.dev/included.yml",
			wantRootTaskfile: localTaskfileSlash,
			wantRootDir:      localProjSlash,
			wantTaskfile:     "https://taskfile.dev/included.yml",
			wantTaskfileDir:  "",
			wantTaskDir:      uwdSlash,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			c := &Compiler{
				Dir:            tt.compilerDir,
				Entrypoint:     tt.entrypoint,
				UserWorkingDir: uwd,
			}
			task := &ast.Task{
				Task:     "mytask",
				Dir:      tt.taskDir,
				Location: &ast.Location{Taskfile: tt.taskfileLocation},
			}

			vars, err := c.getSpecialVars(task, nil)
			assert.NoError(t, err)
			assert.Equal(t, tt.wantRootTaskfile, vars["ROOT_TASKFILE"], "ROOT_TASKFILE")
			assert.Equal(t, tt.wantRootDir, vars["ROOT_DIR"], "ROOT_DIR")
			assert.Equal(t, tt.wantTaskfile, vars["TASKFILE"], "TASKFILE")
			assert.Equal(t, tt.wantTaskfileDir, vars["TASKFILE_DIR"], "TASKFILE_DIR")
			assert.Equal(t, tt.wantTaskDir, vars["TASK_DIR"], "TASK_DIR")
		})
	}
}

// Global vars and env values should resolve TASKFILE_DIR where they were
// declared, not in the Taskfile containing the executed task.
func TestIncludedTaskfileVariableOrigins(t *testing.T) {
	root := t.TempDir()
	sources := map[string]string{
		"Taskfile.yml": `version: '3'
vars:
  ROOT: '{{.TASKFILE_DIR}}'
env:
  ROOT_ENV: '{{.TASKFILE_DIR}}'
includes:
  level1:
    taskfile: level1/Taskfile.yml
    dir: level1
tasks:
  noop:
    cmd: echo root
`,
		"level1/Taskfile.yml": `version: '3'
vars:
  LEVEL1: '{{.TASKFILE_DIR}}'
env:
  LEVEL1_ENV: '{{.TASKFILE_DIR}}'
includes:
  level2:
    taskfile: level2/Taskfile.yml
    dir: level2
tasks:
  noop:
    cmd: echo level1
`,
		"level1/level2/Taskfile.yml": `version: '3'
vars:
  LEVEL2: '{{.TASKFILE_DIR}}'
env:
  LEVEL2_ENV: '{{.TASKFILE_DIR}}'
tasks:
  show:
    cmd: echo hello
`,
	}
	for path, body := range sources {
		filename := filepath.Join(root, path)
		assert.NoError(t, os.MkdirAll(filepath.Dir(filename), 0o755))
		assert.NoError(t, os.WriteFile(filename, []byte(body), 0o644))
	}
	node, err := taskfile.NewRootNode(filepath.Join(root, "Taskfile.yml"), root, false, 0)
	assert.NoError(t, err)
	graph, err := taskfile.NewReader().Read(context.Background(), node)
	assert.NoError(t, err)
	merged, err := graph.Merge()
	assert.NoError(t, err)
	selected, ok := merged.Tasks.Get("level1:level2:show")
	assert.True(t, ok)
	compiler := &Compiler{
		Dir: root, Entrypoint: filepath.Join(root, "Taskfile.yml"),
		UserWorkingDir: root,
		TaskfileVars:   merged.Vars, TaskfileEnv: merged.Env,
	}
	vars, err := compiler.GetVariables(selected, nil)
	assert.NoError(t, err)
	currentTaskfileDir, _ := vars.Get("TASKFILE_DIR")
	assert.Equal(t, filepath.ToSlash(filepath.Join(root, "level1", "level2")), currentTaskfileDir.Value)
	for key, expected := range map[string]string{
		"ROOT":       root,
		"ROOT_ENV":   root,
		"LEVEL1":     filepath.Join(root, "level1"),
		"LEVEL1_ENV": filepath.Join(root, "level1"),
		"LEVEL2":     filepath.Join(root, "level1", "level2"),
		"LEVEL2_ENV": filepath.Join(root, "level1", "level2"),
	} {
		value, present := vars.Get(key)
		assert.True(t, present, "missing %s", key)
		assert.Equal(t, filepath.ToSlash(expected), value.Value, "%s", key)
	}
}
