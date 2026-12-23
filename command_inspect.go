package main

import (
	"errors"
	"fmt"
)

func command_inspect(cfg *config, args ...string) error {
	if len(args) == 0 {
		return errors.New("usage: inspect <Pokemon>")
	}

	pokemonArg := args[0]

	pokemonStruct, ok := cfg.pokedex[pokemonArg]
	if !ok {
		fmt.Println("you have not caught that pokemon")
		return nil
	}

	fmt.Printf("Name: %s\n", pokemonStruct.Name)
	fmt.Printf("Height: %d\n", pokemonStruct.Height)
	fmt.Printf("Weight: %d\n", pokemonStruct.Weight)
	fmt.Printf("Stats:\n")
	for _, item := range pokemonStruct.Stats {
		fmt.Printf("  -%s: %d\n", item.Stat.Name, item.BaseStat)

	}
	fmt.Printf("Types:\n")
	for _, item := range pokemonStruct.Types {
		fmt.Printf("  -%s\n", item.Type.Name)

	}
	return nil
}
