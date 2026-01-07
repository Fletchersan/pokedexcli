// commands/commands.go

package commands

import (
	"time"

	"github.com/Fletchersan/pokedexcli/commands/internal/pokeapi"
	"github.com/Fletchersan/pokedexcli/commands/internal/pokecache"
)

type CliCommand struct {
	Name        string
	Description string
	Callback    func(*Config) error
}

type Config struct {
	Next        *string
	Previous    *string
	Cache       *pokecache.Cache
	CommandArgs []string
	Pokedex     map[string]pokeapi.Pokemon
}

func GenerateBlankConfig() Config {
	return Config{
		Previous:    nil,
		Next:        nil,
		Cache:       pokecache.NewCache(10 * time.Minute),
		CommandArgs: nil,
		Pokedex:     make(map[string]pokeapi.Pokemon),
	}
}

var Commands map[string]CliCommand

func init() {
	Commands = map[string]CliCommand{
		"help": {
			Name:        "help",
			Description: "Displays a help message",
			Callback:    commandHelp,
		},
		"exit": {
			Name:        "exit",
			Description: "Exit the Pokedex",
			Callback:    commandExit,
		},
		"map": {
			Name:        "map",
			Description: "Get names of 20 locations in the pokemon world",
			Callback:    commandMap,
		},
		"mapb": {
			Name:        "mapb",
			Description: "Get names last of 20 locations in the pokemon world",
			Callback:    commandMapb,
		},
		"explore": {
			Name:        "explore",
			Description: "Given a location, find all pokemon there",
			Callback:    commandExplore,
		},
		"catch": {
			Name:        "catch",
			Description: "Catch pokemon, example: catch pikachu",
			Callback:    commandCatch,
		},
		"inspect": {
			Name:        "inspect",
			Description: "Inspect caught pokemon, example: catch pikachu",
			Callback:    commandInspect,
		},
		"pokedex": {
			Name:        "pokedex",
			Description: "View your caught pokemon",
			Callback:    commandPokedex,
		},
	}
}
