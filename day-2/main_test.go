package main

import "testing"

func TestSolve(t *testing.T) {
	tests := []struct {
		program string
		want    int
	}{
		{"roygbv", 11},
		{"vbgyor", 30},
		{"vvvvvv", 35},
	}

	for _, tt := range tests {
		t.Run(tt.program, func(t *testing.T) {
			if got := solve([]rune(tt.program)); got != tt.want {
				t.Errorf("solve(%q) = %d, want %d", tt.program, got, tt.want)
			}
		})
	}
}

func TestSolve2(t *testing.T) {
	tests := []struct {
		program string
		want    int
	}{
		{"vrvbvg", 33},
		{"groovyyoyo", 55},
		{"roygbvroygbvroygbv", 103},
	}

	for _, tt := range tests {
		t.Run(tt.program, func(t *testing.T) {
			if got := solve2([]rune(tt.program)); got != tt.want {
				t.Errorf("solvePart2(%q) = %d, want %d", tt.program, got, tt.want)
			}
		})
	}
}
