package main

import (
	"fmt"
)

func command_map(cfg *config, args ...string) error {

	if cfg.next == nil {
		fmt.Println("You're on the last page.")
		return nil
	}

	areas, err := cfg.pokeapiClient.GetLocationAreas(*cfg.next)

	if err != nil {
		return err
	}

	cfg.previous = areas.Previous
	cfg.next = areas.Next

	for _, location := range areas.Results {
		fmt.Printf("%s\n", location.Name)
	}

	return nil
}

func command_mapb(cfg *config, args ...string) error {

	if cfg.previous == nil {
		fmt.Println("You're on the first page.")
		return nil
	}

	areas, err := cfg.pokeapiClient.GetLocationAreas(*cfg.previous)

	if err != nil {
		return err
	}

	cfg.previous = areas.Previous
	cfg.next = areas.Next

	for _, location := range areas.Results {
		fmt.Printf("%s\n", location.Name)
	}

	return nil
}
