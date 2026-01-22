// Package pokeapi contains components interacting with pokeapi
package pokeapi

import (
	"github.com/ds-an/pokedex/internal/pokecache"
	"net/http"
	"time"
)

type Client struct {
	httpClient *http.Client
	cache      *pokecache.Cache
}

func NewClient() Client {
	return Client{
		httpClient: &http.Client{
			Timeout: time.Second * 5,
		},
		cache: pokecache.NewCache(time.Second * 5),
	}
}
