package main

import (
	"bufio"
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
	numMap := make(map[int]int)
	input := parseInput()

	for _, line := range input {
		numMap[line]++
	}

	keys := slices.Collect(maps.Keys(numMap))
	slices.SortFunc(keys, func(a, b int) int {
		return cmp.Compare(numMap[b], numMap[a])
	})

	answer := 1
	for _, k := range keys[:3] {
		answer *= k
	}
	fmt.Println(answer)
}

func parseInput() []int {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	var numbers []int

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		num, err := strconv.Atoi(line)
		if err != nil {
			log.Fatalf("invalid number %q: %v", line, err)
		}

		numbers = append(numbers, num)
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	return numbers
}
