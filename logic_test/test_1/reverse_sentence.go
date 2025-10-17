package main

import (
	"fmt"
	"strings"
)

func reverseSentence(sentence string) string {
	words := strings.Split(sentence, " ")
	for i, word := range words {
		runes := []rune(word)
		for j, k := 0, len(runes)-1; j < k; j, k = j+1, k-1 {
			runes[j], runes[k] = runes[k], runes[j]
		}
		words[i] = string(runes)
	}
	return strings.Join(words, " ")
}

func main() {
	fmt.Println(reverseSentence("italem irad irigayaj"))
	fmt.Println(reverseSentence("iadab itsap ulalreb"))
	fmt.Println(reverseSentence("nalub kusutret gnalali"))
}
