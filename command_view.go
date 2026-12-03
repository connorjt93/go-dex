package main

import (
	"fmt"
	"sort"
)

func commandView(cfg *config, args ...string) error {
	//views all caught pokemon in the pokedex
	if len(cfg.pokedex) == 0 {
		fmt.Println("No Pokemon caught yet!")
		return nil
	}
	//creates a copy of caught pokemon and sorts by id number
	pokemonList := make([]Pokemon, 0, len(cfg.pokedex))
	for _, pkmn := range cfg.pokedex {
		pokemonList = append(pokemonList, pkmn)
	}
	sort.Slice(pokemonList, func(i, j int) bool {
		return pokemonList[i].ID < pokemonList[j].ID
	})
	fmt.Println("Caught Pokemon:")
	for _, pkmn := range pokemonList {
		fmt.Printf("  - %s\n", pkmn.Name)
	}
	return nil
}
