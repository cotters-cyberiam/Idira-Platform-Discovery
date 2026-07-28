package main

import (
	"os"
	"testing"
)

func TestExportToFile_CreatesFile(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/test.json"
	data := []byte(`{"hello": "world"}`)

	if err := exportToFile(data, path); err != nil {
		t.Fatalf("exportToFile failed: %v", err)
	}

	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Fatal("exported file does not exist")
	}

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read exported file: %v", err)
	}

	if string(content) != "{\n  \"hello\": \"world\"\n}" {
		t.Fatalf("unexpected content: %s", string(content))
	}
}

func TestExportToFile_OverwritesExisting(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/test.json"
	os.WriteFile(path, []byte(`old`), 0644)
	data := []byte(`{"new": "data"}`)

	if err := exportToFile(data, path); err != nil {
		t.Fatalf("exportToFile failed: %v", err)
	}

	content, _ := os.ReadFile(path)
	if string(content) != "{\n  \"new\": \"data\"\n}" {
		t.Fatalf("unexpected content: %s", string(content))
	}
}

func TestExportToFile_NestedJSON(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/nested.json"
	data := []byte(`{"level1": {"level2": {"level3": "deep"}}}`)

	if err := exportToFile(data, path); err != nil {
		t.Fatalf("exportToFile failed: %v", err)
	}

	content, _ := os.ReadFile(path)
	expected := "{\n  \"level1\": {\n    \"level2\": {\n      \"level3\": \"deep\"\n    }\n  }\n}"
	if string(content) != expected {
		t.Fatalf("unexpected indentation:\ngot:  %s\nwant: %s", string(content), expected)
	}
}

func TestExportToFile_EmptyObject(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/empty.json"
	data := []byte(`{}`)

	if err := exportToFile(data, path); err != nil {
		t.Fatalf("exportToFile failed: %v", err)
	}

	content, _ := os.ReadFile(path)
	if string(content) != "{}" {
		t.Fatalf("unexpected content: %s", string(content))
	}
}

func TestExportToFile_ArrayRoot(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/array.json"
	data := []byte(`[1, 2, 3]`)

	if err := exportToFile(data, path); err != nil {
		t.Fatalf("exportToFile failed: %v", err)
	}

	content, _ := os.ReadFile(path)
	expected := "[\n  1,\n  2,\n  3\n]"
	if string(content) != expected {
		t.Fatalf("unexpected content:\ngot:  %s\nwant: %s", string(content), expected)
	}
}

func TestExportToFile_PlainTextFallback(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/plain.txt"
	data := []byte(`hello world`)

	if err := exportToFile(data, path); err != nil {
		t.Fatalf("exportToFile failed: %v", err)
	}

	content, _ := os.ReadFile(path)
	if string(content) != "hello world" {
		t.Fatalf("unexpected content: %s", string(content))
	}
}
