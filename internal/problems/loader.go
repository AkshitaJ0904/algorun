package problems

import (
	"encoding/json"
	"fmt"
	"os"
)

// Problem represents a coding problem definition
type Problem struct {
	ID              string                 `json:"id"`
	Title           string                 `json:"title"`
	Description     string                 `json:"description"`
	Constraints     string                 `json:"constraints"`
	InputFormat     string                 `json:"input_format"`
	OutputFormat    string                 `json:"output_format"`
	Samples         []Sample               `json:"samples"`
	GeneratorConfig map[string]interface{} `json:"generator_config"`
}

// Sample represents a sample input/output pair
type Sample struct {
	Input  string `json:"input"`
	Output string `json:"output"`
}

// LoadProblem loads a problem definition from a JSON file
func LoadProblem(path string) (*Problem, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read problem file: %w", err)
	}

	var problem Problem
	if err := json.Unmarshal(data, &problem); err != nil {
		return nil, fmt.Errorf("failed to parse problem JSON: %w", err)
	}

	// Validate required fields
	if problem.ID == "" {
		return nil, fmt.Errorf("problem ID is required")
	}
	if problem.Title == "" {
		return nil, fmt.Errorf("problem title is required")
	}

	return &problem, nil
}

// SaveProblem saves a problem definition to a JSON file
func SaveProblem(path string, problem *Problem) error {
	data, err := json.MarshalIndent(problem, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal problem: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write problem file: %w", err)
	}

	return nil
}

// Validate checks if a problem definition is valid
func (p *Problem) Validate() []string {
	var errors []string

	if p.ID == "" {
		errors = append(errors, "ID is required")
	}
	if p.Title == "" {
		errors = append(errors, "Title is required")
	}
	if p.Description == "" {
		errors = append(errors, "Description is required")
	}
	if len(p.Samples) == 0 {
		errors = append(errors, "At least one sample is required")
	}

	// Validate samples
	for i, sample := range p.Samples {
		if sample.Input == "" {
			errors = append(errors, fmt.Sprintf("Sample %d: input is required", i+1))
		}
		if sample.Output == "" {
			errors = append(errors, fmt.Sprintf("Sample %d: output is required", i+1))
		}
	}

	return errors
}
