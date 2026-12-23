package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func (c *Client) GetLocationArea(city string) (LocationArea, error) {
	var la LocationArea
	url := "https://pokeapi.co/api/v2/location-area/" + city

	val, ok := c.cache.Get(url)
	if ok {
		err := json.Unmarshal(val, &la)
		if err != nil {
			return LocationArea{}, err
		}
		return la, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return LocationArea{}, err
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return LocationArea{}, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return LocationArea{}, fmt.Errorf("unexpected status: %s", res.Status)
	}
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return LocationArea{}, err
	}

	err = json.Unmarshal(data, &la)
	if err != nil {
		return LocationArea{}, err
	}

	// cache results
	c.cache.Add(url, data)
	return la, nil

}
