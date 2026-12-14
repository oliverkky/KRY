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
		text = "ABCXYZABCDEFABC"
	}

	printKasiskiExamination(lettersOnly(text))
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

func nGramPositions(letters string, size int) map[string][]int {
	positions := make(map[string][]int)
	for i := 0; i+size <= len(letters); i++ {
		nGram := letters[i : i+size]
		positions[nGram] = append(positions[nGram], i)
	}
	return positions
}

func divisors(number int) []int {
	var result []int
	for divisor := 1; divisor <= number/divisor; divisor++ {
		if number%divisor == 0 {
			result = append(result, divisor)
			if divisor != number/divisor {
				result = append(result, number/divisor)
			}
		}
	}
	sort.Ints(result)
	return result
}

func printKasiskiExamination(letters string) {
	fmt.Println("Kasiski examination (positions start at 0 in the letters-only text):")
	found := false
	for size := 3; size < len(letters); size++ {
		positions := nGramPositions(letters, size)
		var repeated []string
		for nGram, occurrences := range positions {
			if len(occurrences) > 1 {
				repeated = append(repeated, nGram)
			}
		}
		if len(repeated) == 0 {
			break
		}
		sort.Strings(repeated)
		for _, nGram := range repeated {
			found = true
			occurrences := positions[nGram]
			fmt.Printf("%s: positions %v\n", nGram, occurrences)
			printDistances(occurrences)
		}
	}
	if !found {
		fmt.Println("No repeated strings of length at least 3.")
	}
}

func printDistances(occurrences []int) {
	for i, start := range occurrences {
		for _, end := range occurrences[i+1:] {
			distance := end - start
			fmt.Printf("  %d -> %d: distance %d, divisors %v\n", start, end, distance, divisors(distance))
		}
	}
}
