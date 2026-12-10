package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/codevory/Gator/blogAggregator/internal/config"
	"github.com/codevory/Gator/blogAggregator/internal/database"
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

	d := fmt.Sprintf("db_url : %v,current_user_name : %v", data.DBurl, data.User)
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
	appCmd.commands["login"] = handlerLogin
	appCmd.commands["register"] = handleRegister
	appCmd.commands["reset"] = handleDeleteUsers
	appCmd.commands["users"] = handleGetUsers

	err = appCmd.run(savedState, cmd)
	if err != nil {
		err := fmt.Sprintf("Error: %v", err)
		log.Fatal(err)
	}
	fmt.Println()

}
