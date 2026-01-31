package runner

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// ExecutionResult represents the result of running user code
type ExecutionResult struct {
	Stdout   string
	Stderr   string
	ExitCode int
	TimedOut bool
	MemoryKb int
}

// Runner handles safe code execution
type Runner struct {
	timeout time.Duration
}

// NewRunner creates a new Runner with default settings
func NewRunner() *Runner {
	return &Runner{
		timeout: 2 * time.Second,
	}
}

// Run executes user code safely with the given input
func (r *Runner) Run(code, language, input string) (*ExecutionResult, error) {
	log.Printf("🐳 Preparing to run %s code", language)

	// Create temporary directory for this execution
	tmpDir, err := os.MkdirTemp("", "algorun-*")
	if err != nil {
		return nil, fmt.Errorf("failed to create temp dir: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	// Write code to file
	codeFile, err := r.writeCodeFile(tmpDir, code, language)
	if err != nil {
		return nil, fmt.Errorf("failed to write code file: %w", err)
	}

	// Write input to file
	inputFile := filepath.Join(tmpDir, "input.txt")
	if err := os.WriteFile(inputFile, []byte(input), 0644); err != nil {
		return nil, fmt.Errorf("failed to write input file: %w", err)
	}

	// Execute based on language
	var result *ExecutionResult
	switch strings.ToLower(language) {
	case "python", "python3":
		result, err = r.runPython(tmpDir, codeFile, inputFile)
	case "cpp", "c++":
		result, err = r.runCpp(tmpDir, codeFile, inputFile)
	case "go", "golang":
		result, err = r.runGo(tmpDir, codeFile, inputFile)
	case "java":
		result, err = r.runJava(tmpDir, codeFile, inputFile)
	default:
		return nil, fmt.Errorf("unsupported language: %s", language)
	}

	if err != nil {
		return nil, err
	}

	log.Printf("✅ Execution completed: exit=%d, timeout=%v", result.ExitCode, result.TimedOut)
	return result, nil
}

// runPython executes Python code
func (r *Runner) runPython(tmpDir, codeFile, inputFile string) (*ExecutionResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), r.timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, "python3", codeFile)

	// Read input
	inputData, err := os.ReadFile(inputFile)
	if err != nil {
		return nil, err
	}
	cmd.Stdin = bytes.NewReader(inputData)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err = cmd.Run()

	result := &ExecutionResult{
		Stdout:   stdout.String(),
		Stderr:   stderr.String(),
		MemoryKb: 8192, // Approximate
	}

	if ctx.Err() == context.DeadlineExceeded {
		result.TimedOut = true
		result.ExitCode = -1
		return result, nil
	}

	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			result.ExitCode = exitErr.ExitCode()
		} else {
			result.ExitCode = -1
		}
	}

	return result, nil
}

// runCpp compiles and executes C++ code
func (r *Runner) runCpp(tmpDir, codeFile, inputFile string) (*ExecutionResult, error) {
	// Compile first
	outputFile := filepath.Join(tmpDir, "program")

	compileCtx, compileCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer compileCancel()

	compileCmd := exec.CommandContext(compileCtx, "g++",
		"-std=c++17",
		"-O2",
		"-o", outputFile,
		codeFile)

	var compileStderr bytes.Buffer
	compileCmd.Stderr = &compileStderr

	if err := compileCmd.Run(); err != nil {
		return &ExecutionResult{
			Stderr:   compileStderr.String(),
			ExitCode: 1,
		}, fmt.Errorf("compilation failed: %w", err)
	}

	// Execute compiled program
	ctx, cancel := context.WithTimeout(context.Background(), r.timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, outputFile)

	inputData, err := os.ReadFile(inputFile)
	if err != nil {
		return nil, err
	}
	cmd.Stdin = bytes.NewReader(inputData)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err = cmd.Run()

	result := &ExecutionResult{
		Stdout:   stdout.String(),
		Stderr:   stderr.String(),
		MemoryKb: 16384, // Approximate
	}

	if ctx.Err() == context.DeadlineExceeded {
		result.TimedOut = true
		result.ExitCode = -1
		return result, nil
	}

	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			result.ExitCode = exitErr.ExitCode()
		} else {
			result.ExitCode = -1
		}
	}

	return result, nil
}

