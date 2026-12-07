package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {
	tree := parseInput()
	fmt.Println(solve(tree))
}

func solve(tree []string) int {
	squares := 0
	rows := len(tree)
	cols := len(tree[0])

	for r := range rows {
		for c := range cols {
			if tree[r][c] == '.' {
				continue
			}
			for s := 1; r+s < rows && c+s < cols; s++ {
				if tree[r][c+s] == '#' && // Right
					tree[r+s][c] == '#' && // Bottom
					tree[r+s][c+s] == '#' { // Bottom Right
					squares++
				}
			}
		}
	}

	return squares
}

func parseInput() []string {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	var rows []string

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		rows = append(rows, line)
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	return rows
}
