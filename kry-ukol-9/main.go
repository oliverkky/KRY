package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

const coincidenceThreshold = 0.05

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
		fmt.Println("Caesar (shift 3):")
		analyze("WKH PRUQLQJ VXQ URVH RYHU WKH KLOOV DQG WKH ILUVW WUDLQ RI WKH GDB UROOHG LQWR WKH VWDWLRQ. D IHZ SHRSOH ZHUH ZDLWLQJ RQ WKH SODWIRUP ZLWK WKHLU EDJV DQG QHZVSDSHUV, OLVWHQLQJ WR WKH VRXQG RI WKH DSSURDFKLQJ HQJLQH.")
		fmt.Println("\nVigenère (LEMON):")
		analyze("ELQ ABCRUBT DYZ FBDI AJRC XTS UTPXG NYH FVR QMDGG EVMWA ZJ FVR OEK FBWPQR VYXA HUP WFOGTSZ. O SPA BSBAPQ KRCI IOVEMZU BY XTS CWEFTBCQ IWGS XTSVC FMUF LRP BRHWBOCPVE, ZVDXQBVYK FC GSI ECHYH AT GSI MDCCSMQUTRS SARMZS.")
		return
	}

	analyze(text)
}

func analyze(text string) {
	letters := lettersOnly(text)
	if len(letters) < 2 {
		fmt.Fprintln(os.Stderr, "Input error: provide at least two English letters")
		os.Exit(1)
	}

	index := indexOfCoincidence(letters)
	fmt.Printf("Letters analyzed: %d\nIndex of coincidence: %.4f\n", len(letters), index)
	fmt.Printf("Uniform: %.4f, typical English: ~0.0660, threshold: %.4f\n", 1.0/26, coincidenceThreshold)
	if len(letters) < 100 {
		fmt.Println("Warning: Short sample. The estimate may be unreliable.")
	}
	if index >= coincidenceThreshold {
		fmt.Println("Likely monoalphabetic cipher (or plaintext-like frequencies).")
	} else {
		fmt.Println("Likely polyalphabetic cipher (or flatter-than-English frequencies).")
	}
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

func indexOfCoincidence(letters string) float64 {
	var frequencies [26]int
	for i := 0; i < len(letters); i++ {
		frequencies[letters[i]-'a']++
	}

	n := len(letters)
	matchingPairs := 0.0
	for _, frequency := range frequencies {
		matchingPairs += float64(frequency) * float64(frequency-1)
	}
	return matchingPairs / (float64(n) * float64(n-1))
}
