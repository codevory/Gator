package main

import (
	"context"
	"github.com/codevory/Gator/blogAggregator/internal/database"
)

func middlewareLoggedIn(handler func(s *state, cmd command, User database.User) error) func(s *state, cmd command) error {
	return func(s *state, cmd command) error {
		user, err := s.queries.GetUser(context.Background(), s.cfg.User)
		if err != nil {
			return err
		}

		return handler(s, cmd, user)
	}
}
