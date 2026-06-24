package main

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
)

// Mode selects the unit that Reverse works on.
type Mode int

const (
	// ModeWords reverses the order of whitespace separated words.
	ModeWords Mode = iota
	// ModeRunes reverses the order of every rune in the input.
	ModeRunes
)

// ErrUnknownMode is returned when a mode flag value is not recognised.
var ErrUnknownMode = errors.New("unknown mode")

// ParseMode converts a flag value into a Mode.
func ParseMode(raw string) (Mode, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "words", "word":
		return ModeWords, nil
	case "runes", "rune":
		return ModeRunes, nil
	}
	return ModeWords, fmt.Errorf("%w: %q", ErrUnknownMode, raw)
}

// Reverse applies mode to s and returns the result.
func Reverse(s string, mode Mode) string {
	if mode == ModeRunes {
		return ReverseRunes(s)
	}
	return ReverseWords(s)
}

// ReverseRunes returns s with its runes in the opposite order.
func ReverseRunes(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

// part is one word together with the whitespace that follows it.
type part struct {
	word string
	sep  string
}

// ReverseWords reverses the order of the words in s. The whitespace between
// words keeps its original position, so padding survives the swap.
func ReverseWords(s string) string {
	leading, parts := splitWords(s)
	words := make([]string, len(parts))
	for i, p := range parts {
		words[i] = p.word
	}
	for i, j := 0, len(words)-1; i < j; i, j = i+1, j-1 {
		words[i], words[j] = words[j], words[i]
	}
	var b strings.Builder
	b.WriteString(leading)
	for i, p := range parts {
		b.WriteString(words[i])
		b.WriteString(p.sep)
	}
	return b.String()
}

// splitWords separates the leading whitespace from the word/separator pairs.
func splitWords(s string) (string, []part) {
	var leading strings.Builder
	var parts []part
	var word strings.Builder
	var sep strings.Builder
	inWord := false
	for _, r := range s {
		if unicode.IsSpace(r) {
			if inWord {
				inWord = false
				parts = append(parts, part{word: word.String()})
				word.Reset()
			}
			if len(parts) == 0 {
				leading.WriteRune(r)
			} else {
				sep.WriteRune(r)
			}
			continue
		}
		if !inWord {
			inWord = true
			if sep.Len() > 0 {
				parts[len(parts)-1].sep = sep.String()
				sep.Reset()
			}
		}
		word.WriteRune(r)
	}
	if inWord {
		parts = append(parts, part{word: word.String()})
	} else if sep.Len() > 0 {
		parts[len(parts)-1].sep = sep.String()
	}
	return leading.String(), parts
}
