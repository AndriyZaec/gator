package main

import (
	"github.com/andriyzaec/gator/internal/config"
	"github.com/andriyzaec/gator/internal/database"
)

type state struct {
	db  *database.Queries
	cfg *config.Config
}
