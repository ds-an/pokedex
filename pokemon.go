package main

import (
	"math/rand"

	"github.com/ds-an/pokedex/internal/pokeapi"
)

func catchPokemon(pokemon pokeapi.Pokemon, pokedex map[string]pokeapi.Pokemon) bool {
	seed := rand.Intn(250)
	if seed >= pokemon.BaseExperience {
		pokedex[pokemon.Name] = pokemon
		return true
	}
	return false
}

// func inspectPokemon(pokemon pokeapi.Pokemon, pokedex map[string]pokeapi.Pokemon) {
// 	pokemonInfo, ok := pokedex[pokemon.Name]
// 	if !ok {
// 		fmt.Println("you have not caught that pokemon")
// 		return
// 	}
// 	fmt.Printf("Name: %s\nHeight: %d\n", pokemonInfo.Name,  pokemonInfo.Height)
// }
