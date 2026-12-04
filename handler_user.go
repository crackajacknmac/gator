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

func handlerAddFeed(s *state, cmd command, user database.User) error {
	if len(cmd.cmd_needs) != 2 {
		return errors.New("name or url missing")
	}
	/*currentUser, CUerr := s.db.GetUser(context.Background(), s.state_ptr.CurrentUserName)
	if CUerr != nil {
		return CUerr
	}*/
	feed_uuid := uuid.New()
        timestamp := time.Now()
        Addparams := database.InsertFeedsParams{
                ID:             feed_uuid, 
                CreatedAt:      timestamp, 
                UpdatedAt:      timestamp,
                Name:           cmd.cmd_needs[0],
		Url:		cmd.cmd_needs[1],
		UserID:		user.ID,
	} 
        newFeed, Adderr := s.db.InsertFeeds(context.Background(), Addparams)
        if Adderr != nil {
                return Adderr
        }
	follow_uuid := uuid.New()
	FollowParams := database.CreateFollowFeedsParams{
		ID:		follow_uuid,
		CreatedAt:	Addparams.CreatedAt,
		UpdatedAt:	Addparams.UpdatedAt,
		UserID:		user.ID,
		FeedID:		Addparams.ID,
	}
	AddFollow, AFerr := s.db.CreateFollowFeeds(context.Background(), FollowParams)
	if AFerr != nil {
		return AFerr
	}
	fmt.Printf("%+v\n", AddFollow.FeedName)
	fmt.Printf("%+v\n", newFeed)
	return nil
}

func handlerListFeeds(s *state, cmd command) error {
	if len(cmd.cmd_needs) != 0 {
		return fmt.Errorf("usage: %s", cmd.name)
	}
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


func handlerFollow(s *state, cmd command, user database.User) error {
	if len(cmd.cmd_needs) != 1 {
		return errors.New("no url provided")
	}
	/*currentUser, err := s.db.GetUser(context.Background(), s.state_ptr.CurrentUserName)
        if err != nil {
                return err
        }*/
        follow_uuid := uuid.New()
	timestamp := time.Now()
	follow_feed, err := s.db.GetFeedUrl(context.Background(), cmd.cmd_needs[0])
	if err != nil {
		return err
	}
        params := database.CreateFollowFeedsParams{
                ID:             follow_uuid,
                CreatedAt:      timestamp,
                UpdatedAt:      timestamp,
                UserID:         user.ID,
		FeedID:		follow_feed.ID,
	}
	new_follow, err := s.db.CreateFollowFeeds(context.Background(), params)
	if err != nil {
		return err
	}
	fmt.Printf("%v\n", new_follow.UserName)
	fmt.Printf("%v\n", new_follow.FeedName)
	return nil 
}


func handlerFollowing(s *state, cmd command, user database.User) error {
	if len(cmd.cmd_needs) != 0 {
                return fmt.Errorf("usage: %s", cmd.name)
        }
	/*currentUser, err := s.db.GetUser(context.Background(), s.state_ptr.CurrentUserName)
        if err != nil {
                return err
        }*/
	currentFeeds, err := s.db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return err
	}
	for _, feed := range currentFeeds{
		fmt.Printf("%v\n", feed.FeedName)
	}
	return nil
}

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error,) func(*state, command) error {
	return func(s *state, cmd command) error {
		currentUser, err := s.db.GetUser(context.Background(), s.state_ptr.CurrentUserName)
        		if err != nil {
                		return err
			}
	return handler(s, cmd, currentUser)
	}
}


func handlerUnfollow(s *state, cmd command, user database.User) error {
	if len(cmd.cmd_needs) != 1 {
		return errors.New("number of arguments invalid for given command")
	}
	badfeedURL := cmd.cmd_needs[0]
	fetchfeedID, fetcherr := s.db.GetFeedUrl(context.Background(), badfeedURL)
		if fetcherr != nil {
			return fetcherr
		}
	unfollowParams := database.UnfollowFeedsParams{
		UserID:		user.ID,
		FeedID:		fetchfeedID.ID,
	}
	err := s.db.UnfollowFeeds(context.Background(), unfollowParams)
	if err != nil {
		return err
	}
	return nil
}
