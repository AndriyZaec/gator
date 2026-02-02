package main

import (
	"log"
)

type command struct {
	name string
	args []string
}

func handlerLogin(s *state, cmd command) error {
	err := s.cfg.SetUser(cmd.args[0])
	if err != nil {
		return err
	}

	log.Println("User:", cmd.args[0], "set")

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
