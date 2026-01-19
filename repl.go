package main

import (
	"bufio"
	"fmt"
	"github.com/ds-an/pokedex/internal/pokeapi"
	"os"
	"strings"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*config) error
}

type config struct {
	pokeapiClient       pokeapi.Client
	nextLocationURL     *string
	previousLocationURL *string
}

func cleanInput(text string) []string {
	return strings.Fields(text)
}

func commandExit(cfg *config) error {
	fmt.Printf("Closing the Pokedex... Goodbye!\n")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *config) error {
	commands := getCommands()
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()
	for _, command := range commands {
		fmt.Printf("%s: %s\n", command.name, command.description)
	}
	return nil
}

func commandMap(cfg *config) error {
	if cfg.nextLocationURL == nil {
		fmt.Println("you're on the last page")
		return nil
	}
	names, next, prev, _ :=
		cfg.pokeapiClient.GetLocationAreasPage(*cfg.nextLocationURL)
	for _, name := range names {
		fmt.Println(name)
	}
	cfg.nextLocationURL = next
	cfg.previousLocationURL = prev
	return nil
}

func commandMapb(cfg *config) error {
	if cfg.previousLocationURL == nil {
		fmt.Println("you're on the first page")
		return nil
	}
	names, next, prev, _ :=
		cfg.pokeapiClient.GetLocationAreasPage(*cfg.previousLocationURL)
	for _, name := range names {
		fmt.Println(name)
	}
	cfg.nextLocationURL = next
	cfg.previousLocationURL = prev
	return nil
}

func getCommands() map[string]cliCommand {
	commands := map[string]cliCommand{"exit": {
		name:        "exit",
		description: "Exit the Pokedex",
		callback:    commandExit,
	},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Displays the next 20 location areas",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Displays the previous 20 location areas",
			callback:    commandMapb,
		},
	}
	return commands
}

func simpleRepl() {
	commands := getCommands()
	scanner := bufio.NewScanner(os.Stdin)
	baseURL := "https://pokeapi.co/api/v2/location-area/"
	cfg := config{
		pokeapiClient: pokeapi.NewClient(),
		nextLocationURL: &baseURL,
	}

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := scanner.Text()
		cleanLine := cleanInput(input)
		firstWord := strings.ToLower(cleanLine[0])
		commandUnknown := true
		for s, command := range commands {
			if s == firstWord {
				commandUnknown = false
				err := command.callback(&cfg)
				if err != nil {
					fmt.Println(err)
				}
			}
		}
		if commandUnknown {
			fmt.Println("Unknown command")
		}
	}
}
