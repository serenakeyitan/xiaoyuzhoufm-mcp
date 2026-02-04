package xyzclient

import (
	"net/http"
	"net/url"
	"os"
	"sync"
	"time"
)

var (
	httpClient *http.Client
	once       sync.Once
)

// GetHTTPClient returns a singleton HTTP client with proxy support.
// The client respects HTTP_PROXY, HTTPS_PROXY, and NO_PROXY environment variables.
func GetHTTPClient() *http.Client {
	once.Do(func() {
		// Create transport with proxy support
		transport := &http.Transport{
			Proxy: http.ProxyFromEnvironment, // Automatically uses HTTP_PROXY/HTTPS_PROXY env vars
		}

		// Allow manual proxy override via XIAOYUZHOU_PROXY env var
		if proxyURL := os.Getenv("XIAOYUZHOU_PROXY"); proxyURL != "" {
			if parsedURL, err := url.Parse(proxyURL); err == nil {
				transport.Proxy = http.ProxyURL(parsedURL)
			}
		}

		httpClient = &http.Client{
			Timeout:   30 * time.Second, // Default timeout
			Transport: transport,
		}
	})
	return httpClient
}
