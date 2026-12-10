package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/codevory/Gator/blogAggregator/internal/database"
	"github.com/google/uuid"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.arguments) < 1 {
		return errors.New("requires atleast 1 argument")
	}

	u, err := s.queries.GetUser(context.Background(), strings.ToLower(cmd.arguments[0]))
	if err != nil {
		return err
	}

	d := s.cfg
	err = d.SetUser(u.Name)
	if err != nil {
		return err
	}

	fmt.Println(fmt.Sprintf("user has been set as %v", u.Name))
	return nil
}

func handleRegister(s *state, cmd command) error {
	if len(cmd.arguments) < 1 {
		return errors.New("requires atleast 1 argument")
	}

	var newUserParams = database.CreateUserParams{Name: strings.ToLower(cmd.arguments[0]), ID: uuid.New(), CreatedAt: time.Now(), UpdatedAt: time.Now()}
	u, err := s.queries.CreateUser(context.Background(), newUserParams)
	if err != nil {
		return err
	}

	d := s.cfg
	err = d.SetUser(u.Name)
	if err != nil {
		return err
	}

	fmt.Println(fmt.Sprintf("User: %v, registered successfully",u.Name))
	return nil
}

func handleDeleteUsers(s *state,cmd command) error {
	err := s.queries.DeleteUsers(context.Background())
	if err != nil {
		fmt.Println("Failed to delete users from Database😞")
		return err
	}

	fmt.Println("Users deleted from Database successfully🎊")
	return nil
}

func handleGetUsers(s *state,cmd command) error {
	names,err := s.queries.GetUsers(context.Background())
	if err != nil {
		return err
	}

	for _,name := range names {
		if strings.EqualFold(name,s.cfg.User){
			fmt.Printf("* %v (current)\n",name)
		} else {
			fmt.Printf("* %v\n",name)
		}
	}

	return nil
}