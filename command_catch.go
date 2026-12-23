package main

import (
	"errors"
	"fmt"
	"math/rand"
	"time"
)

const (
	green  = "\033[32m"
	yellow = "\033[33m"
	bold   = "\033[1m"
	reset  = "\033[0m"
)

func command_catch(cfg *config, args ...string) error {

	if len(args) == 0 {
		return errors.New("usage: catch <pokemon>")
	}

	pokemonArg := args[0]
	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonArg)
	pokemonStruct, err := cfg.pokeapiClient.GetPokemon(pokemonArg)
	if err != nil {
		return err
	}

	chance := catchChance(pokemonStruct.BaseExperience)
	animateThrow()
	if rand.Intn(100) < chance {
		celebrate(pokemonStruct.Name)
		cfg.pokedex[pokemonStruct.Name] = pokemonStruct
	} else {
		fmt.Printf("%s escaped!\n", pokemonStruct.Name)
	}

	return nil

}

func catchChance(BaseExperience int) int {
	chance := 100 - BaseExperience/4
	return max(chance, 5)
}

func animateThrow() {
	frames := []string{"(o)  ", " (o) ", "  (o)", " (o) "}
	for i := 0; i < 12; i++ {
		fmt.Printf("\r%s", frames[i%len(frames)])
		time.Sleep(125 * time.Millisecond)
	}
	fmt.Print("\r\033[K") // clear the line
}

func celebrate(name string) {
	fmt.Printf("%s*  .  *  .  *  .  *%s\n", yellow, reset)
	fmt.Printf("%s%s  %s was caught!%s\n", bold, green, name, reset)
	fmt.Printf("%s*  .  *  .  *  .  *%s\n", yellow, reset)
}
