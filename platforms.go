package main

import (
	"encoding/json"
	"fmt"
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
