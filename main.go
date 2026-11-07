package main

import (
"fmt"
"os"
"github.com/crackajacknmac/gator/internal/config"
)


type state struct {
	state_ptr *config.Config
}


func main() {
	mainConfig, err := config.Read()
	if err != nil {
		fmt.Println(err)
		return
	}
	handler_call := state{state_ptr: &mainConfig}

	new_command := commands{registry:make(map[string]func(*state, command) error)}
	new_command.register("login", handlerLogin)
	if len(os.Args) < 2 {
		fmt.Println("not enough arguments were provided")
		os.Exit(1)
	}
	given_command := command{}
	given_command.name = os.Args[1]
	given_command.cmd_needs = os.Args[2:]
	cmd_err := new_command.run(&handler_call, given_command)
	if cmd_err != nil {
		fmt.Println(cmd_err)
		os.Exit(1)
	}

	os.Exit(0)
}
