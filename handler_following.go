package main

import (
	"context"
	"gator/internal/database"
	"log"
)

func handlerFollowing(s *state, cmd command, user database.User) error {
	followedFeeds, err := s.db.GetFeedFollowsForUser(
		context.Background(),
		user.ID,
	)
	if err != nil {
		return err
	}
	for _, feed := range followedFeeds {
		log.Printf("%v", feed)
	}
	return nil
}