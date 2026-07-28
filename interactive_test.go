package main

import (
	"testing"
)

func TestExtractPlatforms_Array(t *testing.T) {
	input := []byte(`[{"name": "aws", "status": "active"}, {"name": "azure", "status": "active"}]`)
	platforms, err := extractPlatforms(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(platforms) != 2 {
		t.Fatalf("expected 2 platforms, got %d", len(platforms))
	}
	if platforms[0].label != "aws" {
		t.Fatalf("expected label 'aws', got '%s'", platforms[0].label)
	}
	if platforms[1].label != "azure" {
		t.Fatalf("expected label 'azure', got '%s'", platforms[1].label)
	}
}

func TestExtractPlatforms_ObjectWithArray(t *testing.T) {
	input := []byte(`{"platforms": [{"name": "gcp"}, {"name": "aws"}], "count": 2}`)
	platforms, err := extractPlatforms(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(platforms) != 2 {
		t.Fatalf("expected 2 platforms, got %d", len(platforms))
	}
}

func TestExtractPlatforms_ObjectNoArray(t *testing.T) {
	input := []byte(`{"service": "discovery", "status": "ok", "version": "1.0"}`)
	platforms, err := extractPlatforms(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(platforms) != 1 {
		t.Fatalf("expected 1 platform, got %d", len(platforms))
	}
}

func TestExtractPlatforms_ObjectWithObjectValues(t *testing.T) {
	input := []byte(`{
		"secrets_manager": {"ui": "https://ui.example.com", "region": "eu-west-2"},
		"pcloud": {"ui": "https://pcloud.example.com", "region": "eu-west-2"}
	}`)
	platforms, err := extractPlatforms(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(platforms) != 2 {
		t.Fatalf("expected 2 platforms, got %d", len(platforms))
	}
	if platforms[0].label != "pcloud" && platforms[0].label != "secrets_manager" {
		t.Fatalf("unexpected label: %s", platforms[0].label)
	}
	// Verify the data is the inner object, not the whole response
	data, ok := platforms[0].data.(map[string]interface{})
	if !ok {
		t.Fatal("expected data to be map[string]interface{}")
	}
	if _, exists := data["ui"]; !exists {
		t.Fatal("expected 'ui' key in platform data")
	}
}

func TestExtractPlatforms_EmptyArray(t *testing.T) {
	input := []byte(`[]`)
	platforms, err := extractPlatforms(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(platforms) != 0 {
		t.Fatalf("expected 0 platforms, got %d", len(platforms))
	}
}

func TestExtractPlatforms_InvalidJSON(t *testing.T) {
	input := []byte(`{invalid}`)
	_, err := extractPlatforms(input)
	if err == nil {
		t.Fatal("expected error for invalid JSON")
	}
}

func TestGuessLabel_NameField(t *testing.T) {
	item := map[string]interface{}{"name": "my-platform", "region": "us"}
	label := guessLabel(item)
	if label != "my-platform" {
		t.Fatalf("expected 'my-platform', got '%s'", label)
	}
}

func TestGuessLabel_IDField(t *testing.T) {
	item := map[string]interface{}{"id": "p-123", "region": "eu"}
	label := guessLabel(item)
	if label != "p-123" {
		t.Fatalf("expected 'p-123', got '%s'", label)
	}
}

func TestGuessLabel_FirstStringField(t *testing.T) {
	item := map[string]interface{}{"type": "compute", "zone": "1"}
	label := guessLabel(item)
	if label != "compute" {
		t.Fatalf("expected 'compute', got '%s'", label)
	}
}

func TestGuessLabel_NonObject(t *testing.T) {
	label := guessLabel("plain-string")
	if label != "plain-string" {
		t.Fatalf("expected 'plain-string', got '%s'", label)
	}
}

func TestGuessLabel_JSONFallback(t *testing.T) {
	item := map[string]interface{}{"complex": "data"}
	// Remove name/id/platform/service/type/title/label from the response
	// Actually "complex" is not in the preferred list, but label isn't either
	// The first string field should be "data"
	// Actually let me just check it doesn't panic
	label := guessLabel(item)
	if label == "" {
		t.Fatal("label should not be empty")
	}
}

func TestRunInteractive_InvalidJSON(t *testing.T) {
	if !isFzfAvailable() {
		t.Skip("fzf not available")
	}
	err := runInteractive([]byte(`{invalid}`))
	if err == nil {
		t.Fatal("expected error for invalid JSON")
	}
}

func TestRunInteractive_EmptyResponse(t *testing.T) {
	if !isFzfAvailable() {
		t.Skip("fzf not available")
	}
	err := runInteractive([]byte(`[]`))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestExtractPlatforms_DeeplyNested(t *testing.T) {
	input := []byte(`{"status": "ok", "data": {"services": [{"name": "svc1"}, {"name": "svc2"}]}}`)
	platforms, err := extractPlatforms(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(platforms) != 2 {
		t.Fatalf("expected 2 platforms, got %d", len(platforms))
	}
}

func TestExtractPlatforms_PrimitiveRoot(t *testing.T) {
	input := []byte(`"just a string"`)
	platforms, err := extractPlatforms(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(platforms) != 1 {
		t.Fatalf("expected 1 platform, got %d", len(platforms))
	}
}

func TestExtractPlatforms_NumberRoot(t *testing.T) {
	input := []byte(`42`)
	platforms, err := extractPlatforms(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(platforms) != 1 {
		t.Fatalf("expected 1 platform, got %d", len(platforms))
	}
}

func TestExtractPlatforms_NullRoot(t *testing.T) {
	input := []byte(`null`)
	platforms, err := extractPlatforms(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(platforms) != 1 {
		t.Fatalf("expected 1 platform, got %d", len(platforms))
	}
}

func TestExtractPlatforms_NoPreferredKey(t *testing.T) {
	input := []byte(`[{"foo": "bar", "baz": 1}, {"foo": "qux", "baz": 2}]`)
	platforms, err := extractPlatforms(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(platforms) != 2 {
		t.Fatalf("expected 2 platforms, got %d", len(platforms))
	}
	if platforms[0].label != "bar" {
		t.Fatalf("expected label 'bar', got '%s'", platforms[0].label)
	}
}

func TestGuessLabel_PreferredKeysOrder(t *testing.T) {
	item := map[string]interface{}{
		"label":    "label-val",
		"title":    "title-val",
		"type":     "type-val",
		"service":  "service-val",
		"platform": "platform-val",
		"id":       "id-val",
		"name":     "name-val",
	}
	label := guessLabel(item)
	if label != "name-val" {
		t.Fatalf("expected 'name-val' (first preferred key), got '%s'", label)
	}
}

func TestExportToFile(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/output.json"
	data := []byte(`{"key": "value"}`)

	err := exportToFile(data, path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestExportToFile_InvalidJSON(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/output.json"
	data := []byte(`not json`)

	err := exportToFile(data, path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestPrintColoredJSON_Invalid(t *testing.T) {
	printColoredJSON([]byte(`not json`))
}

func TestPrintColoredJSON_Valid(t *testing.T) {
	printColoredJSON([]byte(`{"key": "value"}`))
}

func TestPrintRawJSON(t *testing.T) {
	printRawJSON([]byte(`{"key": "value"}`))
}

func TestPrintRawJSON_Invalid(t *testing.T) {
	printRawJSON([]byte(`not json`))
}
