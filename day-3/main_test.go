package main

import "testing"

func TestSolve(t *testing.T) {
	tests := []struct {
		name string
		grid []string
		want int
	}{
		{"one: corners of whole map", []string{
			"#...#",
			".....",
			".....",
			".....",
			"#...#",
		}, 1},
		{"one: offset, side 3", []string{
			".#..#",
			".....",
			".....",
			".#..#",
			".....",
		}, 1},
		{"one: smallest square", []string{
			".....",
			".....",
			".##..",
			".##..",
			".....",
		}, 1},
		{"one: hidden among noise", []string{
			"#.###",
			".##.#",
			"##.##",
			".#.#.",
			".##.#",
		}, 1},
		{"two: nested", []string{
			"#..#",
			".##.",
			".##.",
			"#..#",
		}, 2},
		{"two: sharing a corner", []string{
			"#...#",
			".....",
			"..#.#",
			".....",
			"#.#.#",
		}, 2},
		{"two: overlapping", []string{
			"#...#..",
			".......",
			"..#...#",
			".......",
			"#...#..",
			".......",
			"..#...#",
		}, 2},
		{"two: separate small squares", []string{
			".##..",
			".##.#",
			".....",
			"#.##.",
			"..##.",
		}, 2},
		{"five: four small and one large", []string{
			"#.#.#",
			".....",
			"#.#.#",
			".....",
			"#.#.#",
		}, 5},
		{"thirty: full grid", []string{
			"#####",
			"#####",
			"#####",
			"#####",
			"#####",
		}, 30},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := solve(tt.grid); got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}

func TestSolve2(t *testing.T) {
	tests := []struct {
		name string
		grid []string
		want int
	}{
		{"one: upright", []string{
			"#...#",
			".....",
			".....",
			".....",
			"#...#",
		}, 1},
		{"one: slightly tilted", []string{
			".#...",
			"....#",
			".....",
			"#....",
			"...#.",
		}, 1},
		{"one: diamond", []string{
			"..#..",
			".....",
			"#...#",
			".....",
			"..#..",
		}, 1},
		{"one: tilted, 7x7", []string{
			"....#..",
			".......",
			"#......",
			".......",
			"......#",
			".......",
			"..#....",
		}, 1},
		{"six: upright lattice", []string{
			"#..#..#",
			".......",
			".......",
			"#..#..#",
			".......",
			".......",
			"#..#..#",
		}, 6},
		{"six: tilted lattice", []string{
			"..#....",
			"....#..",
			".#....#",
			"...#...",
			"#....#.",
			"..#....",
			"....#..",
		}, 6},
		{"five: noisy map", []string{
			"#.###",
			".##.#",
			"##.##",
			".#.#.",
			".##.#",
		}, 5},
		{"196: full grid", []string{
			"#######",
			"#######",
			"#######",
			"#######",
			"#######",
			"#######",
			"#######",
		}, 196},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := solve2(tt.grid); got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}
