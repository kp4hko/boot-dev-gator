package main

import (
	"context"
	"fmt"
	"gator/internal/database"
	"log"
)

func handlerUnfollow(s *state, cmd command, user database.User) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("incorrect number of arguments, must be 1, actual %v", cmd.Args)
	}
	url := cmd.Args[0]
	feed, err := s.db.GetFeedByUrl(context.Background(), url)
	if err != nil {
		return err
	}
	feedUnfollow, err := s.db.DeleteFeedFollow(
		context.Background(),
		database.DeleteFeedFollowParams{
			UserID: user.ID,
			FeedID: feed.ID,
		},
	)
	if err != nil {
		return err
	}
	log.Printf("%v unfollowed", feedUnfollow)
	return nil

}