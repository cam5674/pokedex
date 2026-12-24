package pokeapi

func (c *Client) GetLocationAreas(url string) (Locations, error) {
	return fetch[Locations](c, url)
}
