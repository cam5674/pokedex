package main

import "testing"

func TestCatchChance(t *testing.T) {
	cases := []struct {
		baseExperience int
		expected       int
	}{
		{0, 100},
		{64, 84},
		{300, 25},
		{1000, 5}, // hits the minimum
	}

	for _, c := range cases {
		actual := catchChance(c.baseExperience)
		if actual != c.expected {
			t.Errorf("catchChance(%d) = %d, expected %d", c.baseExperience, actual, c.expected)
		}
	}
}
