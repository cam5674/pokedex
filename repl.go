package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/cam5674/pokedexcli/internal/pokeapi"
)

type config struct {
	commandRegistry map[string]cliCommand
	next            *string
	previous        *string
	pokeapiClient   pokeapi.Client
	pokedex         map[string]pokeapi.Pokemon
}
type cliCommand struct {
	name        string
	description string
	callback    func(cfg *config, args ...string) error
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "information about commands",
			callback:    help,
		},
		"map": {
			name:        "map",
			description: "prints out twenty locations to stdout",
			callback:    command_map,
		},
		"mapb": {
			name:        "mapb",
			description: "prints out the previous twenty locations to stdout",
			callback:    command_mapb,
		},
		"explore": {
			name:        "explore",
			description: "takes the name of a location area and displays the pokemon found in that area",
			callback:    command_explore,
		},
		"catch": {
			name:        "catch",
			description: "takes the name of a Pokemon as an argument and attempts to catch the Pokemon",
			callback:    command_catch,
		},
		"inspect": {
			name:        "inspect",
			description: "takes the name of a pokemon and prints the name, height, weight, stats, and type(s) of the Pokemon",
			callback:    command_inspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "takes no arguments but prints a list of all the names of the Pokemon the user has caught",
			callback:    command_pokedex,
		},
	}
}

func cleanInput(text string) []string {

	stripped := strings.Fields(strings.ToLower(text))

	return stripped
}

func startRepl(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print(yellow+"Pokedex > ", reset)

		if !scanner.Scan() {
			break
		}

		strippedResponse := cleanInput(scanner.Text())

		if len(strippedResponse) == 0 {
			continue
		}

		commandName := strippedResponse[0]
		command, exists := cfg.commandRegistry[commandName]
		if !exists {
			fmt.Println("Unknown command")
			continue
		}

		if err := command.callback(cfg, strippedResponse[1:]...); err != nil {
			fmt.Println(err)
		}

	}
	if err := scanner.Err(); err != nil {
		fmt.Printf("Invalid input: %s", err)
	}
}
