package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"

	"github.com/TheAntiFish/pokedexcli/internal"
)

type Config struct {
	Next string
	Previous string
}

type cliCommand struct {
	name        string
	description string
	callback    func(*Config, ...string) error
}

var commands map[string]cliCommand
var ConfigData Config

var caughtPokemon map[string]internal.Pokemon

func init() {
	commands = map[string]cliCommand{
		"exit": {name: "exit", description: "Exit the Pokedex", callback: commandExit},
		"help": {name: "help", description: "Displays a help message", callback: commandHelp},
		"map":  {name: "map", description: "Displays a list of location areas", callback: commandMap},
		"mapb":  {name: "mapb", description: "Displays a list of location areas backwards", callback: commandMapB},
		"explore":  {name: "explore", description: "Displays a list of pokemon encounters in a location area", callback: commandExplore},
		"catch":  {name: "catch", description: "Attempt to catch a pokemon", callback: commandCatch},
		"inspect":  {name: "inspect", description: "Inspect a pokemon you have already caught", callback: commandInspect},
		"pokedex":  {name: "pokedex", description: "Displays a list of pokemon you have caught", callback: commandPokedex},
	}

	caughtPokemon = make(map[string]internal.Pokemon)

	ConfigData = Config{
		Next: "https://pokeapi.co/api/v2/location-area",
		Previous: "",
	}
}

func main(){
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		cleanString := cleanInput(scanner.Text())

		value, ok := commands[cleanString[0]]
		if ok {
			err := value.callback(&ConfigData, cleanString[1:]...)
			if err != nil {
				fmt.Printf("Error executing command: %s\n", err)
			}
		} else {
			fmt.Printf("Unknown command: %s\n", cleanString[0])
		}
	}
}

func commandExit(cfg *Config, args ...string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *Config, args ...string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	for _, cmd := range commands {
		fmt.Printf("	%s: %s\n", cmd.name, cmd.description)
	}
	return nil
}

func commandMap(cfg *Config, args ...string) error {
	data, err := internal.GetMapData(cfg.Next)
	if err != nil {
		return err
	}
	for _, area := range data.Results {
		fmt.Println(area.Name)
	}

	cfg.Next = data.Next
	cfg.Previous = data.Previous

	return nil
}

func commandMapB(cfg *Config, args ...string) error {
	if(cfg.Previous == "") {
		fmt.Println("You're on the first page.")
		return nil
	}

	data, err := internal.GetMapData(cfg.Previous)
	if err != nil {
		return err
	}
	for i := len(data.Results) - 1; i >= 0; i-- {
		fmt.Println(data.Results[i].Name)
	}

	cfg.Next = data.Next
	cfg.Previous = data.Previous

	return nil
}

func commandExplore(cfg *Config, args ...string) error {
	if len(args) != 1 {
		fmt.Println("Please provide only the name of a location area.")
		return nil
	}

	data, err := internal.GetExploreData("https://pokeapi.co/api/v2/location-area/" + args[0])
	if err != nil {
		return err
	}
	for _, encounter := range data.PokemonEncounters {
		fmt.Printf(" - %s\n", encounter.Pokemon.Name)
	}

	return nil
}

func commandCatch(cfg *Config, args ...string) error {
	if len(args) != 1 {
		fmt.Println("Please provide only the name of a pokemon to catch.")
		return nil
	}
	
	poke, err := internal.GetPokemonData("https://pokeapi.co/api/v2/pokemon/" + args[0])
	if err != nil {
		return err
	}

	fmt.Println("Throwing a Pokeball at " + poke.Name + "...")

	if rand.Intn(1000) < poke.BaseExperience {
		fmt.Printf("%s escaped!\n", poke.Name)
		return nil
	}

	caughtPokemon[args[0]] = poke
	fmt.Printf("%s was caught!\n", poke.Name)
	return nil
}

func commandInspect(cfg *Config, args ...string) error {
	if len(args) != 1 {
		fmt.Println("Please provide only the name of a pokemon to inspect.")
		return nil
	}

	poke, ok := caughtPokemon[args[0]]
	if !ok {
		fmt.Printf("You haven't caught %s yet!\n", args[0])
		return nil
	}

	fmt.Printf("Name: %s\n", poke.Name)
	fmt.Printf("Height: %d\n", poke.Height)
	fmt.Printf("Weight: %d\n", poke.Weight)

	fmt.Printf("Stats:\n")
	for _, stat := range poke.Stats {
		fmt.Printf(" - %s: %d\n", stat.Stat.Name, stat.BaseStat)
	}

	fmt.Printf("Types:\n")
	for _, typ := range poke.Types {
		fmt.Printf(" - %s\n", typ.Type.Name)
	}

	fmt.Printf("Abilities:\n")
	for _, ability := range poke.Abilities {
		fmt.Printf(" - %s\n", ability.Ability.Name)
	}

	return nil
}

func commandPokedex(cfg *Config, args ...string) error {
	if len(caughtPokemon) == 0 {
		fmt.Println("You haven't caught any pokemon yet!")
		return nil
	}

	fmt.Println("Your Pokedex:")
	for name := range caughtPokemon {
		fmt.Printf(" - %s\n", name)
	}

	return nil
}