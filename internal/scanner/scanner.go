package scanner

import (
	"context"
	"io"
	"net/http"
	"time"

	"github.com/akrecon/internal/util"
)

type Result struct {
	URL        string
	StatusCode int
	StatusText string
	Headers    map[string][]string
	Body       string
	BodySize   int
	Duration   time.Duration
	Error      string
}

func Scan(ctx context.Context, url string, cfg util.ClientConfig) Result {
	start := time.Now()
	url = util.NormalizeURL(url)

	client := util.NewClient(cfg)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Result{URL: url, Error: err.Error()}
	}
	util.AddUserAgent(req, cfg.UserAgent)

	resp, err := client.Do(req)
	duration := time.Since(start)
	if err != nil {
		return Result{URL: url, Error: err.Error(), Duration: duration}
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 1024*1024))
	body := string(bodyBytes)

	return Result{
		URL:        url,
		StatusCode: resp.StatusCode,
		StatusText: resp.Status,
		Headers:    resp.Header,
		Body:       body,
		BodySize:   len(bodyBytes),
		Duration:   duration,
	}
}

func ScanPath(ctx context.Context, baseURL, path string, cfg util.ClientConfig) Result {
	fullURL := baseURL + "/" + path
	return Scan(ctx, fullURL, cfg)
}
