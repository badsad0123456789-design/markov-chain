package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"math/rand"
	"os"
	"strings"
	"time"
)

type State map[string][]string

func buildMarkovChain(words []string, prefixLen int) State {
	chain := make(State)
	if len(words) <= prefixLen {
		return chain
	}

	for i := 0; i < len(words)-prefixLen; i++ {
		prefix := strings.Join(words[i:i+prefixLen], " ")
		suffix := words[i+prefixLen]
		chain[prefix] = append(chain[prefix], suffix)
	}
	return chain
}

func generateText(chain State, starPrefix string, maxWords, prefixLen int) string {
	rand.Seed(time.Now().UnixNano())

	words := strings.Split(starPrefix, " ")
	if len(words) != prefixLen {
		return fmt.Sprintf("Error: prefix length must be %d words", prefixLen)
	}

	result := make([]string, 0, maxWords)
	result = append(result, words...)

	for len(result) < maxWords {
		key := strings.Join(words, " ")
		suffixes, ok := chain[key]
		if !ok || len(suffixes) == 0 {
			break
		}
		next := suffixes[rand.Intn(len(suffixes))]
		result = append(result, next)
		words = append(words[1:], next)
	}
	return strings.Join(result, " ")
}

func parseInput() ([]string, error) {
	info, err := os.Stdin.Stat()
	if err != nil {
		return nil, err
	}

	if info.Mode()&os.ModeCharDevice != 0 {
		return nil, errors.New("Error: no input text")
	}

	reader := bufio.NewReader(os.Stdin)
	data, err := io.ReadAll(reader)
	if err != nil {
		return nil, err
	}

	text := strings.TrimSpace(string(data))
	if text == "" {
		return nil, errors.New("Error: no input text")
	}
	return strings.Fields(text), nil
}

func printHelp() {
	fmt.Println(`Markov Chain text generator.
	
Usage:
  markovchain [-w <N>] [-p <S>] [-l <N>]
  markovchain --help
  
Options:
  --help  Show this screen.
  -w N    Number of maximum words 
  -p S    Starting prefix 
  -l N    Prefix length`)
}

func main() {
	helpFlag := flag.Bool("help", false, "show help")
	maxWords := flag.Int("w", 100, "maximum number of words")
	startPrefix := flag.String("p", "", "starting prefix")
	prefixLen := flag.Int("l", 2, "prefix length")
	flag.Parse()

	if *helpFlag {
		printHelp()
		return
	}

	if *maxWords < 0 {
		fmt.Println(
			"Error: number of words cannot be negative")
		return
	}
	if *maxWords > 10000 {
		fmt.Println("Error: number of words cannot exceed 10000")
		return
	}
	if *prefixLen < 1 {
		fmt.Println("Error: prefix length cannot be negative")
		return
	}
	if *prefixLen > 5 {
		fmt.Println("Error: prefix length cannot be greater than 5")
		return
	}

	words, err := parseInput()
	if err != nil {
		fmt.Println(err)
		return
	}

	chain := buildMarkovChain(words, *prefixLen)
	if len(chain) == 0 {
		fmt.Println("Error: input too short for given prefix length")
		return
	}

	start := *startPrefix
	if start == "" {
		if len(words) < *prefixLen {
			fmt.Println("Error: input text too short for given prefix length")
			return
		}
		start = strings.Join(words[:*prefixLen], " ")
	} else {
		if _, exists := chain[start]; !exists {
			fmt.Println("Error: starting prefix not found in text")
			return
		}
	}

	result := generateText(chain, start, *maxWords, *prefixLen)
	fmt.Println(result)
}
