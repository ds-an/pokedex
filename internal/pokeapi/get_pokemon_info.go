package pokeapi

import (
	"encoding/json"
	"io"
)

func (c Client) GetPokemonInfo(pokemonName string) (pokemonInfo Pokemon, err error) {
	baseURL := "https://pokeapi.co/api/v2/pokemon/"
	pokemonInfo = Pokemon{}
	resp, err := c.httpClient.Get(baseURL + pokemonName)
	if err != nil {
		return Pokemon{}, err
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return Pokemon{}, err
	}
	err = json.Unmarshal(data, &pokemonInfo)
	if err != nil {
		return Pokemon{}, err
	}
	return pokemonInfo, nil
}
