package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestUsageLine(t *testing.T) {
	var buffer bytes.Buffer
	usage(&buffer)
	got := buffer.String()
	if !strings.Contains(got, "palcheck") {
		t.Fatalf("usage = %q, want command name", got)
	}
	if !strings.Contains(got, "candidate") {
		t.Fatalf("usage = %q, want candidate argument", got)
	}
}
