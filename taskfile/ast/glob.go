package ast

import (
	"go.yaml.in/yaml/v4"

	"github.com/go-task/task/v3/errors"
)

type Glob struct {
	Glob   string
	Negate bool
	// Ref names a list variable whose items are expanded into globs at compile time.
	Ref string
}

func (g *Glob) UnmarshalYAML(node *yaml.Node) error {
	switch node.Kind {

	case yaml.ScalarNode:
		g.Glob = node.Value
		return nil

	case yaml.MappingNode:
		var glob struct {
			Exclude string
			Ref     string
		}
		if err := node.Decode(&glob); err != nil {
			return errors.NewTaskfileDecodeError(err, node)
		}
		if (glob.Exclude == "") == (glob.Ref == "") {
			return errors.NewTaskfileDecodeError(nil, node).WithMessage("a glob must set exactly one of exclude or ref")
		}
		if glob.Ref != "" {
			g.Ref = glob.Ref
			return nil
		}
		g.Glob = glob.Exclude
		g.Negate = true
		return nil
	}

	return errors.NewTaskfileDecodeError(nil, node).WithTypeMessage("glob")
}
