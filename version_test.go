package main

import "testing"

func TestVersionString(t *testing.T) {
	got := versionString("1.2.3", "abc123", "2026-12-04")
	want := "bottleneck 1.2.3 (abc123) 2026-12-04"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}
