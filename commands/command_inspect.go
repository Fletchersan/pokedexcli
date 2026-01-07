package commands

import (
	"fmt"
	"strings"
)

func commandInspect(c *Config) error {
	var pokemonName string
	if len(c.CommandArgs) >= 1 {
		pokemonName = strings.ToLower(c.CommandArgs[0])
	} else {
		fmt.Println("Need to provide pokemon name to inspect it")
		return nil
	}
	if len(c.Pokedex) == 0 {
		fmt.Println("No Pokemon caught")
		return nil
	}
	pokemon, ok := c.Pokedex[pokemonName]
	if !ok {
		fmt.Printf("%s has not been caught by the user", pokemonName)
	}
	fmt.Printf(
		"Name: %s\nHeight:%d\nWeight:%d\nStats:\n",
		pokemon.Name, pokemon.Height, pokemon.Weight,
	)
	for _, stat := range pokemon.Stats {
		fmt.Printf("  -%s: %d\n", stat.Stat.Name, stat.BaseStat)
	}
	return nil
}
