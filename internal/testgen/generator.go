package testgen

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"time"

	"github.com/AkshitaJ0904/algorun/internal/problems"
)

// Testcase represents a single test case
type Testcase struct {
	Input       string
	Expected    string
	Type        string // "edge", "boundary", "random", "sample"
	Description string
}

// Generator creates testcases for problems
type Generator struct {
	rand *rand.Rand
}

// NewGenerator creates a new testcase generator
func NewGenerator() *Generator {
	return &Generator{
		rand: rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// Generate creates testcases for a given problem
func (g *Generator) Generate(problem *problems.Problem, count int) ([]Testcase, error) {
	var testcases []Testcase

	// Add sample testcases first
	for _, sample := range problem.Samples {
		testcases = append(testcases, Testcase{
			Input:       sample.Input,
			Expected:    sample.Output,
			Type:        "sample",
			Description: "Sample test case from problem",
		})
	}

	// Generate additional testcases based on problem type
	remaining := count - len(testcases)
	if remaining > 0 {
		generated, err := g.generateForProblem(problem, remaining)
		if err != nil {
			return testcases, err
		}
		testcases = append(testcases, generated...)
	}

	return testcases, nil
}

// generateForProblem generates testcases specific to the problem
func (g *Generator) generateForProblem(problem *problems.Problem, count int) ([]Testcase, error) {
	// Determine problem type from ID or config
	switch problem.ID {
	case "two-sum":
		return g.generateTwoSum(problem, count)
	case "reverse-string":
		return g.generateReverseString(problem, count)
	default:
		return g.generateGeneric(problem, count)
	}
}

// generateTwoSum generates testcases for the two-sum problem
func (g *Generator) generateTwoSum(problem *problems.Problem, count int) ([]Testcase, error) {
	var testcases []Testcase
	config := problem.GeneratorConfig

	minN := getConfigInt(config, "min_n", 2)
	maxN := getConfigInt(config, "max_n", 1000)

	// Edge case: minimum size
	if len(testcases) < count {
		nums := []int{1, 2}
		target := 3
		testcases = append(testcases, Testcase{
			Input:       formatTwoSumInput(nums, target),
			Expected:    "[0,1]",
			Type:        "edge",
			Description: "Minimum array size",
		})
	}

	// Edge case: duplicates
	if len(testcases) < count {
		nums := []int{3, 3}
		target := 6
		testcases = append(testcases, Testcase{
			Input:       formatTwoSumInput(nums, target),
			Expected:    "[0,1]",
			Type:        "edge",
			Description: "Array with duplicates",
		})
	}

	// Boundary case: large numbers
	if len(testcases) < count {
		nums := []int{1000000000, 999999999, 1}
		target := 1999999999
		testcases = append(testcases, Testcase{
			Input:       formatTwoSumInput(nums, target),
			Expected:    "[0,1]",
			Type:        "boundary",
			Description: "Large numbers",
		})
	}

	// Random cases
	for len(testcases) < count {
		size := minN + g.rand.Intn(min(maxN-minN+1, 20))
		nums := make([]int, size)

		for i := range nums {
			nums[i] = g.rand.Intn(2000) - 1000
		}

		// Ensure there's a valid answer
		idx1 := g.rand.Intn(size)
		idx2 := (idx1 + 1 + g.rand.Intn(size-1)) % size
		target := nums[idx1] + nums[idx2]

		expected := fmt.Sprintf("[%d,%d]", min(idx1, idx2), max(idx1, idx2))

		testcases = append(testcases, Testcase{
			Input:       formatTwoSumInput(nums, target),
			Expected:    expected,
			Type:        "random",
			Description: fmt.Sprintf("Random array of size %d", size),
		})
	}

	return testcases, nil
}

// generateReverseString generates testcases for string reversal
func (g *Generator) generateReverseString(problem *problems.Problem, count int) ([]Testcase, error) {
	var testcases []Testcase

	// Edge case: empty string
	testcases = append(testcases, Testcase{
		Input:       "",
		Expected:    "",
		Type:        "edge",
		Description: "Empty string",
	})

	// Edge case: single character
	if len(testcases) < count {
		testcases = append(testcases, Testcase{
			Input:       "a",
			Expected:    "a",
			Type:        "edge",
			Description: "Single character",
		})
	}

	// Edge case: palindrome
	if len(testcases) < count {
		testcases = append(testcases, Testcase{
			Input:       "racecar",
			Expected:    "racecar",
			Type:        "edge",
			Description: "Palindrome",
		})
	}

	// Random cases
	for len(testcases) < count {
		length := 1 + g.rand.Intn(50)
		str := g.randomString(length)
		reversed := reverseString(str)

		testcases = append(testcases, Testcase{
			Input:       str,
			Expected:    reversed,
			Type:        "random",
			Description: fmt.Sprintf("Random string of length %d", length),
		})
	}

	return testcases, nil
}

// generateGeneric generates generic testcases when problem-specific logic isn't available
func (g *Generator) generateGeneric(problem *problems.Problem, count int) ([]Testcase, error) {
	var testcases []Testcase

	// Use samples as templates
	if len(problem.Samples) > 0 {
		sample := problem.Samples[0]

		// Generate variations
		for len(testcases) < count {
			testcases = append(testcases, Testcase{
				Input:       sample.Input,
				Expected:    sample.Output,
				Type:        "generic",
				Description: "Generic test based on sample",
			})
		}
	}

	return testcases, nil
}

// Helper functions

func formatTwoSumInput(nums []int, target int) string {
	numsStr := make([]string, len(nums))
	for i, n := range nums {
		numsStr[i] = strconv.Itoa(n)
	}
	return fmt.Sprintf("[%s]\n%d", strings.Join(numsStr, ","), target)
}

func (g *Generator) randomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[g.rand.Intn(len(charset))]
	}
	return string(b)
}

func reverseString(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

func getConfigInt(config map[string]interface{}, key string, defaultVal int) int {
	if config == nil {
		return defaultVal
	}
	if val, ok := config[key]; ok {
		if intVal, ok := val.(float64); ok {
			return int(intVal)
		}
	}
	return defaultVal
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
