package main

import (
	"encoding/json"
	"fmt"
	"os"
)

const (
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorBlue   = "\033[34m"
	colorCyan   = "\033[36m"
)

func printColoredJSON(data []byte) {
	var obj interface{}
	if err := json.Unmarshal(data, &obj); err != nil {
		fmt.Println(string(data))
		return
	}
	formatted, _ := json.MarshalIndent(obj, "", "  ")
	fmt.Println(colorCyan + string(formatted) + colorReset)
}

func printRawJSON(data []byte) {
	var obj interface{}
	if err := json.Unmarshal(data, &obj); err != nil {
		fmt.Println(string(data))
		return
	}
	formatted, _ := json.MarshalIndent(obj, "", "  ")
	fmt.Println(string(formatted))
}

func exportToFile(data []byte, path string) error {
	var obj interface{}
	if err := json.Unmarshal(data, &obj); err != nil {
		return os.WriteFile(path, data, 0644)
	}
	formatted, _ := json.MarshalIndent(obj, "", "  ")
	return os.WriteFile(path, formatted, 0644)
}
