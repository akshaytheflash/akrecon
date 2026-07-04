package check

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/akrecon/internal/util"
)

func TestSecurityHeadersAllPresent(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Strict-Transport-Security", "max-age=31536000")
		w.Header().Set("Content-Security-Policy", "default-src 'self'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("X-XSS-Protection", "1; mode=block")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Permissions-Policy", "geolocation=()")
		w.WriteHeader(http.StatusOK)
	}))
	defer ts.Close()

	cfg := util.DefaultConfig()
	cfg.FollowRedirects = false
	result := Check(context.Background(), ts.URL, cfg)

	if len(result.SecurityHeaders.Missing) > 0 {
		t.Errorf("expected 0 missing headers, got: %v", result.SecurityHeaders.Missing)
	}
}

func TestSecurityHeadersMissing(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer ts.Close()

	cfg := util.DefaultConfig()
	cfg.FollowRedirects = false
	result := Check(context.Background(), ts.URL, cfg)

	if len(result.SecurityHeaders.Missing) == 0 {
		t.Error("expected some missing headers when none are set")
	}
}

func TestRobotsParsing(t *testing.T) {
	body := `User-agent: *
Disallow: /admin
Disallow: /private
Allow: /public
Sitemap: https://example.com/sitemap.xml`

	result := parseRobots(body, "https://example.com/robots.txt")
	if !result.Exists {
		t.Fatal("expected robots.txt to exist")
	}
	if len(result.Disallow) != 2 {
		t.Errorf("expected 2 disallow rules, got %d: %v", len(result.Disallow), result.Disallow)
	}
	if len(result.Sitemaps) != 1 {
		t.Errorf("expected 1 sitemap, got %d: %v", len(result.Sitemaps), result.Sitemaps)
	}
	if len(result.Allow) != 1 {
		t.Errorf("expected 1 allow rule, got %d: %v", len(result.Allow), result.Allow)
	}
}

func TestRobotsNonexistent(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer ts.Close()

	cfg := util.DefaultConfig()
	cfg.FollowRedirects = false
	result := CheckRobots(context.Background(), ts.URL, cfg)

	if result.Exists {
		t.Error("expected robots.txt to not exist")
	}
}

func TestCheckRedirect(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Location", "https://example.com/new")
		w.WriteHeader(http.StatusMovedPermanently)
	}))
	defer ts.Close()

	cfg := util.DefaultConfig()
	cfg.FollowRedirects = false
	result := Check(context.Background(), ts.URL, cfg)

	if result.RedirectsTo != "https://example.com/new" {
		t.Errorf("expected redirect to https://example.com/new, got %q", result.RedirectsTo)
	}
}

func TestParseRobotsMultiAgent(t *testing.T) {
	body := `User-agent: Googlebot
Disallow: /nogoogle

User-agent: *
Disallow: /admin
Allow: /`

	result := parseRobots(body, "https://example.com/robots.txt")
	if !result.Exists {
		t.Fatal("expected robots.txt to exist")
	}
	if len(result.Disallow) != 2 {
		t.Errorf("expected 2 disallow entries (all user-agents combined), got %d: %v", len(result.Disallow), result.Disallow)
	}
	if len(result.Allow) != 1 {
		t.Errorf("expected 1 allow, got %d", len(result.Allow))
	}
}
