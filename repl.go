package main

import (
	"bufio"
	"go_dex/internal/dextools"
	"os"
	"strings"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*config, ...string) error
}

type config struct {
	commands map[string]cliCommand
	next     string
	previous string
	cache    *dextools.Cache
	pokedex  map[string]Pokemon
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Displays the next map area",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Displays the previous map area",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore",
			description: "Explore a location for Pokemon encounters",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Attempt to catch a Pokemon",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Inspect a Pokemon in your Pokedex",
			callback:    commandInspect,
		},
		"view": {
			name:        "view",
			description: "View all caught Pokemon in your Pokedex",
			callback:    commandView,
		},
	}
}

func cleanInput(text string) []string {
	words := strings.Fields(strings.ToLower(text))
	return words
}

func addPokemon(cfg *config, pkmn Pokemon) {
	cfg.pokedex[pkmn.Name] = pkmn
}

func startRepl(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin)
	if scanner.Err() != nil {
		println("Error:", scanner.Err().Error())
		return
	}
	commands := getCommands()
	for {
		print("Pokedex > ")
		scanner.Scan()
		input := scanner.Text()
		words := cleanInput(input)
		//if first word is a valid command, execute it, otherwise print "Unknown command"
		//if command needs an argument, uses the second word as the argument
		if len(words) == 0 {
			continue
		}
		cmd, exists := commands[words[0]]
		args := words[1:]
		if exists {
			err := cmd.callback(cfg, args...)
			if err != nil {
				println("Error:", err.Error())
			}
		} else {
			println("Unknown command")
		}
	}
}
