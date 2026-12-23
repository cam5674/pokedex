package pokeapi

import (
	"fmt"
	"testing"
	"time"
)

func TestGetLocationAreas(t *testing.T) {
	client := NewClient(5*time.Second, 5*time.Minute)
	areas, err := client.GetLocationAreas("https://pokeapi.co/api/v2/location-area/")
	fmt.Println(areas.Next)
	fmt.Println(areas.Results)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if areas.Count == 0 {
		t.Errorf("expected some locations")
	}
}

func TestGetLocationArea(t *testing.T) {
	client := NewClient(5*time.Second, 5*time.Minute)
	area, err := client.GetLocationArea("pastoria-city-area")
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	for _, pokemonStruct := range area.PokemonEncounters {
		fmt.Printf("pokemon: %s", pokemonStruct.Pokemon.Name)
	}

	if len(area.PokemonEncounters) == 0 {
		t.Errorf("expected pokemon to appear :()")
	}
}

func TestGetLocationAreaWrongURL(t *testing.T) {
	client := NewClient(5*time.Second, 5*time.Minute)
	_, err := client.GetLocationArea("passtoria-city-area/")
	if err == nil {
		t.Fatal("expected an error for a misspelled city, got nil")
	}
	fmt.Printf("Status: %v", err)
}
