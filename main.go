package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/codevory/Gator/internal/config"
	"github.com/codevory/Gator/internal/database"
	_ "github.com/lib/pq"
)

type state struct {
	cfg     *config.Config
	queries *database.Queries
}

func main() {
	data, err := config.Read()
	if err != nil {
		log.Fatalf("err reading jsonfile : %v", err)
	}

	d := fmt.Sprintf("db_url : %v", data.DBurl)
	fmt.Println(d)

	db, err := sql.Open("postgres", data.DBurl)
	if err != nil {
		log.Fatalf("Error opening database: %v", err)
	}
	defer db.Close()

	savedState := &state{cfg: &data, queries: database.New(db)}

	var cmd command

	if len(os.Args) < 2 {
		log.Fatal("Error: not enough arguments were provided")
	}

	userArgs := os.Args[1:]
	cmd.name = userArgs[0]
	cmd.arguments = userArgs[1:]
   
	var appCmd commands
	appCmd.commands = make(map[string]func(*state, command) error)
	appCmd.register("login", handlerLogin)
	appCmd.register("register", handleRegister)
	appCmd.register("reset", handleDeleteUsers)
	appCmd.register("users", handleGetUsers)
	appCmd.register("agg", handleAggCommand)
	appCmd.register("feeds", handleGetFeeds)
	appCmd.register("addfeed", middlewareLoggedIn(handleAddFeed))
	appCmd.register("follow", middlewareLoggedIn(handleFollowFeed))
	appCmd.register("unfollow", middlewareLoggedIn(handleUnfollowFeed))
	appCmd.register("following", middlewareLoggedIn(handleFeedFollowsForUser))
	appCmd.register("browse",middlewareLoggedIn(handleBrowse))

	regCommands := getCommands()
	if _,ok := regCommands[cmd.name]; !ok {
       fmt.Printf("No such '%s' command found\n",cmd.name)
       return
	}

	if strings.ToLower(cmd.name) == "help" {
		if len(cmd.arguments) < 1 {
			handleHelpCommand("")
		} else if len(cmd.arguments) >= 2 && cmd.arguments[0] == "-"{
			handleHelpCommand(strings.ToLower(cmd.arguments[1]))
		} else {
			fmt.Printf("invalid syntax, try 'go run . help - <command name>\n")
		}
		return
	}

	err = appCmd.run(savedState, cmd)
	if err != nil {
		err := fmt.Sprintf("Error: %v", err)
		log.Fatal(err)
    } 
	fmt.Println()
}
