package main

import (
	"fmt"
)

func command_pokedex(cfg *config, args ...string) error {

	fmt.Println("Your Pokedex:")
	if len(cfg.pokedex) == 0 {
		fmt.Println(" - You do not have any Pokemon")
	}
	for _, pokemonStruct := range cfg.pokedex {
		fmt.Printf(" - %s\n", pokemonStruct.Name)
	}

	return nil
}
