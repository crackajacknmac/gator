package main

import (
"errors"
)


type command struct {
	name string
	cmd_needs []string
}
type commands struct {
	registry map[string]func(*state, command) error
}



func (c *commands) run(s *state, cmd command) error {
	handler, ok := c.registry[cmd.name]
		if !ok {
			return errors.New("command not found")
		}
	return handler(s, cmd)
}



func (c *commands) register(name string, f func(*state, command)error) {
	c.registry[name] = f
}

