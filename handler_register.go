package main

import (
	"context"
	"fmt"
	"gator/internal/database"
	"log"
	"time"

	"github.com/google/uuid"
)

func handlerRegister(s *state, cmd command) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("incorrect number of arguments, must be 1, actual %v", cmd.Args)
	}
	name := cmd.Args[0]
	user, err := s.db.CreateUser(
		context.Background(),
		database.CreateUserParams{
			ID: uuid.New(),
			CreatedAt: time.Now().UTC(),
			UpdatedAt: time.Now().UTC(),
			Name: name,
		},
	)
	if err != nil {
		return err
	}
	s.cfg.SetUser(user.Name)
	log.Printf("User %v created", user)
	return nil
}