package check

import (
	"context"
	"crypto/tls"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/akrecon/internal/scanner"
	"github.com/akrecon/internal/util"
)

type SecurityHeaders struct {
	Missing []string
	Present map[string]string
}

type TLSInfo struct {
	Version    string
	Cipher     string
	Issuer     string
	Subject    string
	Expires    time.Time
	DNSNames   []string
	Valid      bool
}

type RobotsResult struct {
	URL      string
	Exists   bool
	Disallow []string
	Allow    []string
	Sitemaps []string
	Error    string
}

type CheckResult struct {
	URL             string
	StatusCode      int
	SecurityHeaders SecurityHeaders
	TLS             *TLSInfo
	Robots          *RobotsResult
	RedirectsTo     string
}

var importantHeaders = []string{
	"Strict-Transport-Security",
	"Content-Security-Policy",
	"X-Content-Type-Options",
	"X-Frame-Options",
	"X-XSS-Protection",
	"Referrer-Policy",
	"Permissions-Policy",
}

func securityHeaders(headers map[string][]string) SecurityHeaders {
	sh := SecurityHeaders{
		Missing: make([]string, 0),
		Present: make(map[string]string),
	}
	for _, h := range importantHeaders {
		if v := findHeader(headers, h); v != "" {
			sh.Present[h] = v
		} else {
			sh.Missing = append(sh.Missing, h)
		}
	}
	return sh
}

func Check(ctx context.Context, targetURL string, cfg util.ClientConfig) CheckResult {
	url := util.NormalizeURL(targetURL)
	result := CheckResult{URL: url}

	scanRes := scanner.Scan(ctx, url, cfg)
	if scanRes.Error != "" {
		return result
	}

	result.StatusCode = scanRes.StatusCode
	result.SecurityHeaders = securityHeaders(scanRes.Headers)

	// Check for redirect
	if loc := findHeader(scanRes.Headers, "Location"); loc != "" {
		result.RedirectsTo = loc
	}

	return result
}

func findHeader(h map[string][]string, key string) string {
	for k, v := range h {
		if strings.EqualFold(k, key) && len(v) > 0 {
			return v[0]
		}
	}
	return ""
}

func CheckTLS(ctx context.Context, targetURL string) *TLSInfo {
	url := util.NormalizeURL(targetURL)
	if !strings.HasPrefix(url, "https://") {
		return nil
	}

	host := strings.TrimPrefix(url, "https://")
	host = strings.Split(host, "/")[0]

	d := tls.Dialer{
		Config: &tls.Config{
			InsecureSkipVerify: false,
		},
	}
	rawConn, err := d.DialContext(ctx, "tcp", host+":443")
	if err != nil {
		return &TLSInfo{Valid: false}
	}
	defer rawConn.Close()
	tlsConn := rawConn.(*tls.Conn)

	state := tlsConn.ConnectionState()
	if len(state.PeerCertificates) == 0 {
		return &TLSInfo{Valid: false}
	}
	peerCert := state.PeerCertificates[0]

	return &TLSInfo{
		Version:  tlsVersionString(state.Version),
		Cipher:   tls.CipherSuiteName(state.CipherSuite),
		Issuer:   peerCert.Issuer.CommonName,
		Subject:  peerCert.Subject.CommonName,
		Expires:  peerCert.NotAfter,
		DNSNames: peerCert.DNSNames,
		Valid:    true,
	}
}

func CheckRobots(ctx context.Context, targetURL string, cfg util.ClientConfig) *RobotsResult {
	base := strings.TrimRight(targetURL, "/")
	robotsURL := base + "/robots.txt"

	res := scanner.Scan(ctx, robotsURL, cfg)
	if res.Error != "" {
		return &RobotsResult{URL: robotsURL, Exists: false, Error: res.Error}
	}
	if res.StatusCode != http.StatusOK {
		return &RobotsResult{URL: robotsURL, Exists: false}
	}

	return parseRobots(res.Body, robotsURL)
}

