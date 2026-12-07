package main

import (
	"cmp"
	"fmt"
	"io"
	"log"
	"os"
	"slices"
	"strings"
)

func main() {
	program := parseInput()
	fmt.Println(solve(program))
	fmt.Println(solve2(program))
}

var waypoints = map[rune]int{'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5}

func solve(program []rune) int {

	currentIndex, total := 0, 0

	for _, c := range program {
		index := waypoints[c]
		steps := (index - currentIndex + 6) % 6
		currentIndex = index
		if steps == 0 {
			steps = 6
		}
		total += steps
	}

	return total
}

func solve2(program []rune) int {
	rank := func(c rune) int {
		if waypoints[c] == 0 {
			return 6
		}
		return waypoints[c]
	}

	sorted := slices.Clone(program)
	slices.SortFunc(sorted, func(a, b rune) int {
		return cmp.Compare(rank(b), rank(a))
	})

	return solve(sorted)
}

func parseInput() []rune {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		log.Fatal(err)
	}

	input := strings.TrimSpace(string(data))

	return []rune(input)
}
