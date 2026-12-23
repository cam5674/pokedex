package main

import (
	"time"

	"github.com/cam5674/pokedexcli/internal/pokeapi"
)

func main() {

	startURL := "https://pokeapi.co/api/v2/location-area/"
	cfg := config{
		commandRegistry: getCommands(),
		next:            &startURL,
		previous:        nil,
		pokeapiClient:   pokeapi.NewClient(5*time.Second, 30*time.Second),
		pokedex:         map[string]pokeapi.Pokemon{},
	}
	startRepl(&cfg)
}
