package main

import (
	"context"
	"fmt"
	"gator/internal/database"
	"log"
	"strconv"
)

func handlerBrowse(s *state, cmd command, user database.User) error{
	var limit int
	var err error
	switch len(cmd.Args){
	case 0:
		limit = 2
	case 1: 
		limit, err = strconv.Atoi(cmd.Args[0])
		if err != nil {
			return err
		}
	default:
		return fmt.Errorf("incorrect number of arguments, must be either 0 or 1, actual %v", cmd.Args)
	}
	posts, err := s.db.GetPostsForUser(
		context.Background(),
		database.GetPostsForUserParams{
			UserID: user.ID,
			Limit: int32(limit),
		},
	)
	if err != nil {
		return err
	}
	for _, post := range posts {
		log.Printf("%v", post)
	}
	return nil
}