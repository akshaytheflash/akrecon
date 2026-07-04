package scanner

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/akrecon/internal/util"
)

func TestScanOK(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("hello world"))
	}))
	defer ts.Close()

	cfg := util.DefaultConfig()
	cfg.FollowRedirects = false
	result := Scan(context.Background(), ts.URL, cfg)

	if result.Error != "" {
		t.Fatalf("unexpected error: %s", result.Error)
	}
	if result.StatusCode != http.StatusOK {
		t.Errorf("got status %d, want %d", result.StatusCode, http.StatusOK)
	}
	if result.Body != "hello world" {
		t.Errorf("got body %q, want %q", result.Body, "hello world")
	}
	if result.BodySize != 11 {
		t.Errorf("got body size %d, want %d", result.BodySize, 11)
	}
}

func TestScanNotFound(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer ts.Close()

	cfg := util.DefaultConfig()
	cfg.FollowRedirects = false
	result := Scan(context.Background(), ts.URL, cfg)

	if result.Error != "" {
		t.Fatalf("unexpected error: %s", result.Error)
	}
	if result.StatusCode != http.StatusNotFound {
		t.Errorf("got status %d, want %d", result.StatusCode, http.StatusNotFound)
	}
}

func TestScanError(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	cfg := util.DefaultConfig()
	result := Scan(ctx, "http://localhost:19999", cfg)

	if result.Error == "" {
		t.Fatal("expected error for cancelled context")
	}
}

func TestScanPath(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/test/path" {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("found"))
		} else {
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ts.Close()

	cfg := util.DefaultConfig()
	cfg.FollowRedirects = false
	result := ScanPath(context.Background(), ts.URL, "test/path", cfg)

	if result.Error != "" {
		t.Fatalf("unexpected error: %s", result.Error)
	}
	if result.StatusCode != http.StatusOK {
		t.Errorf("got status %d, want %d", result.StatusCode, http.StatusOK)
	}
}

func TestScanContextCancelled(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer ts.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	cfg := util.DefaultConfig()
	cfg.FollowRedirects = false
	result := Scan(ctx, ts.URL, cfg)

	if result.Error == "" {
		t.Fatal("expected error for cancelled context")
	}
}
