package util

import (
	"net/url"
	"strings"
)

func NormalizeURL(raw string) string {
	if !strings.HasPrefix(raw, "http://") && !strings.HasPrefix(raw, "https://") {
		return "https://" + raw
	}
	return raw
}

func ExtractDomain(rawURL string) string {
	u, err := url.Parse(NormalizeURL(rawURL))
	if err != nil {
		return rawURL
	}
	return u.Hostname()
}

func IsValidURL(raw string) bool {
	u, err := url.Parse(NormalizeURL(raw))
	return err == nil && u.Host != ""
}

func Deduplicate(items []string) []string {
	seen := make(map[string]struct{}, len(items))
	result := make([]string, 0, len(items))
	for _, item := range items {
		if _, ok := seen[item]; !ok {
			seen[item] = struct{}{}
			result = append(result, item)
		}
	}
	return result
}
