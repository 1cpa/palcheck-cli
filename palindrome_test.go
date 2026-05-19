package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestNormalize(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"keeps letters", "Level", "level"},
		{"drops punctuation", "A man, a plan!", "amanaplan"},
		{"keeps digits", "12-34", "1234"},
		{"handles unicode", "Été", "été"},
		{"empty", "", ""},
		{"symbols only", "---", ""},
	}
	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			got := normalize(tc.input)
			if got != tc.want {
				t.Fatalf("normalize(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestIsPalindrome(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{"simple", "level", true},
		{"mixed case", "RaceCar", true},
		{"punctuation", "A man, a plan, a canal: Panama", true},
		{"digits", "12321", true},
		{"unicode letters", "Été", true},
		{"not palindrome", "palcheck", false},
		{"empty", "", false},
		{"punctuation only", "!!!", false},
		{"different middle", "abca", false},
	}
	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			if got := IsPalindrome(tc.input); got != tc.want {
				t.Fatalf("IsPalindrome(%q) = %v, want %v", tc.input, got, tc.want)
			}
		})
	}
}

func TestRun(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		wantCode int
		wantOut  []string
		wantErr  string
	}{
		{
			name:     "usage",
			args:     nil,
			wantCode: 2,
			wantErr:  "usage: palcheck",
		},
		{
			name:     "single palindrome",
			args:     []string{"A-man-a-plan-a-canal-Panama"},
			wantCode: 0,
			wantOut:  []string{"A-man-a-plan-a-canal-Panama: palindrome"},
		},
		{
			name:     "mixed results",
			args:     []string{"level", "go"},
			wantCode: 1,
			wantOut:  []string{"level: palindrome", "go: not a palindrome"},
		},
		{
			name:     "punctuation only",
			args:     []string{"---"},
			wantCode: 1,
			wantOut:  []string{"---: not a palindrome"},
		},
	}
	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			gotCode := run(tc.args, &stdout, &stderr)
			if gotCode != tc.wantCode {
				t.Fatalf("run() code = %d, want %d", gotCode, tc.wantCode)
			}
			for _, want := range tc.wantOut {
				if !strings.Contains(stdout.String(), want) {
					t.Fatalf("stdout = %q, want substring %q", stdout.String(), want)
				}
			}
			if !strings.Contains(stderr.String(), tc.wantErr) {
				t.Fatalf("stderr = %q, want substring %q", stderr.String(), tc.wantErr)
			}
		})
	}
}
