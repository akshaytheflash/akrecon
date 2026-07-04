package util

import (
	"testing"
)

func TestNormalizeURL(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"example.com", "https://example.com"},
		{"https://example.com", "https://example.com"},
		{"http://example.com", "http://example.com"},
		{"", "https://"},
	}
	for _, tt := range tests {
		got := NormalizeURL(tt.input)
		if got != tt.want {
			t.Errorf("NormalizeURL(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestExtractDomain(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"https://example.com/path", "example.com"},
		{"http://sub.example.com:8080", "sub.example.com"},
		{"example.com", "example.com"},
		{"https://192.168.1.1:443", "192.168.1.1"},
	}
	for _, tt := range tests {
		got := ExtractDomain(tt.input)
		if got != tt.want {
			t.Errorf("ExtractDomain(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestIsValidURL(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"https://example.com", true},
		{"http://example.com/path", true},
		{"example.com", true},
		{"", false},
		{"not a url", false},
	}
	for _, tt := range tests {
		got := IsValidURL(tt.input)
		if got != tt.want {
			t.Errorf("IsValidURL(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestDeduplicate(t *testing.T) {
	input := []string{"a", "b", "a", "c", "b", "d"}
	got := Deduplicate(input)
	expected := []string{"a", "b", "c", "d"}
	if len(got) != len(expected) {
		t.Fatalf("got %v, want %v", got, expected)
	}
	for i := range expected {
		if got[i] != expected[i] {
			t.Errorf("got[%d] = %q, want %q", i, got[i], expected[i])
		}
	}
}

func TestDeduplicateEmpty(t *testing.T) {
	got := Deduplicate(nil)
	if len(got) != 0 {
		t.Errorf("expected empty, got %v", got)
	}

	got = Deduplicate([]string{})
	if len(got) != 0 {
		t.Errorf("expected empty, got %v", got)
	}
}

func TestFileExists(t *testing.T) {
	if FileExists("nonexistent_file_xyz") {
		t.Error("expected false for nonexistent file")
	}
}

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.Timeout == 0 {
		t.Error("expected non-zero timeout")
	}
	if cfg.UserAgent == "" {
		t.Error("expected non-empty UserAgent")
	}
	if !cfg.FollowRedirects {
		t.Error("expected FollowRedirects=true by default")
	}
}

func TestNewClient(t *testing.T) {
	cfg := DefaultConfig()
	client := NewClient(cfg)
	if client == nil {
		t.Fatal("expected non-nil client")
	}
	if client.Timeout != cfg.Timeout {
		t.Errorf("timeout = %v, want %v", client.Timeout, cfg.Timeout)
	}
}

func TestNewClientNoRedirect(t *testing.T) {
	cfg := DefaultConfig()
	cfg.FollowRedirects = false
	client := NewClient(cfg)
	if client.CheckRedirect == nil {
		t.Error("expected CheckRedirect to be set when FollowRedirects=false")
	}
}

func TestSplitLines(t *testing.T) {
	input := "a\nb\nc\n"
	got := splitLines(input)
	if len(got) != 3 {
		t.Errorf("expected 3 lines, got %d: %v", len(got), got)
	}
}

func TestSplitLinesEmpty(t *testing.T) {
	got := splitLines("")
	if len(got) != 0 {
		t.Errorf("expected 0 lines, got %d", len(got))
	}
}

func TestSplitLinesWithBlanks(t *testing.T) {
	input := "a\n\nb\n  \nc"
	got := splitLines(input)
	if len(got) != 3 {
		t.Errorf("expected 3 lines, got %d: %v", len(got), got)
	}
}
