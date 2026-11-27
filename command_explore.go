package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func commandExplore(cfg *config, location ...string) error {
	if len(location) == 0 {
		return fmt.Errorf("no location specified")
	}

	locURL := fmt.Sprintf("https://pokeapi.co/api/v2/location-area/%s", location[0])
	type PokemonEncounters struct {
		PokemonEncounters []struct {
			Pokemon struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"pokemon"`
		} `json:"pokemon_encounters"`
	}
	var encounters PokemonEncounters
	//checks if the location data is available in the cache
	if cachedData, _ := cfg.cache.Get(locURL); cachedData != nil {
		err := json.Unmarshal([]byte(cachedData), &encounters)
		if err != nil {
			return err
		}
		for _, encounter := range encounters.PokemonEncounters {
			fmt.Println(encounter.Pokemon.Name)
		}
		fmt.Println("Data loaded from cache")
		return nil
	}

	//fetches the Pokemon encounters for the given location
	resp, err := http.Get(locURL)
	if err != nil {
		fmt.Println("Error fetching location data:", err)
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("Error reading response body:", err)
		return err
	}

	err = json.Unmarshal(body, &encounters)
	if err != nil {
		fmt.Println("Error parsing JSON:", err)
		return err
	}

	for _, encounter := range encounters.PokemonEncounters {
		fmt.Println(encounter.Pokemon.Name)
	}
	//caches the fetched data for future use
	cfg.cache.Add(locURL, body)

	return nil
}
