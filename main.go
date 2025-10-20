package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	// "flag"
)

func main() {
	arguments := flag.Args()

	v1FilePath := flag.String("v1-file", "", "Path of the JSON file containing V1 dashboard")
	v2FilePath := flag.String("v2-file", *v1FilePath, "Path of the JSON file containing V2 dashboard")

	if len(arguments) == 0 {
		fmt.Println("Usage: grafana-schema-convert.go [--v1-file] dashboard.json")
		flag.PrintDefaults()
		os.Exit(1)
	}

	// Read and unmarshal v1 into its specific struct
	v1Json, err := os.ReadFile(*v1FilePath)
	if err != nil {
		fmt.Println(fmt.Errorf("failed to read v1 file: %w", err))
		return
	}

	var v1 V1Schema
	if err := json.Unmarshal(v1Json, &v1); err != nil {
		fmt.Print("failed to unmarshal v1 file")
		return
	}

	// Transform v1 to v2 with explicit conversion logic
	v2 := V2Schema{
		Title: v1.Title,
		// Annotations:  v1.Annotations.List,
		Editable: v1.Editable,
		Links:    v1.Links,
		Tags:     v1.Tags,
	}

	// Marshal v2 and write to file
	v2Json, err := json.MarshalIndent(v2, "", "  ")
	if err != nil {
		fmt.Println("failed to marshal v2")
		return
	}

	if err := os.WriteFile(*v2FilePath, v2Json, 0644); err != nil {
		fmt.Println("failed to write v2 file")
		return
	}
}

func incrementVersion(){}

func splitJson() {}
