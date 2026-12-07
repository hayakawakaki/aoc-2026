package main

import "testing"

func TestSolve(t *testing.T) {
	tests := []struct {
		name              string
		input             []int
		wantHigh, wantLow int
	}{
		{"no ties", []int{1, 2, 2, 3, 3, 3, 4, 4, 4, 4, 5, 5, 5, 5, 5}, 60, 6},
		{"tie at cutoff", []int{1, 2, 3, 4, 5, 6, 7, 5, 6, 6, 5, 5, 4, 7}, 210, 6},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotHigh, gotLow, err := solve(tt.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if gotHigh != tt.wantHigh {
				t.Errorf("high: got %d, want %d", gotHigh, tt.wantHigh)
			}
			if gotLow != tt.wantLow {
				t.Errorf("low: got %d, want %d", gotLow, tt.wantLow)
			}
		})
	}
}
