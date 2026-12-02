package main

import (
	"testing"
)

func TestTravelDistance(t *testing.T) {
	var tests = []struct {
		input    string
		expected int
	}{
		{"robbvb", 16},
		{"rroygbv", 11},
		{"rvbgyor", 30},
		{"rvvvvvv", 35},
	}

	for _, test := range tests {
		sol := travelDistance([]byte(test.input))
		if sol != test.expected {
			t.Fatalf("%s: expected %d, got %d", test.input, test.expected, sol)
		}
		t.Logf("correct: %s => %d", test.input, test.expected)
	}
}
