package main

import (
	"bufio"
	"cmp"
	"errors"
	"fmt"
	"log"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	input := parseInput()

	highest, lowest, err := solve(input)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Highest:", highest)
	fmt.Println("Lowest:", lowest)
}

func solve(numbers []int) (highest, lowest int, err error) {
	numMap := make(map[int]int)
	for _, n := range numbers {
		numMap[n]++
	}

	keys := slices.Collect(maps.Keys(numMap))
	if len(keys) < 3 {
		return 0, 0, errors.New("need 3 numbers")
	}

	slices.SortFunc(keys, func(a, b int) int {
		return cmp.Or(cmp.Compare(numMap[a], numMap[b]), cmp.Compare(a, b))
	})

	return calculate(keys[len(keys)-3:]), calculate(keys[:3]), nil
}

func calculate(nums []int) int {
	answer := 1
	for _, n := range nums {
		answer *= n
	}
	return answer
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
