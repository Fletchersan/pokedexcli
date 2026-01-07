package commands

import (
	"fmt"
)

func commandPokedex(c *Config) error {
	if len(c.Pokedex) == 0 {
		fmt.Println("No pokemon caught :(, go catch some pokemon!")
		return nil
	}
	fmt.Println("Your Pokedex")
	for _, pokemon := range c.Pokedex {
		fmt.Printf(" - %s\n", pokemon.Name)
	}
	return nil
}
