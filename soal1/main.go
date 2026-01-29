package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)


func processCharacters(input string) {
	// Treat all characters as lowercase
	input = strings.ToLower(input)

	var vowels strings.Builder
	var consonants strings.Builder

	// preserve order and separate
	for _, char := range input {
		// ignore whitespaces
		if char == ' ' {
			continue
		}

		if char >= 'a' && char <= 'z' {
			if isVowel(char) {
				vowels.WriteRune(char)
			} else {
				consonants.WriteRune(char)
			}
		}
	}

	fmt.Printf("vowel characters: %s\n", vowels.String())
	fmt.Printf("consonant characters: %s\n", consonants.String())
}

func isVowel(c rune) bool {
	return strings.ContainsRune("aeiou", c)
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("input one line of words (S): ")
	
	if scanner.Scan() {
		processCharacters(scanner.Text())
	}
}