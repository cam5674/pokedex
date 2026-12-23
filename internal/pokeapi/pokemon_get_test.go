package pokeapi

import (
	"fmt"
	"testing"
	"time"
)

func TestGetPokemon(t *testing.T) {
	client := NewClient(5*time.Second, 5*time.Minute)
	pokemonStruct, err := client.GetPokemon("Mewtwo")
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	fmt.Printf("Name: %s, Experience: %d", pokemonStruct.Name, pokemonStruct.BaseExperience)
	if pokemonStruct.ID <= 0 {
		t.Errorf("expected pokemon to appear :()")
	}
}
