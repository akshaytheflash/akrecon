package subdomain

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/akrecon/internal/scanner"
	"github.com/akrecon/internal/util"
)

type Result struct {
	Subdomain  string
	URL        string
	StatusCode int
	StatusText string
	Error      string
}

type Config struct {
	Domain     string
	Wordlist   []string
	Workers    int
	FilterCode int
	ClientCfg  util.ClientConfig
}

func Run(ctx context.Context, cfg Config, results chan<- Result) error {
	if cfg.Workers < 1 {
		cfg.Workers = 10
	}
	if cfg.Workers > 200 {
		cfg.Workers = 200
	}

	domain := strings.TrimSuffix(cfg.Domain, "/")
	domain = strings.TrimPrefix(domain, "http://")
	domain = strings.TrimPrefix(domain, "https://")

	jobs := make(chan string, len(cfg.Wordlist))
	var wg sync.WaitGroup
	var progress atomic.Int64

	for w := 0; w < cfg.Workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for sub := range jobs {
				select {
				case <-ctx.Done():
					return
				default:
				}

				progress.Add(1)

				fullURL := fmt.Sprintf("https://%s.%s", sub, domain)
				res := scanner.Scan(ctx, fullURL, cfg.ClientCfg)

				r := Result{
					Subdomain:  sub,
					URL:        fullURL,
					StatusCode: res.StatusCode,
					StatusText: res.StatusText,
				}

				if res.Error != "" || res.StatusCode == 0 {
					continue
				}
				if cfg.FilterCode > 0 && res.StatusCode != cfg.FilterCode {
					continue
				}

				select {
				case results <- r:
				case <-ctx.Done():
					return
				}
			}
		}()
	}

	for _, sub := range cfg.Wordlist {
		select {
		case jobs <- sub:
		case <-ctx.Done():
			close(jobs)
			wg.Wait()
			return ctx.Err()
		}
	}
	close(jobs)
	wg.Wait()

	return nil
}

func PrintResult(r Result) {
	status := util.ColorGreen + fmt.Sprintf("%d", r.StatusCode) + util.ColorReset
	if r.StatusCode >= 400 {
		status = util.ColorRed + fmt.Sprintf("%d", r.StatusCode) + util.ColorReset
	}
	fmt.Printf("  %s%-30s%s %s\n", util.ColorYellow, r.Subdomain, util.ColorReset, status)
}
