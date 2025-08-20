package main

import (
	"Pokedex/Helper_functions"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func PrettyPrint(i interface{}) string {
	s, _ := json.MarshalIndent(i, "", "\t")
	return string(s)
}

func main() {

	pokemonNameDE := "Glurak"
	pokemonNameEN := Helper_functions.Matcher(pokemonNameDE)
	print(pokemonNameEN)
	resp, err := http.Get("https://pokeapi.co/api/v2/pokemon/?offset=20&limit=1302")
	if err != nil {
		panic(err)
	}

	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body) // response body is []byte
	fmt.Println(string(body))          // convert to string before print

	type PokemonNames struct {
		Count    int    `json:"count"`
		Next     any    `json:"next"`
		Previous string `json:"previous"`
		Results  []struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"results"`
	}

	var result PokemonNames
	if err := json.Unmarshal(body, &result); err != nil { // Parse []byte to go struct pointer
		fmt.Println("Can not unmarshal JSON")
	}
	fmt.Println(PrettyPrint(result))
	for _, rec := range result.Results {

		fmt.Println(rec.URL)

	}
}
