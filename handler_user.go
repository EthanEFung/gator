package main

import (
	"context"
	"fmt"

	"github.com/ethanefung/gator/internal/database"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("Usage: gator login <username>")
	}
	username := cmd.args[0]
	user, err := s.db.GetUser(context.Background(), username)
	if err != nil {
		return err
	}
	if err := s.cfg.SetUser(user.Name); err != nil {
		return err
	}
	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("Usage: gator register <username>")
	}
	username := cmd.args[0]
	user, err := s.db.CreateUser(context.Background(), username)
	if err != nil {
		return err
	}
	if err := s.cfg.SetUser(user.Name); err != nil {
		return err
	}
	return nil
}

func handlerReset(s *state, cmd command) error {
	if len(cmd.args) != 0 {
		return fmt.Errorf("Usage: gator reset")
	}
	if err := s.db.TruncateUsers(context.Background()); err != nil {
		return err
	}
	return nil
}

func handlerUsers(s *state, cmd command) error {
	users, err := s.db.ListUsers(context.Background())
	if err != nil {
		return err
	}
	for _, user := range users {
		format := "* %s"
		if user.Name == s.cfg.CurrentUserName {
			format += " (current)"
		}
		format += "\n"
		fmt.Printf(format, user.Name)
	}
	return nil
}

func middlewareLoggedIn(cb func(s *state, cmd command, user database.User) error) func(*state, command) error {
	return func(s *state, cmd command) error {
		user, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
		if err != nil {
			return err
		}
		return cb(s, cmd, user)
	}
}
