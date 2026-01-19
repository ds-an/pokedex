package pokeapi

import (
	"encoding/json"
	"io"
)

func (c Client) GetLocationAreasPage(url string) (names []string, next, prev *string, err error) {
	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, nil, nil, err
	}
	locationList := LocationList{}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, nil, nil, err
	}
	err = json.Unmarshal(data, &locationList)
	if err != nil {
		return nil, nil, nil, err
	}
	var namesList []string
	for _, r := range locationList.Results {
		namesList = append(namesList, r.Name)
	}
	return namesList, locationList.Next, locationList.Previous, nil
}
