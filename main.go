package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
)

const version = "0.1.0"

const usageText = `usage: palcheck [flags] <text...>

Check whether text reads the same forwards and backwards.
Case, spaces, and punctuation are ignored.`

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("palcheck", flag.ContinueOnError)
	flags.SetOutput(stderr)
	asJSON := flags.Bool("json", false, "write an array of JSON results")
	quiet := flags.Bool("quiet", false, "suppress normal output")
	fromStdin := flags.Bool("stdin", false, "read one candidate per line from stdin")
	showVersion := flags.Bool("version", false, "print the version and exit")
	flags.Usage = func() {
		fmt.Fprintln(stderr, usageText)
		fmt.Fprintln(stderr)
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if *showVersion {
		fmt.Fprintln(stdout, version)
		return 0
	}
	inputs, err := collectInputs(flags.Args(), *fromStdin, stdin)
	if err != nil {
		fmt.Fprintln(stderr, "palcheck:", err)
		return 2
	}
	if len(inputs) == 0 {
		fmt.Fprintln(stderr, "palcheck: provide text or use -stdin")
		return 2
	}
	results := make([]Result, 0, len(inputs))
	exitCode := 0
	for _, input := range inputs {
		result := Check(input)
		if !result.Palindrome {
			exitCode = 1
		}
		results = append(results, result)
	}
	if *quiet {
		return exitCode
	}
	if *asJSON {
		encoder := json.NewEncoder(stdout)
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(results); err != nil {
			fmt.Fprintln(stderr, "palcheck: write output:", err)
			return 2
		}
		return exitCode
	}
	for _, result := range results {
		verdict := "no"
		if result.Palindrome {
			verdict = "yes"
		}
		fmt.Fprintln(stdout, verdict, result.Input)
	}
	return exitCode
}

func collectInputs(args []string, fromStdin bool, stdin io.Reader) ([]string, error) {
	inputs := append([]string(nil), args...)
	if !fromStdin {
		return inputs, nil
	}
	scanner := bufio.NewScanner(stdin)
	for scanner.Scan() {
		line := scanner.Text()
		if line != "" {
			inputs = append(inputs, line)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return inputs, nil
}
