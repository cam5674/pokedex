package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func (c *Client) GetPokemon(pokemon string) (Pokemon, error) {
	var p Pokemon
	url := "https://pokeapi.co/api/v2/pokemon/" + pokemon

	val, ok := c.cache.Get(url)
	if ok {
		err := json.Unmarshal(val, &p)
		if err != nil {
			return Pokemon{}, err
		}
		return p, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return Pokemon{}, err
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return Pokemon{}, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return Pokemon{}, fmt.Errorf("unexpected status: %s", res.Status)
	}
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return Pokemon{}, err
	}

	err = json.Unmarshal(data, &p)
	if err != nil {
		return Pokemon{}, err
	}

	// cache results
	c.cache.Add(url, data)
	return p, nil

}
