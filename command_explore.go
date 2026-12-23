package main

import (
	"errors"
	"fmt"
)

func command_explore(cfg *config, args ...string) error {

	if len(args) == 0 {
		return errors.New("usage: explore <location-area>")
	}

	location := args[0]
	fmt.Printf("Exploring %s...\n", location)
	la, err := cfg.pokeapiClient.GetLocationArea(location)
	if err != nil {
		return err
	}
	if len(la.PokemonEncounters) == 0 {
		fmt.Printf("Sorry, no pokemon in this area.\n")
	}

	for _, pokemonStruct := range la.PokemonEncounters {
		fmt.Printf(" - %s\n", pokemonStruct.Pokemon.Name)
	}

	return nil
}
