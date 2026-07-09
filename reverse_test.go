package main

import (
	"errors"
	"testing"
)

func TestReverseRunes(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"empty", "", ""},
		{"single", "a", "a"},
		{"ascii", "abc", "cba"},
		{"palindrome", "level", "level"},
		{"spaces kept", "a b", "b a"},
		{"multibyte", "h\u00e9llo", "oll\u00e9h"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ReverseRunes(tc.in); got != tc.want {
				t.Fatalf("ReverseRunes(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestReverseWords(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"empty", "", ""},
		{"one word", "alpha-beta", "alpha-beta"},
		{"two words", "alpha beta", "beta alpha"},
		{"three words", "one two three", "three two one"},
		{"leading space", "  a b", "  b a"},
		{"trailing space", "a b  ", "b a  "},
		{"inner run", "a   b", "b   a"},
		{"tabs", "a\tb", "b\ta"},
		{"whitespace only", "   ", "   "},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ReverseWords(tc.in); got != tc.want {
				t.Fatalf("ReverseWords(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestParseMode(t *testing.T) {
	cases := []struct {
		name    string
		in      string
		want    Mode
		wantErr bool
	}{
		{"words", "words", ModeWords, false},
		{"rune alias", "rune", ModeRunes, false},
		{"uppercase", " RUNES ", ModeRunes, false},
		{"unknown", "bytes", ModeWords, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseMode(tc.in)
			if tc.wantErr {
				if !errors.Is(err, ErrUnknownMode) {
					t.Fatalf("ParseMode(%q) error = %v, want ErrUnknownMode", tc.in, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseMode(%q) unexpected error: %v", tc.in, err)
			}
			if got != tc.want {
				t.Fatalf("ParseMode(%q) = %v, want %v", tc.in, got, tc.want)
			}
		})
	}
}
