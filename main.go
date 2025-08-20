package main

import (
	"Pokedex/Helper_functions"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type ApiResponse struct {
	// Define the structure based on the JSON you expect
	Name  string `json:"name"`
	Value int    `json:"value"`
}

func main() {
	pokemonName := "Glurak"
	Helper_functions.Matcher(pokemonName)
	resp, err := http.Get("https://pokeapi.co/api/v2/pokemon-species/")
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	// Read the response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		panic(err)
	}

	// Option 1: Unmarshal into a struct
	var data ApiResponse
	if err := json.Unmarshal(body, &data); err != nil {
		panic(err)
	}
	fmt.Printf("Struct: %+v\n", data)

	// Option 2: Unmarshal into a map for dynamic data
	var dynamic map[string]interface{}
	if err := json.Unmarshal(body, &dynamic); err != nil {
		panic(err)
	}
	fmt.Printf("Map: %+v\n", dynamic)
}
