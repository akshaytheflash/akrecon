package crawler

import (
	"testing"
)

func TestExtractLinks(t *testing.T) {
	body := `<a href="/page1">Link</a><a href="/page2">Link2</a><img src="/img.png">`
	links := ExtractLinks(body, "http://example.com")

	expected := []string{
		"http://example.com/page1",
		"http://example.com/page2",
		"http://example.com/img.png",
	}

	if len(links) != len(expected) {
		t.Fatalf("got %d links, want %d: %v", len(links), len(expected), links)
	}
	for i, link := range links {
		if link != expected[i] {
			t.Errorf("link[%d] = %q, want %q", i, link, expected[i])
		}
	}
}

func TestExtractLinksAbsolute(t *testing.T) {
	body := `<a href="http://other.com/page">Link</a>`
	links := ExtractLinks(body, "http://example.com")

	if len(links) != 1 {
		t.Fatalf("got %d links, want 1", len(links))
	}
	if links[0] != "http://other.com/page" {
		t.Errorf("got %q, want %q", links[0], "http://other.com/page")
	}
}

func TestExtractLinksSkipInvalid(t *testing.T) {
	body := `<a href="javascript:void(0)">JS</a><a href="mailto:test@test.com">Mail</a><a href="/valid">Valid</a>`
	links := ExtractLinks(body, "http://example.com")

	if len(links) != 1 {
		t.Fatalf("got %d links, want 1: %v", len(links), links)
	}
	if links[0] != "http://example.com/valid" {
		t.Errorf("got %q, want %q", links[0], "http://example.com/valid")
	}
}

func TestExtractLinksDedup(t *testing.T) {
	body := `<a href="/page1">A</a><a href="/page1">B</a><a href="/page2">C</a>`
	links := ExtractLinks(body, "http://example.com")

	if len(links) != 2 {
		t.Fatalf("got %d links, want 2: %v", len(links), links)
	}
}

func TestResolveURL(t *testing.T) {
	tests := []struct {
		href string
		base string
		want string
	}{
		{"/path", "http://example.com", "http://example.com/path"},
		{"path", "http://example.com/dir/", "http://example.com/dir/path"},
		{"http://other.com", "http://example.com", "http://other.com"},
		{"javascript:void(0)", "http://example.com", ""},
		{"mailto:a@b.com", "http://example.com", ""},
	}
	for _, tt := range tests {
		got := resolveURL(tt.href, tt.base)
		if got != tt.want {
			t.Errorf("resolveURL(%q, %q) = %q, want %q", tt.href, tt.base, got, tt.want)
		}
	}
}
