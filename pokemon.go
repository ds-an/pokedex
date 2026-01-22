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
