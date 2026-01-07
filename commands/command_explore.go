package commands

import (
	"fmt"

	"github.com/Fletchersan/pokedexcli/commands/internal/pokeapi"
)

func commandExplore(c *Config) error {
	var location *string

	if len(c.CommandArgs) > 0 {
		location = &c.CommandArgs[0]
	} else {
		return fmt.Errorf("Need location to explore!")
	}
	area, err := pokeapi.GetLocation[pokeapi.LocationArea](nil, location, c.Cache)
	if err != nil {
		return err
	}
	for _, encounter := range area.Encounters {
		fmt.Println("- ", encounter.Pokemon.Name)
	}
	return nil
}
