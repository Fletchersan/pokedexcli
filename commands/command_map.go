package commands

import (
	"fmt"

	"github.com/Fletchersan/pokedexcli/commands/internal/pokeapi"
)

func commandMap(c *Config) error {

	location_areas, err := pokeapi.GetLocation[pokeapi.LocationResponse](c.Next, nil, c.Cache)
	if err != nil {
		return fmt.Errorf("Error fetching location data: %v", err)
	}
	for _, location := range location_areas.Results {
		fmt.Println(location.Name)
	}
	c.Next = location_areas.Next
	c.Previous = location_areas.Previous

	return nil
}

func commandMapb(c *Config) error {
	if c.Previous == nil {
		fmt.Println("you're on the first page")
		return nil
	}
	err := commandMap(c)
	if err != nil {
		return err
	}
	return nil
}
