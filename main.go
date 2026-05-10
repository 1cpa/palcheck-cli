package main

import (
	"fmt"
	"io"
	"os"
)

func usage(w io.Writer) {
	fmt.Fprintln(w, "usage: palcheck <candidate> [candidate...]")
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		usage(stderr)
		return 2
	}
	failed := false
	for _, candidate := range args {
		if IsPalindrome(candidate) {
			fmt.Fprintf(stdout, "%s: palindrome\n", candidate)
			continue
		}
		fmt.Fprintf(stdout, "%s: not a palindrome\n", candidate)
		failed = true
	}
	if failed {
		return 1
	}
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
