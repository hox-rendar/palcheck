package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestRunPlain(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"A man, a plan, a canal: Panama"}, strings.NewReader(""), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("code = %d, stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "yes ") {
		t.Fatalf("stdout = %q", stdout.String())
	}
}

func TestRunNonPalindrome(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"palcheck"}, strings.NewReader(""), &stdout, &stderr)
	if code != 1 {
		t.Fatalf("code = %d, stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "no ") {
		t.Fatalf("stdout = %q", stdout.String())
	}
}

func TestRunJSON(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"-json", "racecar"}, strings.NewReader(""), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("code = %d, stderr = %q", code, stderr.String())
	}
	var results []Result
	if err := json.Unmarshal(stdout.Bytes(), &results); err != nil {
		t.Fatalf("decode JSON: %v", err)
	}
	if len(results) != 1 || !results[0].Palindrome {
		t.Fatalf("results = %+v", results)
	}
}

func TestRunStdinQuiet(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"-stdin", "-quiet"}, strings.NewReader("noon\nmoon\n"), &stdout, &stderr)
	if code != 1 {
		t.Fatalf("code = %d, stderr = %q", code, stderr.String())
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q", stdout.String())
	}
}

func TestRunMissingInput(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run(nil, strings.NewReader(""), &stdout, &stderr)
	if code != 2 {
		t.Fatalf("code = %d", code)
	}
	if !strings.Contains(stderr.String(), "provide text") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestRunVersion(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"-version"}, strings.NewReader(""), &stdout, &stderr)
	if code != 0 || !strings.Contains(stdout.String(), version) {
		t.Fatalf("code = %d, stdout = %q", code, stdout.String())
	}
}
