//go:build noembed

package util

import "strings"

func LoadWordlist(customPath string) []string {
	if customPath != "" {
		data, err := readFile(customPath)
		if err == nil {
			return splitLines(string(data))
		}
	}
	return nil
}

func LoadSubdomains(customPath string) []string {
	if customPath != "" {
		data, err := readFile(customPath)
		if err == nil {
			return splitLines(string(data))
		}
	}
	return nil
}

func LoadParams(customPath string) []string {
	if customPath != "" {
		data, err := readFile(customPath)
		if err == nil {
			return splitLines(string(data))
		}
	}
	return nil
}

func splitLines(s string) []string {
	if s == "" {
		return nil
	}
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
