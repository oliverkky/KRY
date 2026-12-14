package main

import "fmt"

func main() {
	message := "Ahoj jak se mas"
	key := 3
	cryptogram := encrypt(message, key)
	decrypted := decrypt(cryptogram, key)

	fmt.Printf("Original message:       %v\nCryptogram with key %2d: %v\nDecrypted message:      %v\n", message, key, cryptogram, decrypted)
}

func encrypt(message string, key int) string {
	key = normalizeToN(key, 26)
	cryptogram := []byte(message)

	for i, ch := range cryptogram {
		switch {
		case 'a' <= ch && ch <= 'z':
			cryptogram[i] = 'a' + (ch-'a'+byte(key))%26
		case 'A' <= ch && ch <= 'Z':
			cryptogram[i] = 'A' + (ch-'A'+byte(key))%26
		}
	}
	return string(cryptogram)
}

func decrypt(message string, key int) string {
	return encrypt(message, -(key % 26))
}

func normalizeToN(number int, n int) int {
	return ((number % n) + n) % n
}
