package Helper_functions

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

func Matcher(germanPokemonName string) string {
	pokemon_de_en, err := os.ReadFile("Pokedex/pokemon_names.json")
	if err != nil {
		panic(err)
	}

	var mapping map[string]string
	if err := json.Unmarshal(pokemon_de_en, &mapping); err != nil {
		panic(err)
	}

	englishName, found := mapping[strings.ToLower(germanPokemonName)]
	if found {
		return englishName
	} else {
		fmt.Println("Pokémon not found")
		return ""
	}
}
