package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/akrecon/internal/buster"
	"github.com/akrecon/internal/check"
	"github.com/akrecon/internal/crawler"
	"github.com/akrecon/internal/fuzz"
	"github.com/akrecon/internal/report"
	"github.com/akrecon/internal/scanner"
	"github.com/akrecon/internal/subdomain"
	"github.com/akrecon/internal/util"
)

type config struct {
	targets   stringList
	actionBust  bool
	actionCrawl bool
	actionSubs  bool
	actionCheck bool
	actionTLS   bool
	actionRobots bool
	actionFuzz  bool

	outputFile string
	outputFmt  string
	reportFile string
	workers    int
	timeout    time.Duration
	proxy      string
	userAgent  string
	rateLimit  int
	filterCode int
	skip404    bool
	wordlist   string
	subdomainList string
	paramsWordlist string
	maxDepth   int
	maxPages   int
	verbose    bool
}

type stringList []string

func (s *stringList) String() string {
	return strings.Join(*s, ", ")
}

func (s *stringList) Set(v string) error {
	*s = append(*s, v)
	return nil
}

func banner() {
	fmt.Printf(`%s     _    _    ____                      
%s    / \  | | _|  _ \ ___  ___ ___  _ __  
%s   / _ \ | |/ / |_) / _ \/ __/ _ \| '_ \ 
%s  / ___ \|   <|  _ <  __/ (_| (_) | | | |
%s /_/   \_\_|\_\_| \_\___|\___\___/|_| |_|
%s                                       
%s
`, util.ColorRed, util.ColorGreen, util.ColorYellow, util.ColorCyan, util.ColorRed, util.ColorGreen, util.ColorReset)
}

func printScanResult(res scanner.Result) {
	if res.Error != "" {
		fmt.Printf("%sError: %s%s\n", util.ColorRed, res.Error, util.ColorReset)
		return
	}
	fmt.Printf("\n%sStatus: %s%s\n", util.ColorBold, res.StatusText, util.ColorReset)
	fmt.Printf("  URL:      %s\n", res.URL)
	fmt.Printf("  Duration: %s\n", res.Duration.Round(time.Millisecond))
	fmt.Printf("  Body:     %d bytes\n", res.BodySize)
}

func printBannerInfo(url string) {
	fmt.Printf("\n%sAkRecon scan initiated on %s%s\n\n", util.ColorCyan, url, util.ColorReset)
}

