package buster

import (
	"context"
	"crypto/md5"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/akrecon/internal/scanner"
	"github.com/akrecon/internal/util"
)

type NotFoundSig struct {
	BodySize int
	BodyHash string
}

type Result struct {
	URL        string
	Path       string
	StatusCode int
	StatusText string
	BodySize   int
	Error      string
}

type Config struct {
	BaseURL    string
	Wordlist   []string
	Workers    int
	FilterCode int
	Skip404    bool
	Verbose    bool
	ClientCfg  util.ClientConfig
}

func detectNotFound(ctx context.Context, baseURL string, cfg util.ClientConfig) *NotFoundSig {
	probe := fmt.Sprintf("akrecon-%d", time.Now().UnixNano())
	res := scanner.Scan(ctx, baseURL+"/"+probe, cfg)
	if res.Error != "" || res.StatusCode != 200 {
		return nil
	}
	h := md5.Sum([]byte(res.Body))
	return &NotFoundSig{
		BodySize: res.BodySize,
		BodyHash: fmt.Sprintf("%x", h),
	}
}

func Run(ctx context.Context, cfg Config, results chan<- Result) error {
	if cfg.Workers < 1 {
		cfg.Workers = 1
	}
	if cfg.Workers > 200 {
		cfg.Workers = 200
	}

	baseURL := strings.TrimRight(cfg.BaseURL, "/")

	var notFound *NotFoundSig
	if cfg.Skip404 {
		notFound = detectNotFound(ctx, baseURL, cfg.ClientCfg)
		if notFound != nil {
			if cfg.Verbose {
				fmt.Printf("Custom 404 page detected (%d bytes, md5:%s). Skipping matching responses.\n", notFound.BodySize, notFound.BodyHash)
			}
		} else if cfg.Verbose {
			fmt.Println("No custom 404 page detected (server returns real 404s).")
		}
	}

	jobs := make(chan string, len(cfg.Wordlist))
	var wg sync.WaitGroup
	var progress atomic.Int64
	total := int64(len(cfg.Wordlist))

	if cfg.Verbose {
		fmt.Printf("Initiating buster with %d workers (%d paths)...\n", cfg.Workers, total)
	}

	for w := 0; w < cfg.Workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for path := range jobs {
				select {
				case <-ctx.Done():
					return
				default:
				}

				p := progress.Add(1)
				if cfg.Verbose && p%100 == 0 {
					fmt.Printf("\rProgress: %d/%d", p, total)
				}

				fullURL := fmt.Sprintf("%s/%s", baseURL, path)
				res := scanner.Scan(ctx, fullURL, cfg.ClientCfg)

				if res.Error != "" {
					if cfg.Verbose {
						fmt.Fprintf(util.DevNull, "Error scanning %s: %s\n", fullURL, res.Error)
					}
					continue
				}

				if res.StatusCode == 404 {
					continue
				}
				if cfg.FilterCode > 0 && res.StatusCode != cfg.FilterCode {
					continue
				}
				if notFound != nil && res.BodySize == notFound.BodySize {
					h := md5.Sum([]byte(res.Body))
					if fmt.Sprintf("%x", h) == notFound.BodyHash {
						continue
					}
				}

				select {
				case results <- Result{
					URL:        fullURL,
					Path:       path,
					StatusCode: res.StatusCode,
					StatusText: res.StatusText,
					BodySize:   res.BodySize,
				}:
				case <-ctx.Done():
					return
				}
			}
		}()
	}

	for _, path := range cfg.Wordlist {
		select {
		case jobs <- path:
		case <-ctx.Done():
			close(jobs)
			wg.Wait()
			return ctx.Err()
		}
	}
	close(jobs)
	wg.Wait()

	if cfg.Verbose {
		fmt.Println("\nBuster scan complete.")
	}
	return nil
}
