package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/andriyzaec/gator/internal/database"
	"github.com/google/uuid"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) < 1 {
		return errors.New("no user input")
	}
	user, err := s.db.GetUser(context.Background(), cmd.args[0])
	if err != nil {
		return err
	}

	err = s.cfg.SetUser(cmd.args[0])
	if err != nil {
		return err
	}

	log.Println("User:", user.Name, "logged in")

	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.args) < 1 {
		return errors.New("no user input")
	}

	name := cmd.args[0]

	existed, _ := s.db.GetUser(context.Background(), name)
	if (existed != database.User{}) {
		return errors.New("user already exist")
	}

	usr, err := s.db.CreateUser(context.Background(), database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.args[0],
	})
	if err != nil {
		return err
	}

	s.cfg.SetUser(usr.Name)
	fmt.Println("User:", usr.Name, "created")
	return nil
}

func handlerReset(s *state, _ command) error {
	err := s.db.Reset(context.Background())
	return err
}

func handlerUsers(s *state, _ command) error {
	users, err := s.db.GetUsers(context.Background())
	if err != nil {
		return err
	}
	for _, v := range users {
		if v.Name != s.cfg.CurrentUserName {
			fmt.Println("*", v.Name)
		} else {
			fmt.Println("*", v.Name, "(current)")
		}
	}

	return nil
}
