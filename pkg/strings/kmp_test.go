package strings

import "testing"

func TestIndex(t *testing.T) {
	tests := []struct {
		haystack, needle string
		want             int
	}{
		{"abc", "b", 1},
		{"abc", "abc", 0},
		{"abc", "d", -1},
		{"", "a", -1},
		{"ababab", "abab", 0},
		{"ababab", "bab", 1},
		{"aaaa", "aa", 0},
		{"aaaa", "", 0},
	}
	for _, tt := range tests {
		if got := Index(tt.haystack, tt.needle); got != tt.want {
			t.Errorf("Index(%q, %q) = %d, want %d", tt.haystack, tt.needle, got, tt.want)
		}
	}
}

func TestIndex2(t *testing.T) {
	tests := []struct {
		haystack, needle string
		want             int
	}{
		{"abc", "b", 1},
		{"abc", "abc", 0},
		{"abc", "d", -1},
		{"", "a", -1},
		{"ababab", "abab", 0},
		{"ababab", "bab", 1},
		{"aaaa", "aa", 0},
		{"aaaa", "", 0},
	}
	for _, tt := range tests {
		if got := Index2(tt.haystack, tt.needle); got != tt.want {
			t.Errorf("Index2(%q, %q) = %d, want %d", tt.haystack, tt.needle, got, tt.want)
		}
	}
}
