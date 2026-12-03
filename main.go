package main

import (
	"go_dex/internal/dextools"
	"time"
)

func main() {

	timeout := 5 * time.Minute
	cfg := &config{
		commands: getCommands(),
		next:     "https://pokeapi.co/api/v2/location-area/",
		previous: "",
		cache:    dextools.NewCache(timeout),
		pokedex:  make(map[string]Pokemon),
	}
	startRepl(cfg)
}
