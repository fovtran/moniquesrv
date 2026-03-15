package main

import (
//	"encoding/base64"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
//	"path/filepath"
	"strings"
//	"sync"
	"time"
        "encoding/json"
)

var (
	store = NewJobStore()
	port  = "8080"
)

func main() {
	// Check if running on Windows
	if os.Getenv("OS") == "Windows_NT" {
		port = "8080" // Default, can be overridden
	}

	http.HandleFunc("/api/v1/submit", SubmitHandler)
	http.HandleFunc("/api/v1/jobs/", JobHandler)

	fmt.Printf("Server listening on port %s\n", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func SubmitHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req JobRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	job := &Job{
		ID:          generateID(),
		Status:      StatusPending,
		Stage:       StageCompile,
		StartTime:   time.Now().UnixMilli(),
		Env:         ParseEnv(req.Env),
		CompileArgs: req.CompileArgs,
		ExecuteArgs: req.ExecuteArgs,
		Lang:        req.Lang,
	}

	store.AddJob(job)

	// Start execution in a goroutine
	go processJob(job, req)

	respondJSON(w, http.StatusOK, map[string]string{
		"job_id": job.ID,
		"status": string(StatusPending),
	})
}

func processJob(job *Job, req JobRequest) {
	// 1. Setup Environment
	targetDir, err := SetupFiles(req.Files, req.WorkDir)
	if err != nil {
		store.UpdateJobStatus(job.ID, StatusFailed, StageCompile, err.Error())
		store.RemoveJob(job.ID)
		return
	}

	// 2. Detect Compiler
	compiler, err := DetectCompiler(req.Lang)
	if err != nil {
		store.UpdateJobStatus(job.ID, StatusFailed, StageCompile, err.Error())
		store.RemoveJob(job.ID)
		return
	}

	// 3. Write Files
	if err := WriteFiles(req.Files, targetDir); err != nil {
		store.UpdateJobStatus(job.ID, StatusFailed, StageCompile, err.Error())
		store.RemoveJob(job.ID)
		return
	}

	// 4. Compilation Phase
	store.UpdateJobStatus(job.ID, StatusCompiling, StageCompile, "Compiling...")
	if err := CompileJob(job, compiler, targetDir); err != nil {
		store.UpdateJobStatus(job.ID, StatusFailed, StageCompile, err.Error())
		store.RemoveJob(job.ID)
		return
	}
	store.UpdateJobStatus(job.ID, StatusExecuting, StageExecute, "Execution started")

	// 5. Execution Phase
	stdout, stderr, err := ExecuteJob(job, targetDir)

	// 6. Cleanup
	os.RemoveAll(targetDir)

	// 7. Finalize
	if err != nil {
		store.UpdateJobStatus(job.ID, StatusFailed, StageExecute, err.Error())
	} else {
		store.UpdateJobStatus(job.ID, StatusCompleted, StageExecute, "Job completed successfully")
	}

	// Store outputs
	// Encode outputs to cdata for transfer if needed, or just text
	store.UpdateJobResult(job.ID, stdout, stderr, []JobFile{})
}

func JobHandler(w http.ResponseWriter, r *http.Request) {
	// Extract job ID from URL: /api/v1/jobs/{id}/status or /result
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 5 {
		http.Error(w, "Invalid URL", http.StatusBadRequest)
		return
	}

	jobID := parts[3]
	action := parts[4] // status or result

	job, ok := store.GetJob(jobID)
	if !ok {
		http.Error(w, "Job not found", http.StatusNotFound)
		return
	}

	if action == "status" {
		respondJSON(w, http.StatusOK, job)
	} else if action == "result" {
		// If job not completed, return pending or error
		if job.Status == StatusPending || job.Status == StatusCompiling || job.Status == StatusExecuting {
			respondJSON(w, http.StatusAccepted, map[string]string{
				"status": "pending",
				"message": "Job still running",
			})
			return
		}

		// If completed or failed, return results
		if job.Status == StatusCompleted || job.Status == StatusFailed {
			respondJSON(w, http.StatusOK, job)
		} else {
			respondJSON(w, http.StatusOK, job)
		}
	} else {
		http.Error(w, "Invalid action", http.StatusBadRequest)
	}
}

func generateID() string {
	return fmt.Sprintf("%d-%d-%d", time.Now().UnixNano(), os.Getpid(), os.Getpid())
}

func respondJSON(w http.ResponseWriter, code int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(payload)
}
