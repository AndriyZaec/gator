package main

import (
	"fmt"
	"log"

	"github.com/andriyzaec/gator/internal/config"
)

func main() {
	cfg, err := config.Read()
	if err != nil {
		log.Fatalf("Error reading config file: %v", err)
	}

	err = cfg.SetUser("lane")
	if err != nil {
		log.Fatalf("Error seting user: %v", err)
	}

	cfg, err = config.Read()
	if err != nil {
		log.Fatalf("Error reading config file: %v", err)
	}

	fmt.Println("Current config:")
	fmt.Printf("%+v\n", cfg)
}
