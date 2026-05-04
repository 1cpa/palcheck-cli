package main

import (
	"strings"
	"unicode"
)

// normalize keeps letters and digits, folds case, and drops everything else.
func normalize(candidate string) string {
	var builder strings.Builder
	for _, r := range candidate {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			continue
		}
		builder.WriteRune(unicode.ToLower(r))
	}
	return builder.String()
}

// IsPalindrome reports whether candidate reads the same forwards and backwards
// after case and punctuation are ignored. Input with no letters or digits is
// reported as not a palindrome.
func IsPalindrome(candidate string) bool {
	normalized := normalize(candidate)
	if normalized == "" {
		return false
	}
	runes := []rune(normalized)
	for left, right := 0, len(runes)-1; left < right; left, right = left+1, right-1 {
		if runes[left] != runes[right] {
			return false
		}
	}
	return true
}
