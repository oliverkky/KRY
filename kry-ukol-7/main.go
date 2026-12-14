package main

import (
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"
)

func main() {
	fileName := flag.String("file", "", "read input text from a file")
	flag.Parse()

	var text string
	if *fileName != "" {
		contents, err := os.ReadFile(*fileName)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Input error:", err)
			os.Exit(1)
		}
		text = string(contents)
	} else if flag.NArg() > 0 {
		text = strings.Join(flag.Args(), " ")
	} else {
		text = "BANANA"
	}

	letters := lettersOnly(text)
	frequencies := letterFrequencies(letters)

	fmt.Println("Letter frequencies:")
	for letter, frequency := range frequencies {
		fmt.Printf("%c: %d\n", 'a'+letter, frequency)
	}

	printNGramFrequencies("Digram frequencies:", nGramFrequencies(letters, 2))
	printNGramFrequencies("Trigram frequencies:", nGramFrequencies(letters, 3))
}

func lettersOnly(text string) string {
	letters := make([]byte, 0, len(text))
	for i := 0; i < len(text); i++ {
		letter := text[i]
		switch {
		case 'a' <= letter && letter <= 'z':
			letters = append(letters, letter)
		case 'A' <= letter && letter <= 'Z':
			letters = append(letters, letter+'a'-'A')
		}
	}
	return string(letters)
}

func letterFrequencies(letters string) [26]int {
	var frequencies [26]int
	for i := 0; i < len(letters); i++ {
		frequencies[letters[i]-'a']++
	}
	return frequencies
}

func nGramFrequencies(letters string, size int) map[string]int {
	frequencies := make(map[string]int)
	for i := 0; i+size <= len(letters); i++ {
		frequencies[letters[i:i+size]]++
	}
	return frequencies
}

func printNGramFrequencies(title string, frequencies map[string]int) {
	fmt.Println(title)
	nGrams := make([]string, 0, len(frequencies))
	for nGram := range frequencies {
		nGrams = append(nGrams, nGram)
	}
	sort.Strings(nGrams)
	for _, nGram := range nGrams {
		fmt.Printf("%s: %d\n", nGram, frequencies[nGram])
	}
}
