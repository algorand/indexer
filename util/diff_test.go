package util

import (
	"strings"
	"testing"
)

func TestDiffStringPointers(t *testing.T) {
	a := "hello"
	b := "world"
	d := Diff(&a, &b)
	if !strings.Contains(d, "-hello") || !strings.Contains(d, "+world") {
		t.Fatalf("Diff(&a, &b) did not diff dereferenced string values: %q", d)
	}
}
