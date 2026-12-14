package main

import "fmt"

const alphabetSize = 26

type key struct {
	a int
	b int
}

func main() {
	message := "Ahoj jak se mas"
	cipherKey := key{a: 5, b: 8}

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

	fmt.Printf("Original message:       %v\nCryptogram with key %v: %v\nDecrypted message:      %v\n", message, cipherKey, cryptogram, decrypted)
}

func encrypt(message string, k key) (string, error) {
	k.a = normalizeToN(k.a, alphabetSize)
	k.b = normalizeToN(k.b, alphabetSize)
	if _, ok := modularInverse(k.a, alphabetSize); !ok {
		return "", fmt.Errorf("invalid affine key: gcd(a, %d) must be 1", alphabetSize)
	}
	return transform(message, k), nil
}

func decrypt(message string, k key) (string, error) {
	aInverse, ok := modularInverse(normalizeToN(k.a, alphabetSize), alphabetSize)
	if !ok {
		return "", fmt.Errorf("invalid affine key: gcd(a, %d) must be 1", alphabetSize)
	}
	inverseKey := key{a: aInverse, b: -aInverse * (k.b % alphabetSize)}
	return transform(message, inverseKey), nil
}

func transform(message string, k key) string {
	result := []byte(message)
	for i, ch := range result {
		var base byte
		switch {
		case 'a' <= ch && ch <= 'z':
			base = 'a'
		case 'A' <= ch && ch <= 'Z':
			base = 'A'
		default:
			continue
		}
		x := int(ch - base)
		result[i] = base + byte(normalizeToN(k.a*x+k.b, alphabetSize))
	}
	return string(result)
}

func normalizeToN(number int, n int) int {
	return ((number % n) + n) % n
}

func modularInverse(number, modulus int) (int, bool) {
	for candidate := 1; candidate < modulus; candidate++ {
		if normalizeToN(number*candidate, modulus) == 1 {
			return candidate, true
		}
	}
	return 0, false
}
