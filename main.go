package main

import _ "github.com/lib/pq"

import (
"fmt"
"os"
"github.com/crackajacknmac/gator/internal/config"
"database/sql"
"github.com/crackajacknmac/gator/internal/database"
)


type state struct {
	state_ptr *config.Config
	db *database.Queries
}


func main() {
	mainConfig, err := config.Read()
	if err != nil {
		fmt.Println(err)
		return
	}


	the_database, db_err := sql.Open("postgres", mainConfig.DbUrl)
	if db_err != nil {
		fmt.Println(db_err)
		os.Exit(1)
	}
	db_queries := database.New(the_database)
	handler_call := state{
		state_ptr: 	&mainConfig,
		db:		db_queries}



	new_command := commands{registry:make(map[string]func(*state, command) error)}
	new_command.register("login", handlerLogin)
	new_command.register("register", handlerRegister)
	new_command.register("reset", handlerReset)
	new_command.register("users", handlerGet) 
	new_command.register("agg", handlerAgg)
	new_command.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	new_command.register("feeds", handlerListFeeds)
	new_command.register("follow", middlewareLoggedIn(handlerFollow))
	new_command.register("following", middlewareLoggedIn(handlerFollowing))
	new_command.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	new_command.register("browse", middlewareLoggedIn(handlerBrowse))
	if len(os.Args) < 2 {
		fmt.Println("not enough arguments")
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
