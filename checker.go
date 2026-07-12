package main

import (
	"strings"
	"unicode"
)

// Result describes one candidate and its normalized form.
type Result struct {
	Input      string `json:"input"`
	Normalized string `json:"normalized"`
	Palindrome bool   `json:"palindrome"`
}

// Normalize lowercases letters and digits and removes everything else.
func Normalize(value string) string {
	var builder strings.Builder
	builder.Grow(len(value))
	for _, r := range value {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			builder.WriteRune(unicode.ToLower(r))
		}
	}
	return builder.String()
}

// IsPalindrome reports whether value reads the same in both directions.
func IsPalindrome(value string) bool {
	return isPalindromeNormalized(Normalize(value))
}

// Check builds a Result for a single input string.
func Check(input string) Result {
	normalized := Normalize(input)
	return Result{
		Input:      input,
		Normalized: normalized,
		Palindrome: isPalindromeNormalized(normalized),
	}
}

func isPalindromeNormalized(value string) bool {
	runes := []rune(value)
	for left, right := 0, len(runes)-1; left < right; left, right = left+1, right-1 {
		if runes[left] != runes[right] {
			return false
		}
	}
	return true
}
