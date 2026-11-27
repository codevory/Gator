package main 

import (
	"fmt"
	"errors"
)


func handlerLogin(s *state,cmd command) error {
	if len(cmd.arguments) < 1 {
		return errors.New("requires atleast 1 argument")
	}

	d := s.cfg
	err := d.SetUser(cmd.arguments[0])
	if err != nil {
		return err 
	}

	fmt.Println(fmt.Sprintf("user has been set as %v",cmd.arguments[0]))
	return nil
}