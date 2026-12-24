package pokeapi

func (c *Client) GetPokemon(pokemon string) (Pokemon, error) {
	url := "https://pokeapi.co/api/v2/pokemon/" + pokemon
	return fetch[Pokemon](c, url)
}
