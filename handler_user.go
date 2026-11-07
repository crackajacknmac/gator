package main

import (
"errors"
"fmt"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.cmd_needs) == 0 {
		return errors.New("username required")
	}
	err := s.state_ptr.SetUser(cmd.cmd_needs[0])
	if err != nil {
		return err
	}
	fmt.Println("username has been set")
	return nil
}