func run() int {
	var cfg config

	flag.BoolVar(&cfg.actionBust, "bust", false, "brute-force directories and files using a wordlist")
	flag.BoolVar(&cfg.actionCrawl, "crawl", false, "recursively crawl pages and extract links")
	flag.BoolVar(&cfg.actionSubs, "subs", false, "enumerate subdomains using common names")
	flag.BoolVar(&cfg.actionCheck, "check", false, "audit security headers (HSTS, CSP, XFO, etc)")
	flag.BoolVar(&cfg.actionTLS, "tls", false, "fetch TLS certificate details (version, cipher, issuer)")
	flag.BoolVar(&cfg.actionRobots, "robots", false, "fetch and parse robots.txt for disallowed paths")
	flag.BoolVar(&cfg.actionFuzz, "fuzz", false, "discover hidden GET parameters by response analysis")

	flag.StringVar(&cfg.outputFile, "o", "", "save output to file (use with -f for format)")
	flag.StringVar(&cfg.outputFmt, "f", "text", "output format: text, json, csv")
	flag.StringVar(&cfg.reportFile, "report", "", "generate a JSON report file with all results")
	flag.IntVar(&cfg.workers, "w", 20, "number of concurrent workers (goroutines)")
	flag.DurationVar(&cfg.timeout, "t", 10*time.Second, "HTTP request timeout (e.g. 5s, 30s)")
	flag.StringVar(&cfg.proxy, "proxy", "", "proxy URL, e.g. http://127.0.0.1:8080")
	flag.StringVar(&cfg.userAgent, "A", "AkRecon/1.0", "custom User-Agent header")
	flag.IntVar(&cfg.rateLimit, "rate", 0, "max requests per second (0 = no limit)")
	flag.IntVar(&cfg.filterCode, "filter", 0, "only show results matching this status code (e.g. 200)")
	flag.BoolVar(&cfg.skip404, "skip404", false, "skip responses matching a custom 404 page (probes a random path first)")
	flag.StringVar(&cfg.wordlist, "wordlist", "", "custom wordlist path for directory busting")
	flag.StringVar(&cfg.subdomainList, "subs-wordlist", "", "custom subdomain wordlist path")
	flag.StringVar(&cfg.paramsWordlist, "params-wordlist", "", "custom parameter names wordlist for fuzzing")
	flag.IntVar(&cfg.maxDepth, "depth", 2, "max crawl depth for -crawl")
	flag.IntVar(&cfg.maxPages, "pages", 50, "max pages to crawl")
	flag.BoolVar(&cfg.verbose, "v", false, "verbose output (show progress)")
	flag.Var(&cfg.targets, "target", "target URL (repeatable, or pass as positional arg)")

	flag.Parse()

	urls := cfg.targets
	if len(urls) == 0 {
		if args := flag.Args(); len(args) > 0 {
			urls = args
		}
	}

	if len(urls) == 0 {
		banner()
		fmt.Println("Usage: akrecon [options] <target>")
		fmt.Println("Run 'akrecon -h' for help")
		return 1
	}

	banner()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt)
	go func() {
		<-sigCh
		fmt.Println("\nInterrupted. Shutting down...")
		cancel()
	}()

	clientCfg := util.ClientConfig{
		Timeout:         cfg.timeout,
		Proxy:           cfg.proxy,
		UserAgent:       cfg.userAgent,
		FollowRedirects: false,
	}

	// Rate limiting
	if cfg.rateLimit > 0 {
		fmt.Printf("Rate limit: %d req/s\n\n", cfg.rateLimit)
	}

	for _, target := range urls {
		url := util.NormalizeURL(target)
		if !util.IsValidURL(url) {
			fmt.Fprintf(os.Stderr, "%sInvalid URL: %s%s\n", util.ColorRed, target, util.ColorReset)
			continue
		}

		printBannerInfo(url)

		// Always do basic scan unless specific action flags are given
		if !cfg.actionBust && !cfg.actionCrawl && !cfg.actionSubs && !cfg.actionCheck && !cfg.actionTLS && !cfg.actionRobots && !cfg.actionFuzz {
			res := scanner.Scan(ctx, url, clientCfg)
			printScanResult(res)

			fmt.Printf("\n  %sUse flags for more:%s\n", util.ColorCyan, util.ColorReset)
			fmt.Printf("    %s-bust%s   Directory busting\n", util.ColorYellow, util.ColorReset)
			fmt.Printf("    %s-crawl%s  Web crawling\n", util.ColorYellow, util.ColorReset)
			fmt.Printf("    %s-subs%s   Subdomain enumeration\n", util.ColorYellow, util.ColorReset)
			fmt.Printf("    %s-check%s  Security headers check\n", util.ColorYellow, util.ColorReset)
			fmt.Printf("    %s-tls%s    TLS certificate info\n", util.ColorYellow, util.ColorReset)
			fmt.Printf("    %s-robots%s robots.txt analysis\n", util.ColorYellow, util.ColorReset)
			fmt.Printf("    %s-fuzz%s   Parameter fuzzing\n", util.ColorYellow, util.ColorReset)

			if cfg.outputFile != "" {
				summary := report.Summary{
					Target:        url,
					ScanTime:      time.Now(),
					ScannerResult: &res,
				}
				if err := report.WriteOutput(cfg.outputFile, cfg.outputFmt, summary); err != nil {
					fmt.Fprintf(os.Stderr, "Output error: %v\n", err)
				}
			}
			continue
		}

		// Collect all results for report
		allResults := report.Summary{
			Target:   url,
			ScanTime: time.Now(),
		}

		if cfg.actionBust {
			fmt.Printf("Starting directory busting (%d workers)...\n", cfg.workers)
			wordlist := util.LoadWordlist(cfg.wordlist)
			results := make(chan buster.Result, 100)

			go func() {
				bustCfg := buster.Config{
					BaseURL:    url,
					Wordlist:   wordlist,
					Workers:    cfg.workers,
					FilterCode: cfg.filterCode,
					Skip404:    cfg.skip404,
					Verbose:    cfg.verbose,
					ClientCfg:  clientCfg,
				}
				if err := buster.Run(ctx, bustCfg, results); err != nil && err != context.Canceled {
					fmt.Fprintf(os.Stderr, "Buster error: %v\n", err)
				}
				close(results)
			}()

			count := 0
			for r := range results {
				count++
				statusColor := util.ColorGreen
				if r.StatusCode >= 400 {
					statusColor = util.ColorRed
				}
				fmt.Printf("%s[+] Found: %s%s %s(%d)%s\n",
					util.ColorGreen, util.ColorYellow, r.URL,
					statusColor, r.StatusCode, util.ColorReset)
				allResults.BusterResults = append(allResults.BusterResults, r)
			}
			if count == 0 {
				fmt.Println("  No interesting paths found.")
			} else {
				fmt.Printf("Found %d paths.\n", count)
			}
		}

		if cfg.actionCrawl {
			fmt.Printf("Starting crawl (depth=%d, max pages=%d)...\n", cfg.maxDepth, cfg.maxPages)
			results := make(chan crawler.Result, 100)

			go func() {
				crawlCfg := crawler.Config{
					BaseURL:    url,
					MaxDepth:   cfg.maxDepth,
					MaxPages:   cfg.maxPages,
					Workers:    cfg.workers,
					SameDomain: true,
					ClientCfg:  clientCfg,
				}
				if err := crawler.Run(ctx, crawlCfg, results); err != nil && err != context.Canceled {
					fmt.Fprintf(os.Stderr, "Crawl error: %v\n", err)
				}
				close(results)
			}()

			count := 0
			for r := range results {
				count++
				crawler.PrintResult(r)
				allResults.CrawlResults = append(allResults.CrawlResults, r)
			}
			if count == 0 {
				fmt.Println("  No pages crawled.")
			} else {
				fmt.Printf("Crawled %d pages.\n", count)
			}
		}

		if cfg.actionSubs {
			fmt.Printf("Starting subdomain enumeration (%d workers)...\n", cfg.workers)
			domain := util.ExtractDomain(url)
			wordlist := util.LoadSubdomains(cfg.subdomainList)
			results := make(chan subdomain.Result, 100)

			go func() {
				subCfg := subdomain.Config{
					Domain:     domain,
					Wordlist:   wordlist,
					Workers:    cfg.workers,
					FilterCode: cfg.filterCode,
					ClientCfg:  clientCfg,
				}
				if err := subdomain.Run(ctx, subCfg, results); err != nil && err != context.Canceled {
					fmt.Fprintf(os.Stderr, "Subdomain error: %v\n", err)
				}
				close(results)
			}()

			count := 0
			for r := range results {
				count++
				subdomain.PrintResult(r)
				allResults.SubResults = append(allResults.SubResults, r)
			}
			if count == 0 {
				fmt.Println("  No subdomains found.")
			} else {
				fmt.Printf("Found %d subdomains.\n", count)
			}
		}

		if cfg.actionFuzz {
			fmt.Printf("Starting parameter fuzzing (%d workers)...\n", cfg.workers)
			params := util.LoadParams(cfg.paramsWordlist)
			results := make(chan fuzz.Result, 100)

			go func() {
				fuzzCfg := fuzz.Config{
					BaseURL:   url,
					Params:    params,
					Workers:   cfg.workers,
					ClientCfg: clientCfg,
				}
				if err := fuzz.Run(ctx, fuzzCfg, results); err != nil && err != context.Canceled {
					fmt.Fprintf(os.Stderr, "Fuzz error: %v\n", err)
				}
				close(results)
			}()

			count := 0
			for r := range results {
				fuzz.PrintResult(r)
				if r.Found {
					count++
				}
			}
			if count == 0 {
				fmt.Println("  No parameters detected.")
			} else {
				fmt.Printf("Found %d parameters.\n", count)
			}
		}

		if cfg.actionCheck {
			fmt.Println("Checking security headers...")
			chk := check.Check(ctx, url, clientCfg)
			if cfg.actionTLS {
				chk.TLS = check.CheckTLS(ctx, url)
			}
			if cfg.actionRobots {
				chk.Robots = check.CheckRobots(ctx, url, clientCfg)
			}
			check.PrintCheckResult(chk)
			if chk.Robots != nil {
				check.PrintRobotsResult(chk.Robots)
			}
			allResults.CheckResult = &chk
		} else {
			if cfg.actionTLS {
				fmt.Println("Checking TLS...")
				tlsInfo := check.CheckTLS(ctx, url)
				if tlsInfo != nil {
					fmt.Printf("  Version: %s\n", tlsInfo.Version)
					fmt.Printf("  Cipher:  %s\n", tlsInfo.Cipher)
				} else {
					fmt.Println("  No TLS info (non-HTTPS or error).")
				}
			}
			if cfg.actionRobots {
				fmt.Println("Fetching robots.txt...")
				robots := check.CheckRobots(ctx, url, clientCfg)
				check.PrintRobotsResult(robots)
			}
		}

		allResults.Duration = time.Since(allResults.ScanTime).Round(time.Second).String()

		if cfg.outputFile != "" {
			if err := report.WriteOutput(cfg.outputFile, cfg.outputFmt, allResults); err != nil {
				fmt.Fprintf(os.Stderr, "Output error: %v\n", err)
			}
		}
		if cfg.reportFile != "" {
			if err := report.WriteOutput(cfg.reportFile, "json", allResults); err != nil {
				fmt.Fprintf(os.Stderr, "Report error: %v\n", err)
			} else {
				fmt.Printf("Report saved to %s\n", cfg.reportFile)
			}
		}
	}

	return 0
}

func main() {
	os.Exit(run())
}
