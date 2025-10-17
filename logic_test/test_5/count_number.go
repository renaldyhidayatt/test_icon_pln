package main

import (
	"fmt"
	"unicode"
)

func countNumbersInList(data []string) int {
	count := 0
	for _, v := range data {
		if len(v) == 1 && unicode.IsDigit(rune(v[0])) {
			count++
		}
	}
	return count
}

func main() {
	fmt.Println(countNumbersInList([]string{"b", "7", "h", "6", "h", "k", "i", "5", "g", "7", "8"}))
	fmt.Println(countNumbersInList([]string{"7", "b", "8", "5", "6", "9", "n", "f", "y", "6", "9"}))
	fmt.Println(countNumbersInList([]string{"u", "h", "b", "n", "7", "6", "5", "1", "g", "7", "9"}))
}
