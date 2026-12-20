package ast

import (
	"time"

	"go.yaml.in/yaml/v4"

	"github.com/go-task/task/v3/errors"
)

// Dep is a task dependency
type Dep struct {
	Task        string
	For         *For
	Vars        *Vars
	Silent      bool
	If          string
	IgnoreError bool `yaml:"ignore_error"`
	Timeout     time.Duration
}

func (d *Dep) DeepCopy() *Dep {
	if d == nil {
		return nil
	}
	return &Dep{
		Task:        d.Task,
		For:         d.For.DeepCopy(),
		Vars:        d.Vars.DeepCopy(),
		Silent:      d.Silent,
		If:          d.If,
		IgnoreError: d.IgnoreError,
		Timeout:     d.Timeout,
	}
}

func (d *Dep) UnmarshalYAML(node *yaml.Node) error {
	switch node.Kind {

	case yaml.ScalarNode:
		var task string
		if err := node.Decode(&task); err != nil {
			return errors.NewTaskfileDecodeError(err, node)
		}
		d.Task = task
		return nil

	case yaml.MappingNode:
		var taskCall struct {
			Task        string
			For         *For
			Vars        *Vars
			Silent      bool
			If          string
			IgnoreError bool `yaml:"ignore_error"`
			Timeout     string
		}
		if err := node.Decode(&taskCall); err != nil {
			return errors.NewTaskfileDecodeError(err, node)
		}
		if taskCall.Timeout != "" {
			timeout, err := parseTimeout(taskCall.Timeout, node)
			if err != nil {
				return err
			}
			d.Timeout = timeout
		}
		d.Task = taskCall.Task
		d.For = taskCall.For
		d.Vars = taskCall.Vars
		d.Silent = taskCall.Silent
		d.If = taskCall.If
		d.IgnoreError = taskCall.IgnoreError
		return nil
	}

	return errors.NewTaskfileDecodeError(nil, node).WithTypeMessage("dependency")
}
