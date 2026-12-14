package ast

import (
	"time"

	"go.yaml.in/yaml/v4"

	"github.com/go-task/task/v3/errors"
	"github.com/go-task/task/v3/internal/deepcopy"
)

// Cmd is a task command
type Cmd struct {
	Cmd         string // Resolved command (used for execution and fingerprinting)
	LogCmd      string // Command with secrets masked (used for logging)
	Task        string
	For         *For
	If          string
	Silent      bool
	Set         []string
	Shopt       []string
	Vars        *Vars
	IgnoreError bool
	Defer       bool
	Platforms   []*Platform
	Timeout     time.Duration
}

func (c *Cmd) DeepCopy() *Cmd {
	if c == nil {
		return nil
	}
	return &Cmd{
		Cmd:         c.Cmd,
		LogCmd:      c.LogCmd,
		Task:        c.Task,
		For:         c.For.DeepCopy(),
		If:          c.If,
		Silent:      c.Silent,
		Set:         deepcopy.Slice(c.Set),
		Shopt:       deepcopy.Slice(c.Shopt),
		Vars:        c.Vars.DeepCopy(),
		IgnoreError: c.IgnoreError,
		Defer:       c.Defer,
		Platforms:   deepcopy.Slice(c.Platforms),
		Timeout:     c.Timeout,
	}
}

func (c *Cmd) UnmarshalYAML(node *yaml.Node) error {
	switch node.Kind {

	case yaml.ScalarNode:
		var cmd string
		if err := node.Decode(&cmd); err != nil {
			return errors.NewTaskfileDecodeError(err, node)
		}
		c.Cmd = cmd
		return nil

	case yaml.MappingNode:
		var cmdStruct struct {
			Cmd         string
			Task        string
			For         *For
			If          string
			Silent      bool
			Set         []string
			Shopt       []string
			Vars        *Vars
			IgnoreError bool `yaml:"ignore_error"`
			Defer       *Defer
			Platforms   []*Platform
			Timeout     string
		}
		if err := node.Decode(&cmdStruct); err != nil {
			return errors.NewTaskfileDecodeError(err, node)
		}

		if cmdStruct.Timeout != "" {
			timeout, err := parseTimeout(cmdStruct.Timeout, node)
			if err != nil {
				return err
			}
			c.Timeout = timeout
		}

		if cmdStruct.Defer != nil {
			// Rejected rather than dropped: without the field, yaml would
			// swallow the key without a word.
			if cmdStruct.Defer.Timeout != "" {
				return errors.NewTaskfileDecodeError(nil, node).WithMessage("timeout must be set next to defer, not inside it")
			}

			// A deferred command
			if cmdStruct.Defer.Cmd != "" {
				c.Defer = true
				c.Cmd = cmdStruct.Defer.Cmd
				c.If = cmdStruct.If
				if c.If == "" {
					c.If = cmdStruct.Defer.If
				}
				c.Silent = cmdStruct.Silent
				return nil
			}

			// A deferred task call
			if cmdStruct.Defer.Task != "" {
				c.Defer = true
				c.Task = cmdStruct.Defer.Task
				c.Vars = cmdStruct.Defer.Vars
				c.If = cmdStruct.If
				if c.If == "" {
					c.If = cmdStruct.Defer.If
				}
				c.Silent = cmdStruct.Defer.Silent
				return nil
			}
			return nil
		}

		// A task call
		if cmdStruct.Task != "" {
			c.Task = cmdStruct.Task
			c.Vars = cmdStruct.Vars
			c.For = cmdStruct.For
			c.If = cmdStruct.If
			c.Silent = cmdStruct.Silent
			c.IgnoreError = cmdStruct.IgnoreError
			return nil
		}

		// A command with additional options
		if cmdStruct.Cmd != "" {
			c.Cmd = cmdStruct.Cmd
			c.For = cmdStruct.For
			c.If = cmdStruct.If
			c.Silent = cmdStruct.Silent
			c.Set = cmdStruct.Set
			c.Shopt = cmdStruct.Shopt
			c.IgnoreError = cmdStruct.IgnoreError
			c.Platforms = cmdStruct.Platforms
			return nil
		}

		return errors.NewTaskfileDecodeError(nil, node).WithMessage("invalid keys in command")
	}

	return errors.NewTaskfileDecodeError(nil, node).WithTypeMessage("command")
}

// parseTimeout rejects non-positive durations, which would otherwise read as no
// timeout at all - the unbounded run the key exists to prevent.
func parseTimeout(s string, node *yaml.Node) (time.Duration, error) {
	timeout, err := time.ParseDuration(s)
	if err != nil {
		return 0, errors.NewTaskfileDecodeError(err, node).WithMessage("invalid timeout format")
	}
	if timeout <= 0 {
		return 0, errors.NewTaskfileDecodeError(nil, node).WithMessage("timeout must be greater than zero")
	}
	return timeout, nil
}
