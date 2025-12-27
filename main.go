package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("Please enter a sentence?")
	sentence, _ := reader.ReadString('\n')
	sentence = strings.TrimSpace(sentence)

	fmt.Println("Please enter a word to search for in your sentence?")
	word, _ := reader.ReadString('\n')
	word = strings.TrimSpace(word)

	if strings.Contains(sentence, word) {
		fmt.Printf("Hooray, the word %s was found in the sentence: %s\n", word, sentence)
	} else {
		fmt.Printf("Sorry, the word %s was not found in the sentence: %s\n", word, sentence)
	}

	fmt.Println("\nDone.")
}
