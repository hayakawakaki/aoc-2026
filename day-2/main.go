package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

func main() {
	program := parseInput()
	fmt.Println(solve(program))
}

func solve(program string) int {
	waypoints := map[rune]int{'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5}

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

func parseInput() string {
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

	return input
}
