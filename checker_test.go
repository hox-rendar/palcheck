package main

import "testing"

func TestNormalize(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{name: "lowercase", input: "abc", want: "abc"},
		{name: "mixed case", input: "AbC", want: "abc"},
		{name: "punctuation", input: "A man, a plan!", want: "amanaplan"},
		{name: "digits", input: "12-21", want: "1221"},
		{name: "empty", input: "", want: ""},
		{name: "unicode letters", input: "Áé", want: "áé"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Normalize(tc.input); got != tc.want {
				t.Fatalf("Normalize(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestIsPalindrome(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  bool
	}{
		{name: "simple", input: "racecar", want: true},
		{name: "phrase", input: "A man, a plan, a canal: Panama", want: true},
		{name: "negative", input: "palcheck", want: false},
		{name: "empty", input: "", want: true},
		{name: "digits", input: "12-21", want: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsPalindrome(tc.input); got != tc.want {
				t.Fatalf("IsPalindrome(%q) = %v, want %v", tc.input, got, tc.want)
			}
		})
	}
}

func TestCheck(t *testing.T) {
	got := Check("No lemon, no melon")
	if !got.Palindrome {
		t.Fatal("expected palindrome")
	}
	if got.Normalized != "nolemonnomelon" {
		t.Fatalf("Normalized = %q", got.Normalized)
	}
	if got.Input != "No lemon, no melon" {
		t.Fatalf("Input = %q", got.Input)
	}
}
