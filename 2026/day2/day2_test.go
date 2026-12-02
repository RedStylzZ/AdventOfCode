package main

import (
	"testing"
)

func TestCalculateTravelDistance(t *testing.T) {
	tests := []struct {
		name         string
		program      string
		wantDistance int
	}{
		{name: "INPUT 1", program: "obbvb", wantDistance: 16},
		{name: "INPUT 2", program: "roygbv", wantDistance: 11},
		{name: "INPUT 3", program: "vbgyor", wantDistance: 30},
		{name: "INPUT 4", program: "vvvvvv", wantDistance: 35},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := calculateProgramTravelDistance(tt.program)

			if got != tt.wantDistance {
				t.Errorf("calculateTravelDistance(%s) = %d, want %d",
					tt.program, got, tt.wantDistance)
			}
		})
	}
}

func TestRearrangeProgram(t *testing.T) {
	tests := []struct {
		name        string
		program     string
		wantProgram string
	}{
		{name: "INPUT 1", program: "rybryb", wantProgram: "rrbbyy"},
		{name: "INPUT 2", program: "vrvbvg", wantProgram: "rvvvbg"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := rearrangeProgram(tt.program)

			if got != tt.wantProgram {
				t.Errorf("rearrangeProgram(%s) = %s, want %s",
					tt.program, got, tt.wantProgram)
			}
		})
	}
}
