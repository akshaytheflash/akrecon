package subdomain

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/akrecon/internal/util"
)

func TestSubdomainRun(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer ts.Close()

	wordlist := []string{"www", "admin", "mail"}
	cfg := Config{
		Domain:   "example.com",
		Wordlist: wordlist,
		Workers:  3,
		ClientCfg: util.ClientConfig{
			FollowRedirects: false,
		},
	}

	results := make(chan Result, len(wordlist))
	ctx := context.Background()

	// This will try to hit example.com subdomains which won't resolve,
	// so we expect errors but no panic.
	err := Run(ctx, cfg, results)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	close(results)
}

func TestSubdomainFilterCode(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer ts.Close()

	wordlist := []string{"www"}
	cfg := Config{
		Domain:     "example.com",
		Wordlist:   wordlist,
		Workers:    1,
		FilterCode: 200,
		ClientCfg:  util.ClientConfig{FollowRedirects: false},
	}

	results := make(chan Result, 1)
	ctx := context.Background()

	err := Run(ctx, cfg, results)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	close(results)
}
