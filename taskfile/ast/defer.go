package ast

import (
	"go.yaml.in/yaml/v4"

	"github.com/go-task/task/v3/errors"
)

type Defer struct {
	Cmd     string
	Task    string
	Vars    *Vars
	If      string
	Silent  bool
	Timeout string
}

func (d *Defer) UnmarshalYAML(node *yaml.Node) error {
	switch node.Kind {

	case yaml.ScalarNode:
		var cmd string
		if err := node.Decode(&cmd); err != nil {
			return errors.NewTaskfileDecodeError(err, node)
		}
		d.Cmd = cmd
		return nil

	case yaml.MappingNode:
		var deferStruct struct {
			Defer   string
			Cmd     string
			Task    string
			Vars    *Vars
			If      string
			Silent  bool
			Timeout string
		}
		if err := node.Decode(&deferStruct); err != nil {
			return errors.NewTaskfileDecodeError(err, node)
		}
		d.Cmd = deferStruct.Defer
		if d.Cmd == "" {
			d.Cmd = deferStruct.Cmd
		}
		d.Task = deferStruct.Task
		d.Vars = deferStruct.Vars
		d.If = deferStruct.If
		d.Silent = deferStruct.Silent
		d.Timeout = deferStruct.Timeout
		return nil
	}

	return errors.NewTaskfileDecodeError(nil, node).WithTypeMessage("defer")
}
