package main  

import (
	"fmt"
	"log"
	"os"
	"github.com/codevory/Gator/blogAggregator/internal/config"
) 

type state struct {
	cfg *config.Config
}

func main(){ 

    data,err := config.Read()
    if err != nil {
		log.Fatalf("err reading jsonfile : %v",err)
	}
	
	d := fmt.Sprintf("db_url : %v,current_user_name : %v",data.DBurl,data.User)
	fmt.Println(d)
	
	savedState := &state{cfg:&data}

	var cmd command
	
    if len(os.Args) < 2 {
		log.Fatal("Error: not enough arguments were provided")
	}
	
	userArgs := os.Args[1:]
	cmd.name = userArgs[0]
	cmd.arguments = userArgs[1:]

	var cmds commands
	cmds.commands = make(map[string]func(*state,command) error)
	cmds.commands["login"] = handlerLogin
    
	err = cmds.run(savedState,cmd)
	if err != nil {
		err := fmt.Sprintf("Error: %v",err)
		log.Fatal(err)
	}
	fmt.Println()
}
