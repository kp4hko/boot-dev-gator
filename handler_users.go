package main

import (
	"context"
	"log"
)

func handlerUsers(s *state, cmd command) error {
	users, err := s.db.GetUsers(
		context.Background(),
	)
	if err != nil {
		return err
	}
	for _, user := range users {
		userStr := user.Name
		if userStr == s.cfg.CurrentUserName {
			userStr += " (current)"
		}
		log.Printf("* %v", userStr)
	}
	return nil
}