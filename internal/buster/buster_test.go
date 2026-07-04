package buster

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/akrecon/internal/util"
)

func TestBusterBasic(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/admin", "/login", "/secret":
			w.WriteHeader(http.StatusOK)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ts.Close()

	wordlist := []string{"admin", "login", "secret", "nonexistent", "test"}
	cfg := Config{
		BaseURL:   ts.URL,
		Wordlist:  wordlist,
		Workers:   5,
		FilterCode: 0,
		ClientCfg: util.ClientConfig{
			FollowRedirects: false,
		},
	}

	results := make(chan Result, len(wordlist))
	ctx := context.Background()

	err := Run(ctx, cfg, results)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	close(results)

	count := 0
	for r := range results {
		count++
		if r.StatusCode != http.StatusOK {
			t.Errorf("expected 200 for %s, got %d", r.URL, r.StatusCode)
		}
	}
	if count != 3 {
		t.Errorf("expected 3 results, got %d", count)
	}
}

func TestBusterFilter(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/admin" {
			w.WriteHeader(http.StatusOK)
		} else {
			w.WriteHeader(http.StatusForbidden)
		}
	}))
	defer ts.Close()

	wordlist := []string{"admin", "forbidden1", "forbidden2"}
	cfg := Config{
		BaseURL:   ts.URL,
		Wordlist:  wordlist,
		Workers:   3,
		FilterCode: 200,
		ClientCfg:  util.ClientConfig{FollowRedirects: false},
	}

	results := make(chan Result, len(wordlist))
	ctx := context.Background()

	err := Run(ctx, cfg, results)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	close(results)

	for r := range results {
		if r.StatusCode != http.StatusOK {
			t.Errorf("filter 200, but got %d for %s", r.StatusCode, r.URL)
		}
	}
}

func TestBusterContextCancel(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer ts.Close()

	words := make([]string, 100)
	for i := range words {
		words[i] = "path"
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	cfg := Config{
		BaseURL:   ts.URL,
		Wordlist:  words,
		Workers:   5,
		ClientCfg: util.ClientConfig{FollowRedirects: false},
	}

	results := make(chan Result, len(words))

	cancel()

	err := Run(ctx, cfg, results)
	if err == nil {
		t.Fatal("expected error for cancelled context")
	}
}

func TestBusterEmptyWordlist(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer ts.Close()

	cfg := Config{
		BaseURL:   ts.URL,
		Wordlist:  []string{},
		Workers:   5,
		ClientCfg: util.ClientConfig{FollowRedirects: false},
	}

	results := make(chan Result, 10)
	ctx := context.Background()

	err := Run(ctx, cfg, results)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	close(results)

	if len(results) > 0 {
		t.Error("expected no results for empty wordlist")
	}
}

func TestBusterClampWorkers(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer ts.Close()

	cfg := Config{
		BaseURL:   ts.URL,
		Wordlist:  []string{"test"},
		Workers:   0,
		ClientCfg: util.ClientConfig{FollowRedirects: false},
	}

	results := make(chan Result, 10)
	ctx := context.Background()

	err := Run(ctx, cfg, results)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	close(results)
}

func TestBusterNoFilter(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer ts.Close()

	cfg := Config{
		BaseURL:   ts.URL,
		Wordlist:  []string{"test"},
		Workers:   1,
		FilterCode: 0,
		ClientCfg:  util.ClientConfig{FollowRedirects: false},
	}

	results := make(chan Result, 10)
	ctx := context.Background()

	err := Run(ctx, cfg, results)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	close(results)

	if len(results) != 1 {
		t.Errorf("expected 1 result, got %d", len(results))
	}
}
