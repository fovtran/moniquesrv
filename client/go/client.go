package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
//	"strings"
	"time"
)

const API_BASE = "http://localhost:8084/api/v1"

// Client struct for Go
type Client struct {
	BaseURL string
}

func NewClient(baseURL string) *Client {
	return &Client{BaseURL: baseURL}
}

// SubmitJob submits a job to the server
func (c *Client) SubmitJob(job JobRequest) (string, error) {
	// Encode files to cdata
	cdataFiles := make(map[string]string)
	for k, v := range job.Files {
		cdataFiles[k] = base64.StdEncoding.EncodeToString([]byte(v))
	}

	payload := JobRequest{
		Lang:        job.Lang,
		Files:       cdataFiles,
		Env:         job.Env,
		CompileArgs: job.CompileArgs,
		ExecuteArgs: job.ExecuteArgs,
		WorkDir:     job.WorkDir,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	resp, err := http.Post(c.BaseURL+"/submit", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("server returned %d", resp.StatusCode)
	}

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)

	return result["job_id"].(string), nil
}

// PollStatus checks the status of a job
func (c *Client) PollStatus(jobID string) (*Job, error) {
	resp, err := http.Get(c.BaseURL + "/jobs/" + jobID + "/status")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var job Job
	json.NewDecoder(resp.Body).Decode(&job)
	return &job, nil
}

// GetResult retrieves the result
func (c *Client) GetResult(jobID string) (*Job, error) {
	resp, err := http.Get(c.BaseURL + "/jobs/" + jobID + "/result")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var job Job
	json.NewDecoder(resp.Body).Decode(&job)
	return &job, nil
}

// WaitForCompletion polls until the job is done
func (c *Client) WaitForCompletion(jobID string) (*Job, error) {
	for {
		job, err := c.PollStatus(jobID)
		if err != nil {
			return nil, err
		}

		if job.Status == StatusCompleted || job.Status == StatusFailed {
			return job, nil
		}

		// Wait before next poll
		time.Sleep(1 * time.Second)
	}
}

// JobRequest represents the request to the API
type JobRequest struct {
	Lang        string            `json:"language"`
	Files       map[string]string `json:"files"`
	Env         string            `json:"env"`
	CompileArgs string            `json:"compile_args"`
	ExecuteArgs string            `json:"execute_args"`
	WorkDir     string            `json:"work_dir"`
}

// Job represents the API response
type Job struct {
	ID          string     `json:"job_id"`
	Status      string     `json:"status"`
	Stage       string     `json:"stage"`
	StartTime   int64      `json:"start_time"`
	EndTime     *int64     `json:"end_time"`
	Duration    int64      `json:"duration_ms"`
	Message     string     `json:"message"`
	Stdout      string     `json:"stdout"`
	Stderr      string     `json:"stderr"`
	Files       []JobFile  `json:"files"`
	Env         map[string]string `json:"env"`
	CompileArgs string     `json:"compile_args"`
	ExecuteArgs string     `json:"execute_args"`
	Lang        string     `json:"language"`
}

type JobFile struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run client.go <language> <file1> [<file2> ...]")
		fmt.Println("Supported: c++, cuda, go, python, julia")
		os.Exit(1)
	}

	lang := os.Args[1]
	files := make(map[string]string)

	// Read files
	for _, file := range os.Args[2:] {
		content, err := ioutil.ReadFile(file)
		if err != nil {
			fmt.Printf("Error reading %s: %v\n", file, err)
			os.Exit(1)
		}
		files[file] = string(content)
	}

	client := NewClient(API_BASE)

	// Submit
	jobID, err := client.SubmitJob(JobRequest{
		Lang: lang,
		Files: files,
	})
	if err != nil {
		fmt.Printf("Submit error: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Submitted job: %s\n", jobID)

	// Wait and Poll
	job, err := client.WaitForCompletion(jobID)
	if err != nil {
		fmt.Printf("Polling error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("\n=== Job %s Status: %s ===\n", job.ID, job.Status)
	if job.Duration > 0 {
		fmt.Printf("Total Duration: %d ms\n", job.Duration)
	}
	fmt.Printf("Stage: %s\n", job.Stage)
	fmt.Printf("Message: %s\n", job.Message)

	if job.Stdout != "" {
		fmt.Println("\n--- STDOUT ---")
		fmt.Print(job.Stdout)
	}

	if job.Stderr != "" {
		fmt.Println("\n--- STDERR ---")
		fmt.Print(job.Stderr)
	}

	if job.Status == "failed" {
		os.Exit(1)
	}
}
