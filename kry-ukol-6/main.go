package main

import (
	"fmt"
	"strings"
)

const alphabetSize = 26

func main() {
	message := "ATTACK AT DAWN"
	keyword := "LEMON"

	cryptogram, err := encrypt(message, keyword)
	if err != nil {
		fmt.Println("Encryption error:", err)
		return
	}
	decrypted, err := decrypt(cryptogram, keyword)
	if err != nil {
		fmt.Println("Decryption error:", err)
		return
	}

	expandedKey := []byte(message)
	j := 0
	for i, ch := range expandedKey {
		if _, ok := letterShift(ch); ok {
			expandedKey[i] = keyword[j%len(keyword)]
			j++
		}
	}
	fmt.Printf("Original:   %s\nKey:        %s\nEncrypted:  %s\nDecrypted:  %s\n", message, expandedKey, cryptogram, decrypted)
}

func encrypt(message, keyword string) (string, error) {
	return transform(message, keyword, 1)
}

func decrypt(message, keyword string) (string, error) {
	return transform(message, keyword, -1)
}

func transform(message, keyword string, direction int) (string, error) {
	key, err := keywordShifts(keyword)
	if err != nil {
		return "", err
	}
	result := []byte(message)
	keyPosition := 0
	for i, ch := range result {
		x, ok := letterShift(ch)
		if !ok {
			continue
		}
		base := ch - byte(x)
		shift := direction * key[keyPosition%len(key)]
		result[i] = base + byte(normalizeToN(x+shift, alphabetSize))
		keyPosition++
	}
	return string(result), nil
}

func keywordShifts(keyword string) ([]int, error) {
	keyword = strings.TrimSpace(keyword)
	if len(keyword) == 0 {
		return nil, fmt.Errorf("keyword must not be empty")
	}

	shifts := make([]int, 0, len(keyword))
	for _, ch := range []byte(keyword) {
		shift, ok := letterShift(ch)
		if !ok {
			return nil, fmt.Errorf("keyword must contain only letters A-Z")
		}
		shifts = append(shifts, shift)
	}
	return shifts, nil
}

func letterShift(ch byte) (int, bool) {
	switch {
	case 'a' <= ch && ch <= 'z':
		return int(ch - 'a'), true
	case 'A' <= ch && ch <= 'Z':
		return int(ch - 'A'), true
	default:
		return 0, false
	}
}

func normalizeToN(number, n int) int {
	return ((number % n) + n) % n
}
