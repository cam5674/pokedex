package pokeapi

func (c *Client) GetLocationArea(city string) (LocationArea, error) {
	url := "https://pokeapi.co/api/v2/location-area/" + city
	return fetch[LocationArea](c, url)
}
