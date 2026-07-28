package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

func main() {
	exportPath := flag.String("o", "", "export the full JSON response to a file")
	flag.Parse()

	fmt.Print("Enter your tenant: ")
	var tenant string
	fmt.Scanln(&tenant)
	tenant = strings.TrimSpace(tenant)
	if tenant == "" {
		fmt.Fprintln(os.Stderr, "tenant cannot be empty")
		os.Exit(1)
	}

	client := NewPlatformDiscoveryClient(tenant)
	data, err := client.Fetch()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if *exportPath != "" {
		if err := exportToFile(data, *exportPath); err != nil {
			fmt.Fprintf(os.Stderr, "Export error: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Output exported to %s\n", *exportPath)
	}

	if isFzfAvailable() {
		if err := runInteractive(data); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	} else {
		printColoredJSON(data)
	}
}
