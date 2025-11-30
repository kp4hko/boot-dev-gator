package main

import (
	"context"
	"fmt"
	"log"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("incorrect number of arguments, must be 1, actual %v", cmd.Args)
	}
	username := cmd.Args[0]

	user, err := s.db.GetUser(
		context.Background(),
		username,
	)
	if err != nil {
		return err
	}

	err = s.cfg.SetUser(user.Name)
	if err != nil {
		return err
	}

	log.Printf("the user has been set to %v", username)
	return nil
}