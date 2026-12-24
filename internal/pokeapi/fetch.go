package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func fetch[T any](c *Client, url string) (T, error) {

	var out T

	val, ok := c.cache.Get(url)
	if ok {
		err := json.Unmarshal(val, &out)
		if err != nil {
			return out, err
		}
		var zero T
		return zero, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return out, err
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return out, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return out, fmt.Errorf("unexpected status: %s", res.Status)
	}
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return out, err
	}

	err = json.Unmarshal(data, &out)
	if err != nil {
		var zero T
		return zero, err
	}

	// cache results
	c.cache.Add(url, data)
	return out, nil

}
