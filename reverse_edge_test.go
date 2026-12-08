package main

import "testing"

func TestReverseEdgeInputs(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"only tabs", "\t\t", "\t\t"},
		{"only newline", "\n", "\n"},
		{"leading and trailing", " a ", " a "},
		{"mixed separators", "a \t b", "b \t a"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ReverseWords(tc.in); got != tc.want {
				t.Fatalf("ReverseWords(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestReverseEmptyRunes(t *testing.T) {
	if got := ReverseRunes(""); got != "" {
		t.Fatalf("ReverseRunes(\"\") = %q, want empty", got)
	}
}
