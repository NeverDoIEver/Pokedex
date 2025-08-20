package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// Structs for species list
type SpeciesList struct {
	Results []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

// Structs for species details
type NameEntry struct {
	Name     string `json:"name"`
	Language struct {
		Name string `json:"name"`
	} `json:"language"`
}

type PokemonSpecies struct {
	Names []NameEntry `json:"names"`
}

// Struct for Pokémon detailed info
type PokemonDetails struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Height int    `json:"height"`
	Weight int    `json:"weight"`
}

func main() {
	germanName := "Bisasam"

	// Step 1: Get all Pokémon species
	resp, err := http.Get("https://pokeapi.co/api/v2/pokemon-species?limit=2000")
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var speciesList SpeciesList
	json.Unmarshal(body, &speciesList)

	var englishName string
	found := false

	// Step 2: Search for the German name
	for _, species := range speciesList.Results {
		speciesResp, err := http.Get(species.URL)
		if err != nil {
			panic(err)
		}
		defer speciesResp.Body.Close()

		speciesBody, _ := io.ReadAll(speciesResp.Body)
		var speciesData PokemonSpecies
		json.Unmarshal(speciesBody, &speciesData)

		for _, entry := range speciesData.Names {
			if entry.Language.Name == "de" && strings.EqualFold(entry.Name, germanName) {
				englishName = species.Name
				found = true
				break
			}
		}
		if found {
			break
		}
	}

	if !found {
		fmt.Println("Pokémon not found for German name:", germanName)
		return
	}

	// Step 3: Fetch Pokémon details using English name
	pokemonResp, err := http.Get("https://pokeapi.co/api/v2/pokemon/" + englishName)
	if err != nil {
		panic(err)
	}
	defer pokemonResp.Body.Close()

	pokemonBody, _ := io.ReadAll(pokemonResp.Body)
	var details PokemonDetails
	json.Unmarshal(pokemonBody, &details)

	// Step 4: Display info
	fmt.Printf("Pokémon Info for %s (English: %s)\n", germanName, englishName)
	fmt.Printf("ID: %d\n", details.ID)
	fmt.Printf("Height: %d decimetres\n", details.Height)
	fmt.Printf("Weight: %d hectograms\n", details.Weight)
}
