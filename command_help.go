package main 

import "fmt"

type cliCommand struct {
name string  
description string
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"login":{
			name:"login",
			description:"sets user as current user in config file",
		},
		"register": {
			name:"register",
			description:"registers user to database",
		},
		"reset":{
			name:"reset",
			description:"resets users table in database",
		},
		"users":{
			name:"users",
			description:"prints name of all the users in database",
		},
		"agg":{
			name:"agg",
			description:"fetches feed from source in continous loop with provided time delay",
		},
		"feeds":{
			name:"feeds",
			description:"prints available feed details to console",
		},
		"addfeed":{
			name:"addfeed",
			description:"adds user feed source(Url) to databse",
		},
		"follow":{
			name:"follow",
			description:"adds Feed(feed_id) to user's feed_follows db table",
		},
		"unfollow":{
			name:"unfollow",
			description:"removes Feed(feed_id) from user's feed_follows db table",
		},
		"following":{
			name:"following",
			description:"Prints name of the feeds user has followed",
		},
		"help":{
			name: "help",
			description: "prints all the available commands to console",
		},
		"browse":{
			name:"browse",
			description:"Prints post details to console based on limit passed(by default: 2) & availability in database",
		},
	}
}

func handleHelpCommand(cmd string) {
   cmds := getCommands()
   
    if cmd == "" {
	 for name,_:= range cmds {
	  fmt.Printf("• %v\n",name)
	 }
    } else {
	  if _,ok := cmds[cmd]; !ok {
		fmt.Printf("%s,command not found\n",cmd)
	  } else {
		fmt.Printf("• %s\n",cmds[cmd].description)
	  }
	}
}