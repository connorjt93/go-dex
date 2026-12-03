package main

import (
	"fmt"
)

func commandInspect(cfg *config, args ...string) error {
	if len(args) == 0 {
		return fmt.Errorf("no Pokemon specified")
	}
	pokemon := args[0]

	pkmn, exists := cfg.pokedex[pokemon]
	if !exists {
		//future can give locations to catch this Pokemon
		return fmt.Errorf("%s has not been caught yet!", pokemon)
	}

	fmt.Printf("Inspecting %s:\n", pkmn.Name)
	fmt.Printf("ID: %d\n", pkmn.ID)
	fmt.Printf("Height: %d\n", pkmn.Height)
	fmt.Printf("Weight: %d\n", pkmn.Weight)
	//prints base stats
	fmt.Println("Base Stats:")
	for _, stat := range pkmn.Stats {
		fmt.Printf("  -%s: %d\n", stat.Stat.Name, stat.BaseStat)
	}

	//prints pokemon types
	fmt.Println("Types:")
	for _, t := range pkmn.Types {
		fmt.Printf("  %s\n", t.Type.Name)
	}
	return nil
}
