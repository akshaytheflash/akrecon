//go:build !noembed

package util

import (
	_ "embed"
	"strings"
)

//go:embed wordlists/wordlist.txt
var defaultWordlistData []byte

//go:embed wordlists/subdomains.txt
var defaultSubdomainData []byte

//go:embed wordlists/params.txt
var defaultParamsData []byte

func LoadWordlist(customPath string) []string {
	if customPath != "" {
		data, err := readFile(customPath)
		if err == nil {
			return splitLines(string(data))
		}
	}
	return splitLines(string(defaultWordlistData))
}

func LoadSubdomains(customPath string) []string {
	if customPath != "" {
		data, err := readFile(customPath)
		if err == nil {
			return splitLines(string(data))
		}
	}
	return splitLines(string(defaultSubdomainData))
}

func LoadParams(customPath string) []string {
	if customPath != "" {
		data, err := readFile(customPath)
		if err == nil {
			return splitLines(string(data))
		}
	}
	return splitLines(string(defaultParamsData))
}

func splitLines(s string) []string {
	lines := strings.Split(s, "\n")
	result := make([]string, 0, len(lines))
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}
