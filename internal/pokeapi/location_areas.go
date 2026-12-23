package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

func (c *Client) GetLocationAreas(url string) (Locations, error) {
	var areas Locations

	val, ok := c.cache.Get(url)
	if ok {
		err := json.Unmarshal(val, &areas)
		if err != nil {
			return Locations{}, err
		}
		return areas, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return Locations{}, err
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return Locations{}, err
	}
	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return Locations{}, err
	}

	err = json.Unmarshal(data, &areas)
	if err != nil {
		return Locations{}, err
	}

	// cache results
	c.cache.Add(url, data)
	return areas, nil

}