func parseRobots(body, robotsURL string) *RobotsResult {
	r := &RobotsResult{
		URL:      robotsURL,
		Exists:   true,
		Disallow: make([]string, 0),
		Allow:    make([]string, 0),
		Sitemaps: make([]string, 0),
	}

	inUserAgent := false
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		if strings.HasPrefix(strings.ToLower(line), "user-agent") {
			inUserAgent = true
			continue
		}

		if !inUserAgent {
			continue
		}

		if strings.HasPrefix(strings.ToLower(line), "disallow:") {
			path := strings.TrimSpace(strings.TrimPrefix(line, "disallow:"))
			path = strings.TrimPrefix(path, "Disallow:")
			path = strings.TrimSpace(path)
			if path != "" {
				r.Disallow = append(r.Disallow, path)
			}
			continue
		}

		if strings.HasPrefix(strings.ToLower(line), "allow:") {
			path := strings.TrimSpace(strings.TrimPrefix(line, "allow:"))
			path = strings.TrimPrefix(path, "Allow:")
			path = strings.TrimSpace(path)
			if path != "" {
				r.Allow = append(r.Allow, path)
			}
			continue
		}

		if strings.HasPrefix(strings.ToLower(line), "sitemap:") {
			sitemap := strings.TrimSpace(strings.TrimPrefix(line, "sitemap:"))
			sitemap = strings.TrimPrefix(sitemap, "Sitemap:")
			sitemap = strings.TrimSpace(sitemap)
			if sitemap != "" {
				r.Sitemaps = append(r.Sitemaps, sitemap)
				inUserAgent = false
			}
			continue
		}

		if strings.HasPrefix(line, "disallow:") || strings.HasPrefix(line, "Disallow:") ||
			strings.HasPrefix(line, "allow:") || strings.HasPrefix(line, "Allow:") {
			continue
		}
	}

	return r
}

func tlsVersionString(version uint16) string {
	switch version {
	case tls.VersionTLS10:
		return "TLS 1.0"
	case tls.VersionTLS11:
		return "TLS 1.1"
	case tls.VersionTLS12:
		return "TLS 1.2"
	case tls.VersionTLS13:
		return "TLS 1.3"
	default:
		return fmt.Sprintf("Unknown (0x%04x)", version)
	}
}

func PrintCheckResult(r CheckResult) {
	fmt.Printf("\n%s=== Security Check: %s ===%s\n", util.ColorBold, r.URL, util.ColorReset)
	fmt.Printf("  Status: %d\n", r.StatusCode)
	if r.RedirectsTo != "" {
		fmt.Printf("  %sRedirects to: %s%s\n", util.ColorYellow, r.RedirectsTo, util.ColorReset)
	}

	fmt.Printf("\n  %sSecurity Headers:%s\n", util.ColorCyan, util.ColorReset)
	for _, h := range importantHeaders {
		if v, ok := r.SecurityHeaders.Present[h]; ok {
			fmt.Printf("    %s[+] %s%s: %s\n", util.ColorGreen, h, util.ColorReset, v)
		} else {
			fmt.Printf("    %s[-] %s%s (missing)\n", util.ColorRed, h, util.ColorReset)
		}
	}

	if r.TLS != nil {
		fmt.Printf("\n  %sTLS:%s\n", util.ColorCyan, util.ColorReset)
		if r.TLS.Valid {
			fmt.Printf("    Version: %s\n", r.TLS.Version)
			fmt.Printf("    Cipher:  %s\n", r.TLS.Cipher)
			fmt.Printf("    Issuer:  %s\n", r.TLS.Issuer)
		} else {
			fmt.Printf("    %sTLS handshake failed%s\n", util.ColorRed, util.ColorReset)
		}
	}
}

func PrintRobotsResult(r *RobotsResult) {
	if r == nil || !r.Exists {
		fmt.Printf("  %sNo robots.txt found%s\n", util.ColorYellow, util.ColorReset)
		return
	}
	fmt.Printf("\n  %srobots.txt:%s\n", util.ColorCyan, util.ColorReset)
	if len(r.Disallow) > 0 {
		fmt.Printf("    Disallowed paths:\n")
		for _, d := range r.Disallow {
			fmt.Printf("      %s- %s%s\n", util.ColorRed, d, util.ColorReset)
		}
	}
	if len(r.Sitemaps) > 0 {
		fmt.Printf("    Sitemaps:\n")
		for _, s := range r.Sitemaps {
			fmt.Printf("      %s-> %s%s\n", util.ColorGreen, s, util.ColorReset)
		}
	}
}
