package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	fmt.Println("🔍 AlgoRun Directory Test")
	fmt.Println("=========================")
	fmt.Println()

	// Get current directory
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Printf("❌ Error getting current directory: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("📂 Current directory: %s\n", cwd)
	fmt.Println()

	// Check problems directory
	problemsDir := "./problems"
	fmt.Printf("📁 Checking: %s\n", problemsDir)

	// Check if directory exists
	info, err := os.Stat(problemsDir)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Printf("❌ Directory does not exist: %s\n", problemsDir)
			fmt.Println()
			fmt.Println("💡 Solution: Make sure you're running from the algorun root directory")
			os.Exit(1)
		}
		fmt.Printf("❌ Error accessing directory: %v\n", err)
		os.Exit(1)
	}

	if !info.IsDir() {
		fmt.Printf("❌ %s is not a directory!\n", problemsDir)
		os.Exit(1)
	}

	fmt.Printf("✅ Directory exists and is accessible\n")
	fmt.Println()

	// Read directory contents
	files, err := os.ReadDir(problemsDir)
	if err != nil {
		fmt.Printf("❌ Error reading directory: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("📄 Found %d file(s):\n", len(files))

	jsonCount := 0
	for _, file := range files {
		if file.IsDir() {
			fmt.Printf("   📁 %s (directory)\n", file.Name())
		} else {
			fmt.Printf("   📄 %s\n", file.Name())
			if filepath.Ext(file.Name()) == ".json" {
				jsonCount++

				// Try to read the file
				fullPath := filepath.Join(problemsDir, file.Name())
				data, err := os.ReadFile(fullPath)
				if err != nil {
					fmt.Printf("      ❌ Cannot read file: %v\n", err)
				} else {
					fmt.Printf("      ✅ Readable (%d bytes)\n", len(data))
				}
			}
		}
	}

	fmt.Println()
	fmt.Printf("📊 Summary: %d JSON file(s) found\n", jsonCount)

	if jsonCount == 0 {
		fmt.Println()
		fmt.Println("❌ No JSON files found!")
		fmt.Println("💡 Make sure you have .json files in the problems/ directory")
		os.Exit(1)
	}

	fmt.Println()
	fmt.Println("✅ All checks passed!")
	fmt.Println("💡 The server should be able to read problems.")
}
