package main

import (
	"cmp"
	"fmt"
	"log"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	fmt.Println("day1")
	data, err := os.ReadFile("day1/input")
	if err != nil {
		log.Fatal(err)
	}
	text := string(data)
	numsText := strings.Split(strings.TrimSpace(text), "\n")
	numCount := len(numsText)

	numCountMap := make(map[int]int, numCount)
	for _, numText := range numsText {
		n, err := strconv.Atoi(numText)
		if err != nil {
			log.Fatal(err)
		}
		numCountMap[n]++
	}

	keys := slices.Collect(maps.Keys(numCountMap))
	slices.SortFunc(keys, func(i, j int) int {
		return cmp.Compare(numCountMap[j], numCountMap[i])
	})
	first := keys[0]
	second := keys[1]
	third := keys[2]
	fmt.Printf("first: %d, second: %d, third: %d\n", first, second, third)
	answer := first * second * third
	fmt.Printf("answer: %d\n", answer)
}
