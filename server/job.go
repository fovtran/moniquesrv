package main

import (
	"encoding/json"
	"time"
)

// JobStatus represents the state of a job
type JobStatus string

const (
	StatusPending   JobStatus = "pending"
	StatusCompiling JobStatus = "compiling"
	StatusExecuting JobStatus = "executing"
	StatusCompleted JobStatus = "completed"
	StatusFailed    JobStatus = "failed"
)

// Stage represents the current sub-stage of the job
type Stage string

const (
	StageCompile Stage = "compiling"
	StageExecute Stage = "execution"
)

// Job represents a single execution request
type Job struct {
	ID          string            `json:"job_id"`
	Status      JobStatus         `json:"status"`
	Stage       Stage             `json:"stage"`
	StartTime   int64             `json:"start_time"`
	EndTime     *int64            `json:"end_time"`
	Duration    int64             `json:"duration_ms"`
	Message     string            `json:"message"`
	Stdout      string            `json:"stdout"`
	Stderr      string            `json:"stderr"`
	Files       []JobFile         `json:"files"`
	Env         map[string]string `json:"env"`
	CompileArgs string            `json:"compile_args"`
	ExecuteArgs string            `json:"execute_args"`
	Lang        string            `json:"language"`
}

// JobFile represents a file created or output by the job
type JobFile struct {
	Path    string `json:"path"`
	Content string `json:"content"` // Base64 encoded
}

// JobRequest represents the input payload
type JobRequest struct {
	Lang        string            `json:"language"`
	Files       map[string]string `json:"files"` // filename -> cdata
	Env         string            `json:"env"`
	CompileArgs string            `json:"compile_args"`
	ExecuteArgs string            `json:"execute_args"`
	WorkDir     string            `json:"work_dir"`
}

// JobStore manages active jobs in memory
type JobStore struct {
	jobs map[string]*Job
}

func NewJobStore() *JobStore {
	return &JobStore{
		jobs: make(map[string]*Job),
	}
}

func (s *JobStore) AddJob(job *Job) {
	s.jobs[job.ID] = job
}

func (s *JobStore) GetJob(id string) (*Job, bool) {
	j, ok := s.jobs[id]
	return j, ok
}

func (s *JobStore) UpdateJobStatus(id string, status JobStatus, stage Stage, message string) {
	if job, ok := s.jobs[id]; ok {
		job.Status = status
		job.Stage = stage
		job.Message = message
		now := time.Now().UnixMilli()
		if status == StatusPending {
			job.StartTime = now
		} else if status == StatusCompiling || status == StatusExecuting {
			job.StartTime = now
		} else if status == StatusCompleted || status == StatusFailed {
			job.EndTime = &now
			job.Duration = now - job.StartTime
		}
	}
}

func (s *JobStore) UpdateJobResult(id string, stdout, stderr string, files []JobFile) {
	if job, ok := s.jobs[id]; ok {
		job.Stdout = stdout
		job.Stderr = stderr
		job.Files = files
	}
}

func (s *JobStore) RemoveJob(id string) {
	delete(s.jobs, id)
}

func (s *JobStore) MarshalJSON() ([]byte, error) {
	// Helper to serialize status/stage
	return json.Marshal(s.jobs)
}