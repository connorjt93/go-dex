package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func commandMap(cfg *config, args ...string) error {

	var locations struct {
		Next     string `json:"next"`
		Previous string `json:"previous"`
		Results  []struct {
			Name string `json:"name"`
		} `json:"results"`
	}

	//loops through cached data to see if the current next URL has already been fetched
	if cachedData, _ := cfg.cache.Get(cfg.next); cachedData != nil {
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

	resp, err := http.Get(cfg.next)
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

	//unmarshals JSON body to get the next and previous URLs for pagination, as well as the location names

	err = json.Unmarshal(body, &locations)
	if err != nil {
		fmt.Println("Error parsing JSON:", err)
		return err
	}

	//caches the fetched data for future use
	cfg.cache.Add(cfg.next, body)

	cfg.next = locations.Next
	cfg.previous = locations.Previous

	for _, loc := range locations.Results {
		fmt.Println(loc.Name)
	}

	return nil
}
