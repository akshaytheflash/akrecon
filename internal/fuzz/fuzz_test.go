package fuzz

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/akrecon/internal/util"
)

func TestFuzzBasic(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("id") != "" {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("found with id param"))
		} else if r.URL.Query().Get("page") != "" {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("found with page param"))
		} else {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("base response"))
		}
	}))
	defer ts.Close()

	cfg := Config{
		BaseURL:    ts.URL,
		Params:     []string{"id", "page", "nonexistent"},
		Workers:    3,
		DiffThresh: 1,
		ClientCfg: util.ClientConfig{
			FollowRedirects: false,
		},
	}

	results := make(chan Result, len(cfg.Params))
	ctx := context.Background()

	err := Run(ctx, cfg, results)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	close(results)

	found := 0
	for r := range results {
		if r.Found {
			found++
		}
	}
	if found < 2 {
		t.Errorf("expected at least 2 found params, got %d", found)
	}
}

func TestFuzzNoParams(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("static response"))
	}))
	defer ts.Close()

	cfg := Config{
		BaseURL: ts.URL,
		Params:  []string{},
		Workers: 3,
		ClientCfg: util.ClientConfig{
			FollowRedirects: false,
		},
	}

	results := make(chan Result, 10)
	ctx := context.Background()

	err := Run(ctx, cfg, results)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	close(results)

	if len(results) > 0 {
		t.Error("expected no results for empty params list")
	}
}

func TestFuzzContextCancel(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer ts.Close()

	params := make([]string, 50)
	for i := range params {
		params[i] = fmt.Sprintf("param%d", i)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	cfg := Config{
		BaseURL:   ts.URL,
		Params:    params,
		Workers:   5,
		ClientCfg: util.ClientConfig{FollowRedirects: false},
	}

	results := make(chan Result, len(params))
	err := Run(ctx, cfg, results)
	if err == nil {
		t.Fatal("expected error for cancelled context")
	}
}
