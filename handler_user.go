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


func handlerReset(s *state, cmd command) error {
	err := s.db.ResetUsers(context.Background())
	if err != nil {
		return err
	}
	fmt.Println("reset successful")
	return nil
}

func handlerGet(s *state, cmd command) error {
	ReturnedUsers, err := s.db.GetUsers(context.Background())
	if err != nil {
		return err
	}
	for _, user := range ReturnedUsers {
		if s.state_ptr.CurrentUserName == user.Name {
			fmt.Printf("* %v (current)\n", user.Name)
		} else {
		fmt.Printf("* %v\n", user.Name)
		}
	}
	return nil
} 


func handlerAgg(s *state, cmd command) error {
	feed, err := fetchFeed(context.Background(), "https://www.wagslane.dev/index.xml")
	if err != nil {
		return err
	}
	fmt.Printf("%+v\n", feed)
	return nil
}

func handlerAddFeed(s *state, cmd command) error {
	if len(cmd.cmd_needs) != 2 {
		return errors.New("name or url missing")
	}
	currentUser, err := s.db.GetUser(context.Background(), s.state_ptr.CurrentUserName)
	if err != nil {
		return err
	}
	feed_uuid := uuid.New()
        timestamp := time.Now()
        params := database.InsertFeedsParams{
                ID:             feed_uuid, 
                CreatedAt:      timestamp, 
                UpdatedAt:      timestamp,
                Name:           cmd.cmd_needs[0],
		Url:		cmd.cmd_needs[1],
		UserID:		currentUser.ID} 
        newFeed, err := s.db.InsertFeeds(context.Background(), params)
        if err != nil {
                return err
        }
	fmt.Printf("%+v\n", newFeed)
	return nil
}

func handlerListFeeds(s *state, cmd command) error {
	if len(cmd.cmd_needs) != 0 {
		return fmt.Errorf("usage: %s", cmd.name)
	}
	//This is where I left off; check internal/database/list.sql.go
	list_results, err := s.db.List(context.Background())
	if err != nil {
		return err
	}
	for _, item := range list_results {
		fmt.Printf("%v\n", item.FeedName)
		fmt.Printf("%v\n", item.Url)
		fmt.Printf("%v\n", item.UserName.String) 
	}
	return nil
}
