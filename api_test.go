package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFetch_Success(t *testing.T) {
	expected := map[string]interface{}{
		"platforms": []interface{}{
			map[string]interface{}{"name": "aws", "region": "us-east-1"},
			map[string]interface{}{"name": "azure", "region": "west-europe"},
		},
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("expected GET, got %s", r.Method)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(expected)
	}))
	defer server.Close()

	client := &PlatformDiscoveryClient{
		tenant:     "test-tenant",
		baseURL:    server.URL,
		httpClient: server.Client(),
	}

	data, err := client.Fetch()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var result interface{}
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	resultMap, ok := result.(map[string]interface{})
	if !ok {
		t.Fatal("expected map result")
	}
	platforms, ok := resultMap["platforms"].([]interface{})
	if !ok {
		t.Fatal("expected platforms array")
	}
	if len(platforms) != 2 {
		t.Fatalf("expected 2 platforms, got %d", len(platforms))
	}
}

func TestFetch_NonOKStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client := &PlatformDiscoveryClient{
		tenant:     "test-tenant",
		baseURL:    server.URL,
		httpClient: server.Client(),
	}

	_, err := client.Fetch()
	if err == nil {
		t.Fatal("expected error for non-200 status")
	}
}

func TestFetch_NotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	client := &PlatformDiscoveryClient{
		tenant:     "bad-tenant",
		baseURL:    server.URL,
		httpClient: server.Client(),
	}

	_, err := client.Fetch()
	if err == nil {
		t.Fatal("expected error for 404")
	}
	if err.Error() != "tenant not found — check the tenant name you entered" {
		t.Fatalf("unexpected error message: %s", err.Error())
	}
}

func TestFetch_InvalidURL(t *testing.T) {
	client := &PlatformDiscoveryClient{
		tenant:     "test-tenant",
		baseURL:    "://invalid-url",
		httpClient: http.DefaultClient,
	}

	_, err := client.Fetch()
	if err == nil {
		t.Fatal("expected error for invalid URL")
	}
}

func TestNewPlatformDiscoveryClient(t *testing.T) {
	client := NewPlatformDiscoveryClient("my-tenant")
	if client.tenant != "my-tenant" {
		t.Fatalf("expected tenant 'my-tenant', got '%s'", client.tenant)
	}
	if client.baseURL != defaultPlatformDiscoveryURL {
		t.Fatalf("expected default URL, got '%s'", client.baseURL)
	}
	if client.httpClient == nil {
		t.Fatal("httpClient should not be nil")
	}
}
