package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/AkshitaJ0904/algorun/internal/problems"
	"github.com/AkshitaJ0904/algorun/internal/testgen"
)

func main() {
	// Define subcommands
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "generate":
		generateCmd()
	case "list":
		listCmd()
	case "validate":
		validateCmd()
	default:
		fmt.Printf("Unknown command: %s\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}
}

// generateCmd generates and displays testcases for a problem
func generateCmd() {
	generateFlags := flag.NewFlagSet("generate", flag.ExitOnError)
	numTests := generateFlags.Int("n", 10, "Number of testcases to generate")
	verbose := generateFlags.Bool("v", false, "Verbose output")
	
	generateFlags.Parse(os.Args[2:])

	if generateFlags.NArg() < 1 {
		fmt.Println("Usage: algorun generate [options] <problem-id>")
		fmt.Println("\nOptions:")
		generateFlags.PrintDefaults()
		os.Exit(1)
	}

	problemID := generateFlags.Arg(0)
	problemsDir := getEnv("PROBLEMS_DIR", "./problems")
	problemPath := filepath.Join(problemsDir, problemID+".json")

	// Load problem
	problem, err := problems.LoadProblem(problemPath)
	if err != nil {
		log.Fatalf("❌ Failed to load problem: %v", err)
	}

	fmt.Printf("🧪 Generating %d testcases for: %s\n", *numTests, problem.Title)
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

	// Generate testcases
	generator := testgen.NewGenerator()
	testcases, err := generator.Generate(problem, *numTests)
	if err != nil {
		log.Fatalf("❌ Failed to generate testcases: %v", err)
	}

	// Display testcases
	for i, tc := range testcases {
		fmt.Printf("\n📝 Testcase #%d (%s)\n", i+1, tc.Type)
		fmt.Printf("Input:\n%s\n", tc.Input)
		fmt.Printf("Expected Output:\n%s\n", tc.Expected)
		
		if *verbose && tc.Description != "" {
			fmt.Printf("Description: %s\n", tc.Description)
		}
		
		if i < len(testcases)-1 {
			fmt.Println("────────────────────────────────────────────")
		}
	}

	fmt.Printf("\n✅ Generated %d testcases successfully\n", len(testcases))
}

// listCmd lists all available problems
func listCmd() {
	problemsDir := getEnv("PROBLEMS_DIR", "./problems")
	
	files, err := os.ReadDir(problemsDir)
	if err != nil {
		log.Fatalf("❌ Failed to read problems directory: %v", err)
	}

	fmt.Println("📚 Available Problems:")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

	count := 0
	for _, file := range files {
		if filepath.Ext(file.Name()) == ".json" {
			problemPath := filepath.Join(problemsDir, file.Name())
			problem, err := problems.LoadProblem(problemPath)
			if err != nil {
				continue
			}

			count++
			fmt.Printf("\n%d. %s\n", count, problem.Title)
			fmt.Printf("   ID: %s\n", problem.ID)
			fmt.Printf("   Description: %s\n", truncate(problem.Description, 80))
		}
	}

	if count == 0 {
		fmt.Println("No problems found.")
	} else {
		fmt.Printf("\n✅ Found %d problem(s)\n", count)
	}
}

// validateCmd validates problem JSON files
func validateCmd() {
	validateFlags := flag.NewFlagSet("validate", flag.ExitOnError)
	validateFlags.Parse(os.Args[2:])

	problemsDir := getEnv("PROBLEMS_DIR", "./problems")
	
	files, err := os.ReadDir(problemsDir)
	if err != nil {
		log.Fatalf("❌ Failed to read problems directory: %v", err)
	}

	fmt.Println("🔍 Validating problem files...")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

	valid := 0
	invalid := 0

	for _, file := range files {
		if filepath.Ext(file.Name()) != ".json" {
			continue
		}

		problemPath := filepath.Join(problemsDir, file.Name())
		problem, err := problems.LoadProblem(problemPath)
		
		if err != nil {
			fmt.Printf("❌ %s: %v\n", file.Name(), err)
			invalid++
			continue
		}

		// Additional validation
		errors := validateProblem(problem)
		if len(errors) > 0 {
			fmt.Printf("⚠️  %s:\n", file.Name())
			for _, e := range errors {
				fmt.Printf("   - %s\n", e)
			}
			invalid++
		} else {
			fmt.Printf("✅ %s\n", file.Name())
			valid++
		}
	}

	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Printf("Results: %d valid, %d invalid\n", valid, invalid)
}

// validateProblem performs additional validation on a problem
func validateProblem(p *problems.Problem) []string {
	var errors []string

	if p.ID == "" {
		errors = append(errors, "Missing problem ID")
	}
	if p.Title == "" {
		errors = append(errors, "Missing title")
	}
	if p.Description == "" {
		errors = append(errors, "Missing description")
	}
	if len(p.Samples) == 0 {
		errors = append(errors, "No sample test cases")
	}

	// Validate generator config
	if p.GeneratorConfig != nil {
		config := p.GeneratorConfig
		if minN, ok := config["min_n"].(float64); ok {
			if maxN, ok := config["max_n"].(float64); ok {
				if minN > maxN {
					errors = append(errors, "min_n is greater than max_n")
				}
			}
		}
	}

	return errors
}

// printUsage displays command usage information
func printUsage() {
	fmt.Println("AlgoRun CLI - Code Judge Management Tool")
	fmt.Println("\nUsage:")
	fmt.Println("  algorun <command> [options]")
	fmt.Println("\nCommands:")
	fmt.Println("  generate    Generate testcases for a problem")
	fmt.Println("  list        List all available problems")
	fmt.Println("  validate    Validate problem JSON files")
	fmt.Println("\nExamples:")
	fmt.Println("  algorun generate two-sum")
	fmt.Println("  algorun generate -n 20 two-sum")
	fmt.Println("  algorun list")
	fmt.Println("  algorun validate")
	fmt.Println("\nFor more help on a specific command:")
	fmt.Println("  algorun <command> -h")
}

// getEnv retrieves an environment variable or returns a default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// truncate shortens a string to the specified length
func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

// prettyPrint formats JSON for display
func prettyPrint(v interface{}) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		fmt.Printf("%v\n", v)
		return
	}
	fmt.Println(string(b))
}