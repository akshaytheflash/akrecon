# AkRecon

Web recon tool. Does the boring scanning so you dont have to.

## Install

```bash
git clone https://github.com/yourname/akrecon
cd akrecon
go build -o build/akrecon ./cmd/akrecon
```

Or grab a release binary.

Needs Go 1.22+ if building from source. The wordlists (SecLists common.txt, burp-parameter-names.txt, subdomains) are embedded into the binary so you dont need extra files.

If you want a smaller binary without embedded wordlists:

```bash
go build -tags noembed -o build/akrecon-lite.exe ./cmd/akrecon
```

Youll need to pass -wordlist, -subs-wordlist, or -params-wordlist every time with this build.

## Quick start

```bash
akrecon http://scanme.nmap.org
```

That gives you status code, response time, body size. Then it tells you what flags to use for the real stuff.

## Examples

### Basic scan

```bash
akrecon https://example.com
akrecon http://scanme.nmap.org
akrecon -v http://scanme.nmap.org
```

Just check if a site is up and how it responds.

### Directory busting

```bash
# default wordlist (SecLists common.txt, ~4700 paths)
akrecon -bust https://example.com

# skip custom 404 pages (for SPAs or sites that return 200 for everything)
akrecon -bust -skip404 https://example.com

# only show 200 OK results
akrecon -bust -filter 200 https://example.com

# skip custom 404 pages (SPAs, custom error pages that return 200)
akrecon -bust -skip404 https://example.com

# skip404 + filter for real 200s
akrecon -bust -skip404 -filter 200 https://example.com

# show 200 and 403 results
akrecon -bust -filter 200 https://example.com
akrecon -bust -filter 403 https://example.com

# faster with more workers
akrecon -bust -w 100 https://example.com

# use your own wordlist
akrecon -bust -wordlist my-words.txt https://example.com

# filter + custom wordlist + more workers
akrecon -bust -w 50 -filter 200 -wordlist big.txt https://example.com

# save results to csv
akrecon -bust -o results.csv -f csv https://example.com
```

### Parameter fuzzing

```bash
# find hidden GET params
akrecon -fuzz https://example.com

# using a smaller param list for speed
akrecon -fuzz -params-wordlist small-params.txt https://example.com

# more workers for faster scanning
akrecon -fuzz -w 100 https://example.com
```

This works by making a request without the param (baseline), then appending each param name from the wordlist and comparing response body size and status code. If the response changes, the parameter probably exists.

### Crawling

```bash
# basic crawl, 2 levels deep, max 50 pages
akrecon -crawl https://example.com

# deeper crawl
akrecon -crawl -depth 5 https://example.com

# crawl more pages
akrecon -crawl -pages 200 https://example.com

# faster crawl
akrecon -crawl -w 20 https://example.com
```

The crawler extracts every href and src attribute, resolves relative URLs, follows links on the same domain up to your depth limit. It deduplicates automatically.

### Subdomain enumeration

```bash
# check common subdomains
akrecon -subs example.com

# only show accessible subdomains
akrecon -subs -filter 200 example.com

# use a custom subdomain list
akrecon -subs -subs-wordlist more-subs.txt example.com
```

Tries each subdomain prefix against the target domain over HTTPS. Reports any that respond.

### Security checks

```bash
# check security headers
akrecon -check https://example.com

# check headers + TLS certificate
akrecon -check -tls https://example.com

# check headers + robots.txt
akrecon -check -robots https://example.com

# all security checks at once
akrecon -check -tls -robots https://example.com
```

Security headers checked: Strict-Transport-Security, Content-Security-Policy, X-Content-Type-Options, X-Frame-Options, X-XSS-Protection, Referrer-Policy, Permissions-Policy.

### Combining things

```bash
# bust + crawl together
akrecon -bust -crawl https://example.com

# full recon
akrecon -bust -crawl -subs -check -tls -robots https://example.com

# everything + save report
akrecon -bust -crawl -check -report full-report.json https://example.com
```

### Output formats

```bash
# json output
akrecon -bust -o bust.json -f json https://example.com

# csv output
akrecon -bust -o bust.csv -f csv https://example.com

# text report (default)
akrecon -bust -o results.txt https://example.com

# json report (separate from output)
akrecon -bust -report report.json https://example.com
```

### Advanced

```bash
# timeout per request
akrecon -t 5s https://example.com

# behind a proxy (burp, zap, etc)
akrecon -proxy http://127.0.0.1:8080 https://example.com

# custom user agent
akrecon -A "Mozilla/5.0 ..." https://example.com

# rate limit to be nice
akrecon -bust -rate 10 https://example.com

# verbose to see progress
akrecon -bust -v https://example.com

# multiple targets (not supported yet, use a loop)
```

### Quick reference

```
akrecon <url>                  basic status check
akrecon -bust <url>            dir busting
akrecon -fuzz <url>            param fuzzing
akrecon -crawl <url>           link crawling
akrecon -subs <domain>         subdomain enum
akrecon -check <url>           security headers
akrecon -tls <url>             TLS cert info
akrecon -robots <url>          robots.txt scan
```

## All flags

```
  -bust         brute-force directories and files using a wordlist
  -crawl        recursively crawl pages and extract links
  -subs         enumerate subdomains using common names
  -fuzz         discover hidden GET parameters by response analysis
  -check        audit security headers (HSTS, CSP, XFO, etc)
  -tls          fetch TLS certificate details (version, cipher, issuer)
  -robots       fetch and parse robots.txt for disallowed paths
  -w int        number of concurrent workers (default 20)
  -t duration   HTTP request timeout (default 10s)
  -filter int   only show results matching this status code
  -wordlist     custom wordlist path for directory busting
  -subs-wordlist    custom subdomain wordlist path
  -params-wordlist  custom parameter names wordlist for fuzzing
  -depth int    max crawl depth for -crawl (default 2)
  -pages int    max pages to crawl (default 50)
  -proxy        proxy URL, e.g. http://127.0.0.1:8080
  -A string     custom User-Agent header (default "AkRecon/1.0")
  -skip404      skip responses matching a custom 404 page (probes a random path first)
  -rate int     max requests per second (0 = no limit)
  -o string     save output to file (use with -f for format)
  -f string     output format: text, json, csv (default "text")
  -report       generate a JSON report file with all results
  -v            verbose output (show progress)
```

## Building from source

```bash
go build -o build/akrecon ./cmd/akrecon
go build -tags noembed -o build/akrecon-lite.exe ./cmd/akrecon
```

Cross compile for other platforms:

```bash
GOOS=linux   GOARCH=amd64 go build -o build/akrecon-linux ./cmd/akrecon
GOOS=windows GOARCH=amd64 go build -o build/akrecon.exe ./cmd/akrecon
GOOS=darwin  GOARCH=arm64 go build -o build/akrecon-mac ./cmd/akrecon
```

## Running tests

```bash
go test ./...
go test -race ./...
go test -tags noembed ./...   # also test the no-wordlists variant
```

## License

MIT
