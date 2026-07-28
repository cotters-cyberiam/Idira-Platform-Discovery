package main

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const defaultPlatformDiscoveryURL = "https://platform-discovery.cyberark.cloud/api/v2/services/subdomain"

type PlatformDiscoveryClient struct {
	tenant     string
	baseURL    string
	httpClient *http.Client
}

func NewPlatformDiscoveryClient(tenant string) *PlatformDiscoveryClient {
	return &PlatformDiscoveryClient{
		tenant:     tenant,
		baseURL:    defaultPlatformDiscoveryURL,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *PlatformDiscoveryClient) Fetch() ([]byte, error) {
	url := fmt.Sprintf("%s/%s", c.baseURL, c.tenant)
	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, friendlyError(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("tenant not found — check the tenant name you entered")
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read API response: %w", err)
	}

	return body, nil
}

func friendlyError(err error) error {
	msg := err.Error()
	if containsAny(msg, "no such host", "DNS", "dns") {
		return fmt.Errorf("could not reach the API — check your network connection and tenant name")
	}
	if containsAny(msg, "connection refused", "refused") {
		return fmt.Errorf("connection refused — the API may be unavailable")
	}
	if containsAny(msg, "timeout", "deadline") {
		return fmt.Errorf("request timed out — check your network connection")
	}
	return fmt.Errorf("API request failed: %s", msg)
}

func containsAny(s string, substrs ...string) bool {
	for _, sub := range substrs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}
