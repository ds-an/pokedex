package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/ds-an/pokedex/internal/pokeapi"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*config, string) error
}

type config struct {
	pokeapiClient       pokeapi.Client
	nextLocationURL     *string
	previousLocationURL *string
	pokedex             map[string]pokeapi.Pokemon
}

func cleanInput(text string) []string {
	return strings.Fields(text)
}

func commandExit(cfg *config, arg string) error {
	fmt.Printf("Closing the Pokedex... Goodbye!\n")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *config, arg string) error {
	commands := getCommands()
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()
	for _, command := range commands {
		fmt.Printf("%s: %s\n", command.name, command.description)
	}
	return nil
}

func commandMap(cfg *config, arg string) error {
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

func commandMapb(cfg *config, arg string) error {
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

func commandExplore(cfg *config, arg string) error {
	pokemonNames, err :=
		cfg.pokeapiClient.Explore(arg)
	if err != nil {
		return err
	}
	fmt.Printf("Exploring %s...\n", arg)
	fmt.Println("Found pokemon:")
	for _, name := range pokemonNames {
		fmt.Println(name)
	}
	return nil
}

func commandCatch(cfg *config, arg string) error {
	pokemonInfo, err :=
		cfg.pokeapiClient.GetPokemonInfo(arg)
	if err != nil {
		fmt.Println("no such pokemon exists")
		return err
	}
	if _, ok := cfg.pokedex[arg]; ok {
		fmt.Printf("%s was already caught\n", arg)
		return nil
	}
	fmt.Printf("Throwing a Pokeball at %s...\n", arg)
	caught := catchPokemon(pokemonInfo,
		cfg.pokedex)
	if caught {
		fmt.Printf("%s was caught\n", arg)
		fmt.Println("You may now inspect it with the inspect command.")
	}
	if !caught {
		fmt.Printf("%s escaped\n", arg)
	}
	return nil
}

func commandInspect(cfg *config, arg string) error {
	pokemonInfo, ok := cfg.pokedex[arg]
	if !ok {
		fmt.Println("you have not caught that pokemon")
		return nil
	}
	fmt.Printf("Name: %s\nHeight: %d\n", pokemonInfo.Name, pokemonInfo.Height)
	return nil
}

func commandDisplayPokedex(cfg *config, arg string) error {
	fmt.Println("Your Pokedex:")
	for pokemonName := range cfg.pokedex {
		fmt.Printf(" - %s\n", pokemonName)
	}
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
		"explore": {
			name:        "explore",
			description: "Displays all pokemon in a specified location area",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Tries to catch a specified pokemon",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Displays info on a specified pokemon, if it is already caught",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "Displays your full Pokedex",
			callback:    commandDisplayPokedex,
		},
	}
	return commands
}

func simpleRepl() {
	commands := getCommands()
	scanner := bufio.NewScanner(os.Stdin)
	baseLocationURL := "https://pokeapi.co/api/v2/location-area/"
	cfg := config{
		pokeapiClient:   pokeapi.NewClient(),
		nextLocationURL: &baseLocationURL,
		pokedex:         map[string]pokeapi.Pokemon{},
	}

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := scanner.Text()
		cleanLine := cleanInput(input)
		firstWord := strings.ToLower(cleanLine[0])
		var arg string
		if len(cleanLine) > 1 {
			arg = strings.ToLower(cleanLine[1])
		}
		command, ok := commands[firstWord]
		if ok {
			err := command.callback(&cfg, arg)
			if err != nil {
				fmt.Println(err)
			}
		}
		if !ok {
			fmt.Println("Unknown command")
		}
	}
}
