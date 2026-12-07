package main

import "testing"

func TestSolve(t *testing.T) {
	tests := []struct {
		program string
		want    int
	}{
		{"obbvb", 16},
		{"roygbv", 11},
		{"vbgyor", 30},
		{"vvvvvv", 35},
	}

	for _, tt := range tests {
		t.Run(tt.program, func(t *testing.T) {
			if got := solve(tt.program); got != tt.want {
				t.Errorf("solve(%q) = %d, want %d", tt.program, got, tt.want)
			}
		})
	}
}
