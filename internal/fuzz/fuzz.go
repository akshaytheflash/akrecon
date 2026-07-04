package fuzz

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
	URL          string
	Param        string
	BaselineSize int
	BaselineCode int
	ResultSize   int
	ResultCode   int
	DiffBytes    int
	Found        bool
}

type Config struct {
	BaseURL    string
	Params     []string
	Workers    int
	DiffThresh int
	ClientCfg  util.ClientConfig
}

func Run(ctx context.Context, cfg Config, results chan<- Result) error {
	if cfg.Workers < 1 {
		cfg.Workers = 10
	}
	if cfg.Workers > 200 {
		cfg.Workers = 200
	}
	if cfg.DiffThresh < 1 {
		cfg.DiffThresh = 50
	}

	baseURL := strings.TrimRight(cfg.BaseURL, "/")
	baseURL = strings.Split(baseURL, "?")[0]

	baseline := scanner.Scan(ctx, baseURL, cfg.ClientCfg)
	if baseline.Error != "" {
		return fmt.Errorf("baseline scan failed: %s", baseline.Error)
	}

	jobs := make(chan string, len(cfg.Params))
	var wg sync.WaitGroup
	var progress atomic.Int64
	total := int64(len(cfg.Params))

	for w := 0; w < cfg.Workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for param := range jobs {
				select {
				case <-ctx.Done():
					return
				default:
				}

				p := progress.Add(1)

				testURL := fmt.Sprintf("%s?%s=1", baseURL, param)
				res := scanner.Scan(ctx, testURL, cfg.ClientCfg)
				if res.Error != "" {
					continue
				}

				sizeDiff := res.BodySize - baseline.BodySize
				if sizeDiff < 0 {
					sizeDiff = -sizeDiff
				}

				found := sizeDiff >= cfg.DiffThresh || res.StatusCode != baseline.StatusCode

				select {
				case results <- Result{
					URL:          testURL,
					Param:        param,
					BaselineSize: baseline.BodySize,
					BaselineCode: baseline.StatusCode,
					ResultSize:   res.BodySize,
					ResultCode:   res.StatusCode,
					DiffBytes:    sizeDiff,
					Found:        found,
				}:
				case <-ctx.Done():
					return
				}

				if p%200 == 0 {
					fmt.Printf("\rProgress: %d/%d", p, total)
				}
			}
		}()
	}

	for _, param := range cfg.Params {
		select {
		case jobs <- param:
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
	if !r.Found {
		return
	}
	sym := "?"
	if strings.Contains(r.URL, "?") {
		sym = "&"
	}
	shortURL := r.URL[:strings.LastIndex(r.URL, sym)]
	fmt.Printf("%s[+] %s%s%s=%s1%s  (code: %s%d%s, diff: %d bytes)\n",
		util.ColorGreen, util.ColorYellow, shortURL, sym, r.Param,
		util.ColorReset,
		util.ColorCyan, r.ResultCode, util.ColorReset,
		r.DiffBytes)
}
