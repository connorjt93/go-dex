package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func commandMapb(cfg *config, args ...string) error {
	var locations struct {
		Next     string `json:"next"`
		Previous string `json:"previous"`
		Results  []struct {
			Name string `json:"name"`
		} `json:"results"`
	}
	//checks if the previous page is available in the cache
	if cachedData, _ := cfg.cache.Get(cfg.previous); cachedData != nil {
		err := json.Unmarshal([]byte(cachedData), &locations)
		if err != nil {
			return err
		}
		cfg.next = locations.Next
		cfg.previous = locations.Previous
		for _, loc := range locations.Results {
			fmt.Println(loc.Name)
		}
		return nil
	}

	if cfg.previous == "" {
		fmt.Println("you're on the first page")
		return nil
	}
	resp, err := http.Get(cfg.previous)
	if err != nil {
		fmt.Println("Error fetching map data:", err)
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("Error reading response body:", err)
		return err
	}

	err = json.Unmarshal(body, &locations)
	if err != nil {
		fmt.Println("Error parsing JSON:", err)
		return err
	}
	//caches the fetched data for future use
	cfg.cache.Add(cfg.previous, body)

	cfg.next = locations.Next
	cfg.previous = locations.Previous

	for _, loc := range locations.Results {
		fmt.Println(loc.Name)
	}
	return nil
}
