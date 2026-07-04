//go:build !noembed

package util

import "testing"

func TestLoadWordlistDefault(t *testing.T) {
	words := LoadWordlist("")
	if len(words) == 0 {
		t.Error("expected non-empty default wordlist")
	}
}

func TestLoadSubdomainsDefault(t *testing.T) {
	words := LoadSubdomains("")
	if len(words) == 0 {
		t.Error("expected non-empty default subdomain list")
	}
}
