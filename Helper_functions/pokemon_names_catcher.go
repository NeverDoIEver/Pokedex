package Helper_functions

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

// Struct for species list
type SpeciesList struct {
	Results []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

// Struct for localized names
type NameEntry struct {
	Name     string `json:"name"`
	Language struct {
		Name string `json:"name"`
	} `json:"language"`
}

type PokemonSpecies struct {
	Names []NameEntry `json:"names"`
}

func fetchPokemonMapping() (map[string]string, error) {
	fmt.Println("Fetching Pokémon name mappings from PokeAPI...")

	resp, err := http.Get("https://pokeapi.co/api/v2/pokemon-species?limit=2000")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var speciesList SpeciesList
	json.Unmarshal(body, &speciesList)

	germanToEnglish := make(map[string]string)

	for _, species := range speciesList.Results {
		speciesResp, err := http.Get(species.URL)
		if err != nil {
			return nil, err
		}
		defer speciesResp.Body.Close()

		speciesBody, _ := io.ReadAll(speciesResp.Body)
		var speciesData PokemonSpecies
		json.Unmarshal(speciesBody, &speciesData)

		for _, entry := range speciesData.Names {
			if entry.Language.Name == "de" {
				germanToEnglish[strings.ToLower(entry.Name)] = species.Name
				break
			}
		}
	}

	return germanToEnglish, nil
}

func saveMappingToFile(mapping map[string]string, filename string) error {
	data, err := json.MarshalIndent(mapping, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0644)
}

func loadMappingFromFile(filename string) (map[string]string, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	var mapping map[string]string
	err = json.Unmarshal(data, &mapping)
	return mapping, err
}

func main() {
	const filename = "pokemon_names.json"

	var mapping map[string]string
	var err error

	// Check if file already exists
	if _, err = os.Stat(filename); os.IsNotExist(err) {
		// File does not exist → fetch from API
		mapping, err = fetchPokemonMapping()
		if err != nil {
			panic(err)
		}
		if err := saveMappingToFile(mapping, filename); err != nil {
			panic(err)
		}
		fmt.Println("Mapping saved to", filename)
	} else {
		// Load from file
		mapping, err = loadMappingFromFile(filename)
		if err != nil {
			panic(err)
		}
		fmt.Println("Mapping loaded from", filename)
	}

	// Search example
	var germanName string
	fmt.Print("Enter German Pokémon name: ")
	fmt.Scanln(&germanName)

	englishName, found := mapping[strings.ToLower(germanName)]
	if found {
		fmt.Println("English name:", englishName)
	} else {
		fmt.Println("Pokémon not found")
	}
}
