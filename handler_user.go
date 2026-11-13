package main

import (
"errors"
"fmt"
"time"
"context"
"github.com/google/uuid"
"github.com/crackajacknmac/gator/internal/database"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.cmd_needs) == 0 {
		return errors.New("username required")
	}
	_, get_err := s.db.GetUser(context.Background(), cmd.cmd_needs[0])
	if get_err != nil {
		return get_err
	}
	err := s.state_ptr.SetUser(cmd.cmd_needs[0])
	if err != nil {
		return err
	}
	fmt.Println("username has been set")
	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.cmd_needs) == 0 {
		return errors.New("username required")
	}
	db_uuid := uuid.New()
	timestamp := time.Now()
	params := database.CreateUserParams{
		ID:		db_uuid, 
		CreatedAt:	timestamp, 
		UpdatedAt:	timestamp,
		Name:		cmd.cmd_needs[0]} 
	db_user, err := s.db.CreateUser(context.Background(), params)
	if err != nil {
		return err
	}
	set_err := s.state_ptr.SetUser(db_user.Name)
	if set_err != nil {
		return set_err
	}
	fmt.Println(db_user)
	return nil
}
