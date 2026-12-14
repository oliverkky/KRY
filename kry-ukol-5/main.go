package main

import (
	"fmt"
	"math/rand/v2"
)

const alphabetSize = 26

type key [alphabetSize]byte

func main() {
	message := "Ahoj jak se mas"
	cipherKey := randomKey()

	cryptogram, err := encrypt(message, cipherKey)
	if err != nil {
		fmt.Println("Encryption error:", err)
		return
	}
	decrypted, err := decrypt(cryptogram, cipherKey)
	if err != nil {
		fmt.Println("Decryption error:", err)
		return
	}

	fmt.Println("Alphabet:   ABCDEFGHIJKLMNOPQRSTUVWXYZ")
	fmt.Print("Key:        ")
	for _, letter := range cipherKey {
		fmt.Printf("%c", 'A'+letter)
	}
	fmt.Printf("\nOriginal:   %s\nEncrypted:  %s\nDecrypted:  %s\n", message, cryptogram, decrypted)
}

func randomKey() key {
	var cipherKey key
	for i := range cipherKey {
		cipherKey[i] = byte(i)
	}
	rand.Shuffle(alphabetSize, func(i, j int) {
		cipherKey[i], cipherKey[j] = cipherKey[j], cipherKey[i]
	})
	return cipherKey
}

func encrypt(message string, cipherKey key) (string, error) {
	if !validKey(cipherKey) {
		return "", fmt.Errorf("invalid substitution key: values must be a permutation of 0 through %d", alphabetSize-1)
	}

	return substitute(message, cipherKey), nil
}

func substitute(message string, cipherKey key) string {
	ciphertext := []byte(message)
	for i, ch := range ciphertext {
		switch {
		case 'a' <= ch && ch <= 'z':
			ciphertext[i] = 'a' + cipherKey[ch-'a']
		case 'A' <= ch && ch <= 'Z':
			ciphertext[i] = 'A' + cipherKey[ch-'A']
		}
	}
	return string(ciphertext)
}

func decrypt(message string, cipherKey key) (string, error) {
	if !validKey(cipherKey) {
		return "", fmt.Errorf("invalid substitution key: values must be a permutation of 0 through %d", alphabetSize-1)
	}

	var inverseKey key
	for plaintextLetter, ciphertextLetter := range cipherKey {
		inverseKey[ciphertextLetter] = byte(plaintextLetter)
	}

	return substitute(message, inverseKey), nil
}

func validKey(cipherKey key) bool {
	var seen [alphabetSize]bool
	for _, letter := range cipherKey {
		if letter >= alphabetSize || seen[letter] {
			return false
		}
		seen[letter] = true
	}
	return true
}
