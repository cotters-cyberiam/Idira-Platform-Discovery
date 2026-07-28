package main

import (
	"fmt"
	"io"
	"net/http"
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
		return nil, fmt.Errorf("API request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	return body, nil
}
