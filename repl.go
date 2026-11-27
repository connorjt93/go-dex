package main

import (
	"bufio"
	"fmt"
	"go_dex/internal/dextools"
	"os"
	"strings"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*config) error
}

type config struct {
	commands map[string]cliCommand
	next     string
	previous string
	cache    *dextools.Cache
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
			callback: func(cfg *config) error {
				fmt.Println("listing args:", os.Args)

				if len(os.Args) != 0 {
					println("Usage: explore <location>")
					return nil
				}
				fmt.Println("Exploring location:", os.Args[1])
				location := os.Args[1]
				fmt.Println("Location to explore:", location)
				return commandExplore(cfg, location)
			},
		},
	}
}

func cleanInput(text string) []string {
	words := strings.Fields(strings.ToLower(text))
	return words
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
		if exists {
			err := cmd.callback(cfg)
			if err != nil {
				println("Error:", err.Error())
			}
		} else {
			println("Unknown command")
		}
	}
}
