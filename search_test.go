package main

import (
	"slices"
	"testing"
)

func TestBuildFuzzyMatchString(t *testing.T) {
	var cases = []struct {
		name     string
		source   string
		indexes  []int
		expected string
	}{
		{"starting no match", "abcd", []int{0, 1, 1, 0}, "[white]a[red]bc[white]d"},
		{"starting match", "claim", []int{1, 1, 0, 0, 0}, "[red]cl[white]aim"},
		{"all match", "claim", []int{1, 1, 1, 1, 1}, "[red]claim"},
		{"none match", "claim", []int{0, 0, 0, 0, 0}, "[white]claim"},
		{"end match", "special.queue", []int{0, 0, 0, 0, 0, 0, 0, 0, 1, 1, 1, 1, 1}, "[white]special.[red]queue"},
		{"multiple matches", "special.queue", []int{0, 1, 0, 0, 1, 1, 1, 0, 0, 0, 1, 1, 1}, "[white]s[red]p[white]ec[red]ial[white].qu[red]eue"},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			result := buildFuzzyMatchString(test.source, test.indexes)
			if result != test.expected {
				t.Errorf("Matching %q with %v - got %q, want %q\n", test.source, test.indexes, result, test.expected)
			}
		})
	}
}

func TestMatchTransformedWithIndexes(t *testing.T) {
	var cases = []struct {
		name            string
		source          string
		target          string
		expectedIndexes []int
		expectedRank    int
	}{
		{"exact match", "abcd", "abcd", []int{1, 1, 1, 1}, 0},
		{"match", "ac", "abcd", []int{1, 0, 1, 0}, 2},
		{"match", "abd", "abcd", []int{1, 1, 0, 1}, 1},
		{"match", "oifocy", "notification.policy", []int{0, 1, 0, 1, 1, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 1, 1}, 13},
		{"end match", "cd", "abcd", []int{0, 0, 1, 1}, 2},
		{"period char", "m.qu", "my.queue", []int{1, 0, 1, 1, 1, 0, 0, 0}, 4},
		{"hyphen char", "ab-d", "abc-de", []int{1, 1, 0, 1, 1, 0}, 2},
		{"source too long", "abcd", "abc", nil, -1},
		{"no match", "my", "queue", nil, -1},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			indexes, rank := rankWithIndexes(test.source, test.target)
			if rank != test.expectedRank {
				t.Errorf("Matching %q against %q, got rank %d, want rank %d\n", test.source, test.target, rank, test.expectedRank)
			}
			if !slices.Equal(indexes, test.expectedIndexes) {
				t.Errorf("Matching %q against %q, got %v, want %v\n", test.source, test.target, indexes, test.expectedIndexes)
			}
		})
	}
}
