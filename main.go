package main

import (
	"database/sql"
	"log"
	"os"

	_ "github.com/lib/pq"

	"github.com/andriyzaec/gator/internal/config"
	"github.com/andriyzaec/gator/internal/database"
)

var (
	s    = state{}
	cmds = commands{
		registeredCommands: make(map[string]func(*state, command) error),
	}
)

func main() {
	// Read config
	cfg, err := config.Read()
	if err != nil {
		log.Fatalf("error reading config: %v", err)
	}
	db, err := sql.Open("postgres", cfg.DBURL)
	if err != nil {
		log.Fatalf("cant open db connection: %v", err)
	}
	dbQueries := database.New(db)

	s = state{
		db:  dbQueries,
		cfg: &cfg,
	}

	// Registration
	cmds.register("login", handlerLogin)
	cmds.register("register", handlerRegister)
	cmds.register("reset", handlerReset)
	cmds.register("users", handlerUsers)
	cmds.register("agg", handlerAgg)
	cmds.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	cmds.register("feeds", handlerFeeds)
	cmds.register("follow", middlewareLoggedIn(handlerFollow))
	cmds.register("following", handlerFollowing)
	cmds.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	cmds.register("browse", middlewareLoggedIn(handlerBrowse))

	// Check commands
	osArgs := os.Args
	if len(osArgs) <= 1 {
		log.Fatal("commands expected")
	}

	cmdName := osArgs[1]
	var args []string
	if len(osArgs) > 2 {
		args = osArgs[2:]
	} else {
		args = []string{}
	}

	cmd := command{
		name: cmdName,
		args: args,
	}

	err = cmds.run(&s, cmd)
	if err != nil {
		log.Fatal(err)
	}
}
