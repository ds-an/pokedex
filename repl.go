package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type cliCommand struct {
	name        string
	description string
	callback    func() error
}

func cleanInput(text string) []string {
	return strings.Fields(text)
}

func commandExit() error {
	fmt.Printf("Closing the Pokedex... Goodbye!\n")
	os.Exit(0)
	return nil
}

func commandHelp() error {
	commands := getCommands()
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:\n")
	for _, command := range commands {
	fmt.Printf("%s: %s\n", command.name, command.description)
	}
	return nil
}

func getCommands() map[string]cliCommand {
	commands := map[string]cliCommand{ "exit": {
					name:        "exit",
					description: "Exit the Pokedex",
					callback:    commandExit,
			},
			"help": {
								name:        "help",
								description: "Displays a help message",
								callback:    commandHelp,
						},
	}
	return commands
}

func simpleRepl() {
	commands := getCommands()
	scanner := bufio.NewScanner(os.Stdin)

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
				err := command.callback()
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
