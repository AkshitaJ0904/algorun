package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/AkshitaJ0904/algorun/internal/judge"
	"github.com/AkshitaJ0904/algorun/internal/problems"
	"github.com/gorilla/mux"
)

// SubmitRequest represents a code submission from the client
type SubmitRequest struct {
	Language  string `json:"language"`
	Code      string `json:"code"`
	ProblemID string `json:"problemId"`
}

// SubmitResponse represents the judging result sent back to the client
type SubmitResponse struct {
	Verdict         string             `json:"verdict"`
	Stdout          string             `json:"stdout"`
	Stderr          string             `json:"stderr"`
	TimeTakenMs     int                `json:"time_taken_ms"`
	MemoryUsedKb    int                `json:"memory_used_kb"`
	TestcasesPassed int                `json:"testcases_passed"`
	TotalTestcases  int                `json:"total_testcases"`
	Details         []judge.TestResult `json:"details,omitempty"`
}

func main() {
	// Initialize router
	r := mux.NewRouter()

	// API routes
	r.HandleFunc("/submit", handleSubmit).Methods("POST", "OPTIONS")
	r.HandleFunc("/problems", handleListProblems).Methods("GET", "OPTIONS")
	r.HandleFunc("/problems/{id}", handleGetProblem).Methods("GET", "OPTIONS")
	r.HandleFunc("/health", handleHealth).Methods("GET")

	// Serve static frontend
	//r.PathPrefix("/").Handler(http.FileServer(http.Dir("./web")))
	// Serve static UI only when not hitting API
	// Serve ONLY index.html for "/", do NOT override API routes
	r.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./web/index.html")
	})

	// Enable CORS
	r.Use(corsMiddleware)

	// Start server
	port := getEnv("PORT", "8080")
	addr := fmt.Sprintf("0.0.0.0:%s", port)

	log.Printf("🚀 AlgoRun server starting on %s", addr)
	log.Printf("📂 Serving frontend from ./web")
	log.Printf("📊 API endpoints:")
	log.Printf("   POST /submit - Submit code for judging")
	log.Printf("   GET  /problems - List all problems")
	log.Printf("   GET  /problems/{id} - Get problem details")
	log.Printf("   GET  /health - Health check")

	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("❌ Server failed to start: %v", err)
	}
}

// handleSubmit processes code submission and returns judging results
func handleSubmit(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req SubmitRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validate request
	if req.Language == "" || req.Code == "" || req.ProblemID == "" {
		respondError(w, http.StatusBadRequest, "Missing required fields: language, code, problemId")
		return
	}

	log.Printf("📥 Received submission: problem=%s, language=%s", req.ProblemID, req.Language)

	// Load problem
	problemsDir := getEnv("PROBLEMS_DIR", "./problems")
	problemPath := filepath.Join(problemsDir, req.ProblemID+".json")

	problem, err := problems.LoadProblem(problemPath)
	if err != nil {
		log.Printf("❌ Failed to load problem: %v", err)
		respondError(w, http.StatusNotFound, fmt.Sprintf("Problem not found: %s", req.ProblemID))
		return
	}

	// Initialize judge
	j := judge.NewJudge()

	// Run judgment
	result, err := j.Judge(problem, req.Code, req.Language)
	if err != nil {
		log.Printf("❌ Judgment failed: %v", err)
		respondError(w, http.StatusInternalServerError, fmt.Sprintf("Judgment error: %v", err))
		return
	}

	// Prepare response
	response := SubmitResponse{
		Verdict:         result.Verdict,
		Stdout:          result.Stdout,
		Stderr:          result.Stderr,
		TimeTakenMs:     result.TimeTakenMs,
		MemoryUsedKb:    result.MemoryUsedKb,
		TestcasesPassed: result.TestcasesPassed,
		TotalTestcases:  result.TotalTestcases,
		Details:         result.Details,
	}

	log.Printf("✅ Judgment complete: verdict=%s, passed=%d/%d",
		result.Verdict, result.TestcasesPassed, result.TotalTestcases)

	json.NewEncoder(w).Encode(response)
}

// handleListProblems returns a list of all available problems
func handleListProblems(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	problemsDir := getEnv("PROBLEMS_DIR", "./problems")

	files, err := os.ReadDir(problemsDir)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to read problems directory")
		return
	}

	var problemList []map[string]string
	for _, file := range files {
		if filepath.Ext(file.Name()) == ".json" {
			//problemID := file.Name()[:len(file.Name())-5]

			problemPath := filepath.Join(problemsDir, file.Name())

			problem, err := problems.LoadProblem(problemPath)
			if err != nil {
				continue
			}

			problemList = append(problemList, map[string]string{
				"id":    problem.ID,
				"title": problem.Title,
			})
		}
	}

	json.NewEncoder(w).Encode(problemList)
}

// handleGetProblem returns details of a specific problem
func handleGetProblem(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	vars := mux.Vars(r)
	problemID := vars["id"]

	problemsDir := getEnv("PROBLEMS_DIR", "./problems")
	problemPath := filepath.Join(problemsDir, problemID+".json")

	problem, err := problems.LoadProblem(problemPath)
	if err != nil {
		respondError(w, http.StatusNotFound, "Problem not found")
		return
	}

	json.NewEncoder(w).Encode(problem)
}

// handleHealth returns server health status
func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "healthy",
		"service": "algorun",
	})
}

// corsMiddleware enables CORS for all routes
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// respondError sends an error response to the client
func respondError(w http.ResponseWriter, code int, message string) {
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{
		"error": message,
	})
}

// getEnv retrieves an environment variable or returns a default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
