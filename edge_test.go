package main

import "testing"

func TestEmptyAndDigits(t *testing.T) {
	if !IsPalindrome("") {
		t.Fatal("empty input should be a palindrome")
	}
	if !IsPalindrome("12-21") {
		t.Fatal("digits should be compared")
	}
	if got := Normalize("!!!"); got != "" {
		t.Fatalf("Normalize(!!!) = %q", got)
	}
}
