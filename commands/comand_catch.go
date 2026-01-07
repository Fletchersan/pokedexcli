package commands

import (
	"fmt"
	"math/rand/v2"
	"strings"

	"github.com/Fletchersan/pokedexcli/commands/internal/pokeapi"
)

func commandCatch(c *Config) error {
	var pokemonName string
	if len(c.CommandArgs) >= 1 {
		pokemonName = c.CommandArgs[0]
	} else {
		return fmt.Errorf("Need to provide pokemon name to catch it")
	}
	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonName)
	pokemon, err := pokeapi.GetPokemon(pokemonName, c.Cache)
	if err != nil {
		return err
	}

	catchChance := rand.Int64N(pokemon.BaseExperience)
	threshold := max(pokemon.BaseExperience/10, 10)
	pokemonCaught := catchChance < threshold

	if pokemonCaught {
		fmt.Printf("%s escaped!\n", pokemonName)
	} else {
		if _, ok := c.Pokedex[strings.ToLower(pokemon.Name)]; ok {
			fmt.Printf("%s was already present in pokedex\n", pokemonName)
		} else {
			fmt.Printf("%s was caught!\n", pokemonName)
			c.Pokedex[pokemon.Name] = pokemon
		}
	}
	return nil
}
