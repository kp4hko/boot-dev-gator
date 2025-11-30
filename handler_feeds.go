package main

import (
	"context"
	"log"
)

func handlerFeeds(s *state, cmd command) error {
	feeds, err := s.db.GetFeedsWithUserInfo(
		context.Background(),
	)
	if err != nil {
		return err
	}
	for _, feed := range feeds {
		log.Printf("%v - %v - %v", feed.Name, feed.Url, feed.Name_2)
	}
	return nil
}