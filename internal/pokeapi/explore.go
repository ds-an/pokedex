package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
)

func (c Client) Explore(locationAreaName string) (pokemonNames []string, err error) {
	baseURL := "https://pokeapi.co/api/v2/location-area/"
	var namesList []string
	location := Location{}
	data, ok := c.cache.Get(locationAreaName)
	if ok {
		fmt.Println("-------Using cached data-------")
		err = json.Unmarshal(data, &location)
		if err != nil {
			return nil, err
		}
		for _, e := range location.PokemonEncounters {
			namesList = append(namesList, e.Pokemon.Name)
		}
		return namesList, nil
	}
	resp, err := c.httpClient.Get(baseURL + locationAreaName)
	if err != nil {
		return nil, err
	}
	data, err = io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	c.cache.Add(locationAreaName, data)
	err = json.Unmarshal(data, &location)
	if err != nil {
		return nil, err
	}
	for _, e := range location.PokemonEncounters {
		namesList = append(namesList, e.Pokemon.Name)
	}
	return namesList, nil
}
