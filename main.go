package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"os"
	"time"

	"github.com/rnemeth90/pokedex/command"
	"github.com/rnemeth90/pokedex/internal/pokecache"
	"github.com/rnemeth90/pokedex/repl"
)

type LocationAreaResponse struct {
	Results []LocationArea `json:"results"`
}

type LocationArea struct {
	Name              string             `json:"name"`
	URL               string             `json:"url"`
	PokemonEncounters []PokemonEncounter `json:"pokemon_encounters"`
}

type PokemonEncounter struct {
	Pokemon        Pokemon                  `json:"pokemon"`
	VersionDetails []VersionEncounterDetail `json:"version_details"`
}

type Pokemon struct {
	Name           string        `json:"name"`
	ID             int           `json:"id"`
	BaseExperience int           `json:"base_experience"`
	Height         int           `json:"height"`
	Weight         int           `json:"weight"`
	Stats          []PokemonStat `json:"stats"`
	Types          []PokemonType
}

type PokemonStat struct {
	Effort   int  `json:"effort"`
	BaseStat int  `json:"base_stat"`
	Stat     Stat `json:"stat"`
}

type PokemonType struct {
	Slot int  `json:"slot"`
	Type Type `json:"type"`
}

type Type struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type Stat struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type VersionEncounterDetail struct {
	MaxChance        int         `json:"max_chance"`
	EncounterDetails []Encounter `json:"encounter_details"`
}

type Encounter struct {
	MinLevel int             `json:"min_level"`
	MaxLevel int             `json:"max_level"`
	Change   int             `json:"chance"`
	Method   EncounterMethod `json:"method"`
}

type EncounterMethod struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Names []Name `json:"names"`
}

type Name struct {
	Name string `json:"name"`
}

var (
	offset  = 0
	cache   = pokecache.NewCache(5 * time.Minute)
	pokedex = make(map[string]Pokemon)
)

// return all pokemon names in pokedex
func commandPokedex(args ...string) error {
	fmt.Println("Your Pokemon:")
	for name := range pokedex {
		fmt.Println("-", name)
	}
	return nil
}

func commandMap(args ...string) error {
	var data LocationAreaResponse
	limit := 20
	fullURL := fmt.Sprintf(
		"https://pokeapi.co/api/v2/location-area/?limit=%d&offset=%d",
		limit,
		offset,
	)

	// Check cache first
	cacheData, found := cache.Get(fullURL)
	if found {
		var data LocationAreaResponse

		if err := json.Unmarshal(cacheData, &data); err != nil {
			return err
		}

		for _, location := range data.Results {
			fmt.Println(location.Name)
		}

		offset += limit
		return nil
	}

	resp, err := http.Get(fullURL)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to fetch data: status code %d", resp.StatusCode)
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	if err := json.Unmarshal(bodyBytes, &data); err != nil {
		return err
	}

	// Save to cache
	cache.Add(fullURL, bodyBytes)

	for _, location := range data.Results {
		fmt.Println(location.Name)
	}

	offset += limit
	return nil
}

func commandInspect(args ...string) error {
	pokemonName := args[0]

	p, exists := pokedex[pokemonName]
	if !exists {
		fmt.Println("you have not caught that pokemon")
		return nil
	}

	fmt.Printf("Name: %s\n", p.Name)
	fmt.Printf("Height: %d\n", p.Height)
	fmt.Printf("Weight: %d\n", p.Weight)
	fmt.Println("Stats:")
	for _, stat := range p.Stats {
		fmt.Println("-", stat.BaseStat)
	}

	fmt.Println("Types:")
	for _, t := range p.Types {
		fmt.Println("-", t.Type.Name)
	}
	return nil
}

func commandExplore(args ...string) error {
	if len(args) == 0 {
		return fmt.Errorf("explore: please provide a location name")
	}

	locationName := args[0]
	fullURL := fmt.Sprintf(
		"https://pokeapi.co/api/v2/location-area/%s",
		locationName,
	)

	var data LocationArea
	// Check cache first
	cacheData, found := cache.Get(fullURL)
	if found {
		if err := json.Unmarshal(cacheData, &data); err != nil {
			return err
		}

		fmt.Printf("Exploring %s...\n", locationName)
		for _, encounter := range data.PokemonEncounters {
			fmt.Printf(" - %s\n", encounter.Pokemon.Name)
		}
		return nil
	}

	resp, err := http.Get(fullURL)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to fetch data: status code %d", resp.StatusCode)
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	if err := json.Unmarshal(bodyBytes, &data); err != nil {
		return err
	}

	// Save to cache
	cache.Add(fullURL, bodyBytes)

	fmt.Printf("Exploring %s...\n", locationName)
	for _, encounter := range data.PokemonEncounters {
		fmt.Printf(" - %s\n", encounter.Pokemon.Name)
	}

	return nil
}

func commandCatch(args ...string) error {
	pokemonName := args[0]
	fullURL := fmt.Sprintf("https://pokeapi.co/api/v2/pokemon/%s", pokemonName)
	var pokemon Pokemon
	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonName)

	chance := rand.IntN(100) + 1 // Random chance between 1 and 100

	resp, err := http.Get(fullURL)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to fetch data: status code %d", resp.StatusCode)
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	if err := json.Unmarshal(bodyBytes, &pokemon); err != nil {
		return err
	}

	/*
		you can use the pokemon's "base experience" to determine the chance of catching it.
		The higher the base experience, the harder it should be to catch.
	*/
	if chance > pokemon.BaseExperience {
		fmt.Printf("Caught %s! (ID: %d)\n", pokemon.Name, pokemon.ID)
		pokedex[pokemon.Name] = pokemon
	} else {
		fmt.Printf("%s broke free!\n", pokemon.Name)
	}

	return nil
}

func commandExit(args ...string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(args ...string) error {
	fmt.Print("Welcome to the Pokedex!\n")
	fmt.Print("Usage:\n\n")
	fmt.Print("help: Displays a help message\n")
	fmt.Print("exit: Exit the Pokedex\n")
	fmt.Print("map: Show a map of locations from the Pokedex\n")
	fmt.Print("explore <location>: Explore a specific location area\n")
	return nil
}

func main() {
	commands := map[string]command.Command{
		"exit": {
			Name:        "exit",
			Description: "Exit the Pokedex",
			Callback:    commandExit,
		},
		"help": {
			Name:        "help",
			Description: "Show available commands",
			Callback:    commandHelp,
		},
		"map": {
			Name:        "map",
			Description: "Show a map of locations from the Pokedex",
			Callback:    commandMap,
		},
		"explore": {
			Name:        "explore",
			Description: "Explore a specific location area",
			Callback:    commandExplore,
		},
		"catch": {
			Name:        "catch",
			Description: "Catch a Pokémon by name",
			Callback:    commandCatch,
		},
		"inspect": {
			Name:        "inspect",
			Description: "Inspect a pokemon that you have in your pokedex",
			Callback:    commandInspect,
		},
		"pokedex": {
			Name:        "pokedex",
			Description: "List all caught Pokémon",
			Callback:    commandPokedex,
		},
	}

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		if !scanner.Scan() {
			continue
		}

		input := scanner.Text()
		tokens := repl.CleanInput(input)

		if len(tokens) == 0 {
			continue
		}

		commandName := tokens[0]
		commandArgs := tokens[1:]

		if cmd, exists := commands[commandName]; exists {
			if err := cmd.Callback(commandArgs...); err != nil {
				fmt.Printf("Error: %v\n", err)
			}
		} else {
			fmt.Printf("Unknown command: %s\n", commandName)
			fmt.Println("Use 'help' to see available commands.")
		}
	}
}
