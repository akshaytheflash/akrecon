package crawler

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"sync"

	"github.com/akrecon/internal/scanner"
	"github.com/akrecon/internal/util"
)

var linkRe = regexp.MustCompile(`(?:href|src)=["']([^"']+)["']`)

type Result struct {
	URL    string
	Links  []string
	Depth  int
	Error  string
}

type Config struct {
	BaseURL    string
	MaxDepth   int
	MaxPages   int
	Workers    int
	SameDomain bool
	ClientCfg  util.ClientConfig
}

func ExtractLinks(body, base string) []string {
	matches := linkRe.FindAllStringSubmatch(body, -1)
	links := make([]string, 0, len(matches))
	seen := make(map[string]struct{})

	for _, m := range matches {
		if len(m) < 2 {
			continue
		}
		link := resolveURL(m[1], base)
		if link == "" {
			continue
		}
		if _, ok := seen[link]; !ok {
			seen[link] = struct{}{}
			links = append(links, link)
		}
	}
	return links
}

func resolveURL(href, base string) string {
	if strings.HasPrefix(href, "javascript:") || strings.HasPrefix(href, "mailto:") || strings.HasPrefix(href, "tel:") {
		return ""
	}
	if strings.HasPrefix(href, "http://") || strings.HasPrefix(href, "https://") {
		return href
	}
	baseURL, err := url.Parse(base)
	if err != nil {
		return ""
	}
	ref, err := url.Parse(href)
	if err != nil {
		return ""
	}
	resolved := baseURL.ResolveReference(ref)
	return resolved.String()
}

func sameDomain(link, base string) bool {
	lu, err1 := url.Parse(link)
	bu, err2 := url.Parse(base)
	if err1 != nil || err2 != nil {
		return false
	}
	return lu.Hostname() == bu.Hostname()
}

func Run(ctx context.Context, cfg Config, results chan<- Result) error {
	if cfg.Workers < 1 {
		cfg.Workers = 3
	}
	if cfg.MaxDepth < 1 {
		cfg.MaxDepth = 2
	}
	if cfg.MaxPages < 1 {
		cfg.MaxPages = 50
	}

	type page struct {
		url   string
		depth int
	}

	visited := make(map[string]int)
	var mu sync.Mutex
	var wg sync.WaitGroup
	pageCh := make(chan page, cfg.MaxPages*2)
	var pagesScanned int

	baseURL := util.NormalizeURL(cfg.BaseURL)

	pageCh <- page{url: baseURL, depth: 0}

	for w := 0; w < cfg.Workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for p := range pageCh {
				select {
				case <-ctx.Done():
					return
				default:
				}

				mu.Lock()
				if _, seen := visited[p.url]; seen {
					mu.Unlock()
					continue
				}
				visited[p.url] = p.depth
				if pagesScanned >= cfg.MaxPages {
					mu.Unlock()
					continue
				}
				pagesScanned++
				mu.Unlock()

				res := scanner.Scan(ctx, p.url, cfg.ClientCfg)
				if res.Error != "" {
					continue
				}

				links := ExtractLinks(res.Body, p.url)

				if cfg.SameDomain {
					filtered := make([]string, 0, len(links))
					for _, link := range links {
						if sameDomain(link, baseURL) {
							filtered = append(filtered, link)
						}
					}
					links = filtered
				}

				select {
				case results <- Result{URL: p.url, Links: links, Depth: p.depth}:
				case <-ctx.Done():
					return
				}

				if p.depth < cfg.MaxDepth {
					linkCount := 0
					for _, link := range links {
						mu.Lock()
						if _, seen := visited[link]; !seen && pagesScanned < cfg.MaxPages {
							visited[link] = p.depth + 1
							select {
							case pageCh <- page{url: link, depth: p.depth + 1}:
								linkCount++
							case <-ctx.Done():
								mu.Unlock()
								return
							default:
							}
						}
						mu.Unlock()
					}
					_ = linkCount
				}
			}
		}()
	}

	wg.Wait()
	close(results)
	return nil
}

func PrintResult(r Result) {
	fmt.Printf("[%s%d%s] %s (%d links)\n",
		util.ColorCyan, r.Depth, util.ColorReset, r.URL, len(r.Links))
	for _, link := range r.Links {
		fmt.Printf("  %s-> %s%s\n", util.ColorGreen, link, util.ColorReset)
	}
}
