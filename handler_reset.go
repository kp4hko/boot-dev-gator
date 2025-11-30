package main

import (
	"context"
	"log"
)

func handlerReset(s *state, cmd command) error {
	err := s.db.DeleteAllUsers(
		context.Background(),
	)
	if err != nil {
		return err
	}

	log.Println("the database is reset")
	return nil
}