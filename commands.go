package main 

import "log"


type command struct {
  name string 
  arguments []string
}

type commands struct {
	commands map[string]func(*state,command) error
}

func(c* commands) run(s *state,cmd command) error {
	err := c.commands[cmd.name](s,cmd)
	if err != nil {
		return err 
	}

	return nil
}

func(c* commands) register(name string, f func(*state, command) error){
  if name == "" {
	log.Fatal("name is requirqed!")
  }

  c.commands[name] = f 
}