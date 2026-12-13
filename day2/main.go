package main

import (
	"cmp"
	"fmt"
	"log"
	"os"
	"slices"
	"strings"
	"unicode/utf8"
)

func main() {
	fmt.Println("day2")
	rainbow := "roygbv"

	// letters := "vrvbvg" // expected 33
	// letters := "groovyyoyo" // expected 55
	// letters := "roygbvroygbvroygbv" // expected 103
	letters := readLetters()

	runeLetters := []rune(letters)

	riSortLookup := map[rune]int{'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5, 'r': 6}
	slices.SortFunc(
		runeLetters,
		func(i, j rune) int {
			return cmp.Compare(riSortLookup[j], riSortLookup[i])
		})

	rLettersStr := string(runeLetters)
	// fmt.Println(rLettersStr)

	fmt.Println(navigate(rainbow, rLettersStr))
}

func readLetters() string {
	data, err := os.ReadFile("day2/input")
	if err != nil {
		log.Fatal(err)
	}
	text := string(data)
	letters := strings.TrimSpace(text)
	return letters
}

func navigate(rainbow, letters string) int {
	rLength := utf8.RuneCountInString(rainbow)
	finalIndex := 0
	rIndex := 0

	for _, letter := range letters {
		nextRIndex := strings.IndexRune(rainbow, letter)
		if nextRIndex > rIndex {
			// we don't need to jump to the next rainbox
			// so finalIndex += nextRIndex - rIndex
			finalIndex += nextRIndex - rIndex
		} else {
			// we need to jump to the next rainbow
			// so finalIndex += (distToNextR) + nextRIndex
			distToNextR := rLength - rIndex
			finalIndex += (distToNextR) + nextRIndex
		}

		rIndex = nextRIndex
	}

	return finalIndex
}
