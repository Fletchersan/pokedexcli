package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/Fletchersan/pokedexcli/commands"
)

func startRepl() {
	reader := bufio.NewScanner(os.Stdin)
	var config commands.Config = commands.GenerateBlankConfig()
	for {
		fmt.Print("Pokedex > ")
		reader.Scan()

		words := cleanInput(reader.Text())
		if len(words) == 0 {
			continue
		}

		commandName := words[0]
		var commandArgs []string
		if len(words) > 1 {
			commandArgs = words[1:]
		}
		cmd, exists := commands.Commands[commandName]
		if !exists {
			fmt.Printf("Unknown command: %s\n", commandName)
			continue
		}
		config.CommandArgs = commandArgs
		if err := cmd.Callback(&config); err != nil {
			fmt.Printf("Error executing %s: %v\n", commandName, err)
		}

	}
}

func cleanInput(text string) []string {
	return strings.Fields(
		strings.ToLower(text),
	)
}
