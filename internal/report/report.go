package report

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/akrecon/internal/buster"
	"github.com/akrecon/internal/check"
	"github.com/akrecon/internal/crawler"
	"github.com/akrecon/internal/scanner"
	"github.com/akrecon/internal/subdomain"
)

type Summary struct {
	Target        string            `json:"target"`
	ScanTime      time.Time         `json:"scan_time"`
	Duration      string            `json:"duration"`
	ScannerResult *scanner.Result   `json:"scanner_result,omitempty"`
	BusterResults []buster.Result   `json:"buster_results,omitempty"`
	CrawlResults  []crawler.Result  `json:"crawl_results,omitempty"`
	SubResults    []subdomain.Result `json:"subdomain_results,omitempty"`
	CheckResult   *check.CheckResult `json:"security_check,omitempty"`
}

type Writer interface {
	WriteSummary(Summary) error
}

func WriteJSON(path string, summary Summary) error {
	data, err := json.MarshalIndent(summary, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

func WriteText(path string, summary Summary) error {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("AkRecon Report - %s\n", summary.Target))
	b.WriteString(fmt.Sprintf("Scan Time: %s\n", summary.ScanTime.Format(time.RFC3339)))
	b.WriteString(fmt.Sprintf("Duration:  %s\n", summary.Duration))
	b.WriteString("\n")

	if summary.ScannerResult != nil {
		b.WriteString("=== Basic Scan ===\n")
		b.WriteString(fmt.Sprintf("  URL:    %s\n", summary.ScannerResult.URL))
		b.WriteString(fmt.Sprintf("  Status: %s\n", summary.ScannerResult.StatusText))
		b.WriteString(fmt.Sprintf("  Size:   %d bytes\n", summary.ScannerResult.BodySize))
		b.WriteString("\n")
	}

	if len(summary.BusterResults) > 0 {
		b.WriteString("=== Directory Busting ===\n")
		for _, r := range summary.BusterResults {
			b.WriteString(fmt.Sprintf("  %s (%d)\n", r.URL, r.StatusCode))
		}
		b.WriteString("\n")
	}

	if len(summary.CrawlResults) > 0 {
		b.WriteString("=== Crawl Results ===\n")
		for _, r := range summary.CrawlResults {
			b.WriteString(fmt.Sprintf("  [%d] %s (%d links)\n", r.Depth, r.URL, len(r.Links)))
		}
		b.WriteString("\n")
	}

	if len(summary.SubResults) > 0 {
		b.WriteString("=== Subdomains ===\n")
		for _, r := range summary.SubResults {
			b.WriteString(fmt.Sprintf("  %s (%d)\n", r.URL, r.StatusCode))
		}
		b.WriteString("\n")
	}

	if summary.CheckResult != nil {
		b.WriteString("=== Security Check ===\n")
		b.WriteString(fmt.Sprintf("  Status: %d\n", summary.CheckResult.StatusCode))
		if len(summary.CheckResult.SecurityHeaders.Missing) > 0 {
			b.WriteString(fmt.Sprintf("  Missing headers: %s\n",
				strings.Join(summary.CheckResult.SecurityHeaders.Missing, ", ")))
		}
	}

	return os.WriteFile(path, []byte(b.String()), 0644)
}

func WriteCSV(path string, summary Summary) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	w := csv.NewWriter(f)
	defer w.Flush()

	w.Write([]string{"type", "url", "status", "detail"})

	if summary.ScannerResult != nil {
		w.Write([]string{"scan", summary.ScannerResult.URL,
			fmt.Sprintf("%d", summary.ScannerResult.StatusCode),
			fmt.Sprintf("%d bytes", summary.ScannerResult.BodySize)})
	}

	for _, r := range summary.BusterResults {
		w.Write([]string{"buster", r.URL, fmt.Sprintf("%d", r.StatusCode), r.Path})
	}

	for _, r := range summary.CrawlResults {
		w.Write([]string{"crawl", r.URL, "0", fmt.Sprintf("depth=%d,links=%d", r.Depth, len(r.Links))})
	}

	for _, r := range summary.SubResults {
		w.Write([]string{"subdomain", r.URL, fmt.Sprintf("%d", r.StatusCode), r.Subdomain})
	}

	return nil
}

func WriteOutput(path, format string, summary Summary) error {
	switch strings.ToLower(format) {
	case "json":
		return WriteJSON(path, summary)
	case "csv":
		return WriteCSV(path, summary)
	case "text":
		return WriteText(path, summary)
	default:
		return fmt.Errorf("unknown output format: %s", format)
	}
}
