package judge

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/AkshitaJ0904/algorun/internal/problems"
	"github.com/AkshitaJ0904/algorun/internal/runner"
	"github.com/AkshitaJ0904/algorun/internal/testgen"
)

// Verdict constants representing different judging outcomes
const (
	VerdictAccepted          = "ACCEPTED"
	VerdictWrongAnswer       = "WRONG_ANSWER"
	VerdictTimeLimitExceeded = "TIME_LIMIT_EXCEEDED"
	VerdictRuntimeError      = "RUNTIME_ERROR"
	VerdictCompileError      = "COMPILE_ERROR"
)

// JudgeResult represents the complete result of judging a submission
type JudgeResult struct {
	Verdict         string       `json:"verdict"`
	Stdout          string       `json:"stdout"`
	Stderr          string       `json:"stderr"`
	TimeTakenMs     int          `json:"time_taken_ms"`
	MemoryUsedKb    int          `json:"memory_used_kb"`
	TestcasesPassed int          `json:"testcases_passed"`
	TotalTestcases  int          `json:"total_testcases"`
	Details         []TestResult `json:"details"`
}

// TestResult represents the result of a single test case
type TestResult struct {
	Input       string `json:"input"`
	Expected    string `json:"expected"`
	Actual      string `json:"actual"`
	Passed      bool   `json:"passed"`
	TimeTakenMs int    `json:"time_taken_ms"`
	Error       string `json:"error,omitempty"`
}

// Judge is the main judging engine
type Judge struct {
	runner    *runner.Runner
	generator *testgen.Generator
}

// NewJudge creates a new Judge instance
func NewJudge() *Judge {
	return &Judge{
		runner:    runner.NewRunner(),
		generator: testgen.NewGenerator(),
	}
}

// Judge evaluates a code submission against a problem
func (j *Judge) Judge(problem *problems.Problem, code string, language string) (*JudgeResult, error) {
	log.Printf("🔍 Starting judgment for problem: %s", problem.ID)

	result := &JudgeResult{
		Details: make([]TestResult, 0),
	}

	// Generate testcases
	log.Printf("🧪 Generating testcases...")
	testcases, err := j.generator.Generate(problem, 10)
	if err != nil {
		return nil, fmt.Errorf("testcase generation failed: %w", err)
	}

	result.TotalTestcases = len(testcases)
	log.Printf("✅ Generated %d testcases", len(testcases))

	var totalTime int
	var maxMemory int
	allPassed := true
	firstFailure := ""

	// Run each testcase
	for i, tc := range testcases {
		log.Printf("🏃 Running testcase %d/%d (%s)", i+1, len(testcases), tc.Type)

		start := time.Now()
		execResult, err := j.runner.Run(code, language, tc.Input)
		elapsed := time.Since(start)

		testResult := TestResult{
			Input:       tc.Input,
			Expected:    tc.Expected,
			TimeTakenMs: int(elapsed.Milliseconds()),
		}

		// Handle execution errors
		if err != nil {
			testResult.Passed = false
			testResult.Error = err.Error()
			testResult.Actual = ""
			result.Details = append(result.Details, testResult)

			if allPassed {
				result.Verdict = VerdictRuntimeError
				result.Stderr = err.Error()
				firstFailure = fmt.Sprintf("Runtime error on testcase %d", i+1)
				allPassed = false
			}
			continue
		}

		// Check for timeout
		if execResult.TimedOut {
			testResult.Passed = false
			testResult.Error = "Time limit exceeded"
			testResult.Actual = execResult.Stdout
			result.Details = append(result.Details, testResult)

			if allPassed {
				result.Verdict = VerdictTimeLimitExceeded
				result.Stderr = "Time limit exceeded (2000ms)"
				firstFailure = fmt.Sprintf("TLE on testcase %d", i+1)
				allPassed = false
			}
			continue
		}

		// Check for runtime errors
		if execResult.ExitCode != 0 {
			testResult.Passed = false
			testResult.Error = fmt.Sprintf("Exit code: %d", execResult.ExitCode)
			testResult.Actual = execResult.Stdout
			result.Details = append(result.Details, testResult)

			if allPassed {
				result.Verdict = VerdictRuntimeError
				result.Stderr = execResult.Stderr
				firstFailure = fmt.Sprintf("Runtime error on testcase %d", i+1)
				allPassed = false
			}
			continue
		}

		// Compare outputs
		testResult.Actual = execResult.Stdout
		testResult.Passed = j.compareOutputs(tc.Expected, execResult.Stdout)
		result.Details = append(result.Details, testResult)

		if testResult.Passed {
			result.TestcasesPassed++
			log.Printf("✅ Testcase %d passed", i+1)
		} else {
			if allPassed {
				result.Verdict = VerdictWrongAnswer
				result.Stdout = execResult.Stdout
				result.Stderr = execResult.Stderr
				firstFailure = fmt.Sprintf("Wrong answer on testcase %d", i+1)
				allPassed = false
			}
			log.Printf("❌ Testcase %d failed", i+1)
		}

		// Track metrics
		totalTime += testResult.TimeTakenMs
		if execResult.MemoryKb > maxMemory {
			maxMemory = execResult.MemoryKb
		}
	}

	// Set final verdict
	if allPassed {
		result.Verdict = VerdictAccepted
		log.Printf("🎉 All testcases passed!")
	} else {
		log.Printf("❌ %s", firstFailure)
	}

	// Calculate averages
	if len(testcases) > 0 {
		result.TimeTakenMs = totalTime / len(testcases)
	}
	result.MemoryUsedKb = maxMemory

	return result, nil
}

// compareOutputs compares expected and actual outputs with normalization
func (j *Judge) compareOutputs(expected, actual string) bool {
	// Normalize whitespace
	expected = strings.TrimSpace(expected)
	actual = strings.TrimSpace(actual)

	// Direct comparison
	if expected == actual {
		return true
	}

	// Line-by-line comparison (ignoring trailing whitespace)
	expectedLines := strings.Split(expected, "\n")
	actualLines := strings.Split(actual, "\n")

	if len(expectedLines) != len(actualLines) {
		return false
	}

	for i := range expectedLines {
		expLine := strings.TrimSpace(expectedLines[i])
		actLine := strings.TrimSpace(actualLines[i])
		if expLine != actLine {
			return false
		}
	}

	return true
}

// GetVerdict returns a human-readable verdict message
func GetVerdict(verdict string) string {
	switch verdict {
	case VerdictAccepted:
		return "✅ Accepted - All test cases passed!"
	case VerdictWrongAnswer:
		return "❌ Wrong Answer - Output doesn't match expected result"
	case VerdictTimeLimitExceeded:
		return "⏱️ Time Limit Exceeded - Code took too long to execute"
	case VerdictRuntimeError:
		return "💥 Runtime Error - Code crashed during execution"
	case VerdictCompileError:
		return "🔧 Compile Error - Code failed to compile"
	default:
		return "❓ Unknown Verdict"
	}
}
