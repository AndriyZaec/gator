package main

import (
	"log"
	"os"

	"github.com/andriyzaec/gator/internal/config"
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
	s = state{
		cfg: &cfg,
	}

	// Registration
	cmds.register("login", handlerLogin)

	// Check commands
	osArgs := os.Args
	if len(osArgs) <= 2 {
		log.Fatalf("Wrong argument list")
	}

	cmdName := osArgs[1]
	args := osArgs[2:]

	cmd := command{
		name: cmdName,
		args: args,
	}

	cmds.run(&s, cmd)
}
