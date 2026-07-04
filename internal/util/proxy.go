package util

import (
	"net/url"
)

func parseProxyURL(proxy string) (*url.URL, error) {
	return url.Parse(proxy)
}
