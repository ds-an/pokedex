// Package pokeapi contains components interacting with pokeapi
package pokeapi

import (
	// "io"
	// "log"
	"net/http"
	"time"
)

type Client struct {
	httpClient *http.Client
}

func NewClient() Client {
	return Client{
		httpClient: &http.Client{
			Timeout: time.Second * 5,
		},
	}
}
