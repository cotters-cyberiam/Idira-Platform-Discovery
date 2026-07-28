package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

type platformItem struct {
	label string
	data  interface{}
}

func extractPlatforms(rawJSON []byte) ([]platformItem, error) {
	var data interface{}
	if err := json.Unmarshal(rawJSON, &data); err != nil {
		return nil, err
	}

	items := findArray(data)
	if items != nil {
		if len(items) == 0 {
			return nil, nil
		}
		var platforms []platformItem
		for _, item := range items {
			label := guessLabel(item)
			platforms = append(platforms, platformItem{label: label, data: item})
		}
		return platforms, nil
	}

	if m, ok := data.(map[string]interface{}); ok && hasObjectValues(m) {
		var platforms []platformItem
		for key, val := range m {
			platforms = append(platforms, platformItem{label: key, data: val})
		}
		return platforms, nil
	}

	label := guessLabel(data)
	return []platformItem{{label: label, data: data}}, nil
}

func findArray(data interface{}) []interface{} {
	switch v := data.(type) {
	case []interface{}:
		return v
	case map[string]interface{}:
		for _, val := range v {
			if arr := findArray(val); arr != nil {
				return arr
			}
		}
		return nil
	default:
		return nil
	}
}

func hasObjectValues(m map[string]interface{}) bool {
	for _, val := range m {
		if _, ok := val.(map[string]interface{}); ok {
			return true
		}
	}
	return false
}

func guessLabel(item interface{}) string {
	switch v := item.(type) {
	case map[string]interface{}:
		for _, key := range []string{"name", "id", "platform", "service", "type", "title", "label"} {
			if val, ok := v[key]; ok {
				return fmt.Sprintf("%v", val)
			}
		}
		for _, val := range v {
			if s, ok := val.(string); ok {
				return s
			}
		}
		data, _ := json.Marshal(v)
		return string(data)
	default:
		return fmt.Sprintf("%v", v)
	}
}

func runInteractive(rawJSON []byte) error {
	if !isFzfAvailable() {
		return fmt.Errorf("fzf not found")
	}

	platforms, err := extractPlatforms(rawJSON)
	if err != nil {
		return fmt.Errorf("failed to parse response: %w", err)
	}
	if len(platforms) == 0 {
		fmt.Println("No platforms found in response.")
		return nil
	}

	tmpDir, err := os.MkdirTemp("", "idira-fzf-*")
	if err != nil {
		return fmt.Errorf("failed to create temp directory: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	var labels []string
	for i, p := range platforms {
		data, err := json.MarshalIndent(p.data, "", "  ")
		if err != nil {
			continue
		}
		filePath := filepath.Join(tmpDir, fmt.Sprintf("%d.json", i))
		if err := os.WriteFile(filePath, data, 0644); err != nil {
			return fmt.Errorf("failed to write temp file: %w", err)
		}
		labels = append(labels, fmt.Sprintf("%d\t%s", i, p.label))
	}

	var previewCmd string
	if runtime.GOOS == "windows" {
		previewCmd = fmt.Sprintf("type %s\\{1}.json", tmpDir)
	} else {
		previewCmd = fmt.Sprintf("cat %s/{1}.json", tmpDir)
	}

	cmd := exec.Command("fzf", "--preview", previewCmd, "--with-nth", "2..", "--delimiter", "\t")
	cmd.Stdin = strings.NewReader(strings.Join(labels, "\n"))

	out, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 130 {
			return nil
		}
		return fmt.Errorf("fzf failed: %w", err)
	}

	selectedLine := strings.TrimSpace(string(out))
	parts := strings.SplitN(selectedLine, "\t", 2)
	selectedLabel := parts[0]
	if len(parts) == 2 {
		selectedLabel = parts[1]
	}
	for _, p := range platforms {
		if p.label == selectedLabel {
			data, _ := json.MarshalIndent(p.data, "", "  ")
			fmt.Println("--- Selected Platform ---")
			printColoredJSON(data)
			return nil
		}
	}

	return nil
}
