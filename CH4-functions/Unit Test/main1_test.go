package main

import "testing"

func TestGetMonthlyPrice(t *testing.T) {
	tests := []struct {
		tier     string
		expected int
	}{
		{"basic", 10000},
		{"premium", 15000},
		{"enterprise", 50000},
		{"invalid", 0},
		{"", 0},
	}

	for _, test := range tests {
		got := getMonthlyPrice(test.tier)
		if got != test.expected {
			t.Errorf("getMonthlyPrice(%q) = %d, want %d", test.tier, got, test.expected)
		}
	}
}
