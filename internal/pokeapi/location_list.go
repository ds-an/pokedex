package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
)

func (c Client) GetLocationAreasPage(url string) (names []string, next, prev *string, err error) {
	var namesList []string
	locationList := LocationList{}
	data, ok := c.cache.Get(url)
	if ok {
		fmt.Println("-------Using cached data-------")
		err = json.Unmarshal(data, &locationList)
		if err != nil {
			return nil, nil, nil, err
		}
		for _, r := range locationList.Results {
			namesList = append(namesList, r.Name)
		}
		return namesList, locationList.Next, locationList.Previous, nil
	}
	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, nil, nil, err
	}
	data, err = io.ReadAll(resp.Body)
	if err != nil {
		return nil, nil, nil, err
	}
	c.cache.Add(url, data)
	err = json.Unmarshal(data, &locationList)
	if err != nil {
		return nil, nil, nil, err
	}
	for _, r := range locationList.Results {
		namesList = append(namesList, r.Name)
	}
	return namesList, locationList.Next, locationList.Previous, nil
}
