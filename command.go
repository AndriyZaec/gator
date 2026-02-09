package main

import (
	"errors"
)

type command struct {
	name string
	args []string
}

func argsValidate(required int, args []string) error {
	if len(args) < required {
		return errors.New("additional args required")
	}

	return nil
}

type commands struct {
	registeredCommands map[string]func(*state, command) error
}

func (c *commands) run(s *state, cmd command) error {
	err := c.registeredCommands[cmd.name](s, cmd)
	if err != nil {
		return err
	} else {
		return nil
	}
}

func (c *commands) register(name string, f func(s *state, cmd command) error) {
	c.registeredCommands[name] = f
}