// runGo compiles and executes Go code
func (r *Runner) runGo(tmpDir, codeFile, inputFile string) (*ExecutionResult, error) {
	// Compile first
	outputFile := filepath.Join(tmpDir, "program")

	compileCtx, compileCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer compileCancel()

	compileCmd := exec.CommandContext(compileCtx, "go", "build", "-o", outputFile, codeFile)
	compileCmd.Dir = tmpDir

	var compileStderr bytes.Buffer
	compileCmd.Stderr = &compileStderr

	if err := compileCmd.Run(); err != nil {
		return &ExecutionResult{
			Stderr:   compileStderr.String(),
			ExitCode: 1,
		}, fmt.Errorf("compilation failed: %w", err)
	}

	// Execute compiled program
	ctx, cancel := context.WithTimeout(context.Background(), r.timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, outputFile)

	inputData, err := os.ReadFile(inputFile)
	if err != nil {
		return nil, err
	}
	cmd.Stdin = bytes.NewReader(inputData)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err = cmd.Run()

	result := &ExecutionResult{
		Stdout:   stdout.String(),
		Stderr:   stderr.String(),
		MemoryKb: 12288, // Approximate
	}

	if ctx.Err() == context.DeadlineExceeded {
		result.TimedOut = true
		result.ExitCode = -1
		return result, nil
	}

	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			result.ExitCode = exitErr.ExitCode()
		} else {
			result.ExitCode = -1
		}
	}

	return result, nil
}

// writeCodeFile writes user code to a file with appropriate extension
func (r *Runner) writeCodeFile(dir, code, language string) (string, error) {
	var filename string
	switch strings.ToLower(language) {
	case "python", "python3":
		filename = "solution.py"
	case "cpp", "c++":
		filename = "solution.cpp"
	case "go", "golang":
		// Go requires package main
		if !strings.Contains(code, "package main") {
			code = "package main\n\n" + code
		}
		filename = "solution.go"
	case "java":
		filename = "Solution.java"
	default:
		return "", fmt.Errorf("unsupported language: %s", language)
	}

	filepath := filepath.Join(dir, filename)
	if err := os.WriteFile(filepath, []byte(code), 0644); err != nil {
		return "", err
	}

	return filepath, nil
}

// runJava compiles and executes Java code
func (r *Runner) runJava(tmpDir, codeFile, inputFile string) (*ExecutionResult, error) {
	// Compile first
	compileCtx, compileCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer compileCancel()

	compileCmd := exec.CommandContext(compileCtx, "javac", codeFile)
	compileCmd.Dir = tmpDir

	var compileStderr bytes.Buffer
	compileCmd.Stderr = &compileStderr

	if err := compileCmd.Run(); err != nil {
		return &ExecutionResult{
			Stderr:   compileStderr.String(),
			ExitCode: 1,
		}, fmt.Errorf("compilation failed: %w", err)
	}

	// Execute compiled program
	ctx, cancel := context.WithTimeout(context.Background(), r.timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, "java", "-cp", tmpDir, "Solution")

	inputData, err := os.ReadFile(inputFile)
	if err != nil {
		return nil, err
	}
	cmd.Stdin = bytes.NewReader(inputData)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err = cmd.Run()

	result := &ExecutionResult{
		Stdout:   stdout.String(),
		Stderr:   stderr.String(),
		MemoryKb: 20480, // Approximate
	}

	if ctx.Err() == context.DeadlineExceeded {
		result.TimedOut = true
		result.ExitCode = -1
		return result, nil
	}

	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			result.ExitCode = exitErr.ExitCode()
		} else {
			result.ExitCode = -1
		}
	}

	return result, nil
}

// captureOutput reads from a reader until EOF or timeout
func captureOutput(r io.Reader, timeout time.Duration) (string, error) {
	var buf bytes.Buffer
	done := make(chan error, 1)

	go func() {
		_, err := io.Copy(&buf, r)
		done <- err
	}()

	select {
	case <-time.After(timeout):
		return buf.String(), fmt.Errorf("timeout reading output")
	case err := <-done:
		return buf.String(), err
	}
}
