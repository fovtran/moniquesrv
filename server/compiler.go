package main

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"fmt"
	"io/ioutil"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// DetectCompiler checks if a compiler exists in the environment variables
func DetectCompiler(lang string) (string, error) {
	var compiler string
	switch lang {
	case "c++":
		// Check PATH or common locations
		compiler = "g++"
	case "cuda":
		compiler = "nvcc"
	case "go":
		compiler = "go"
	case "python":
		compiler = "python"
	case "julia":
		compiler = "julia"
	default:
		return "", fmt.Errorf("unsupported language: %s", lang)
	}

	// Check if executable exists in PATH
	pathEnv := os.Getenv("PATH")
	pathDirs := strings.Split(pathEnv, string(os.PathListSeparator))
	for _, dir := range pathDirs {
		if _, err := os.Stat(filepath.Join(dir, compiler)); err == nil {
			return compiler, nil
		}
	}

	return "", fmt.Errorf("compiler '%s' not found in PATH", compiler)
}

// ExecuteCommand runs a command and captures stdout, stderr
func ExecuteCommand(name string, args []string, env []string, dir string) (string, string, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Env = env

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	return stdout.String(), stderr.String(), err
}

// DecodeCData decodes a base64 string
func DecodeCData(cdata string) ([]byte, error) {
	return base64.StdEncoding.DecodeString(cdata)
}

// SetupFiles extracts files from cdata payload to a temp directory
func SetupFiles(files map[string]string, workDir string) (string, error) {
	// Create temp directory
	tmpDir, err := ioutil.TempDir("", "exec-env-*")
	if err != nil {
		return "", fmt.Errorf("failed to create temp dir: %v", err)
	}

	// If workDir is specified, create it inside temp
	if workDir != "" {
		targetDir := filepath.Join(tmpDir, workDir)
		if err := os.MkdirAll(targetDir, 0755); err != nil {
			return "", fmt.Errorf("failed to create work dir: %v", err)
		}
		return tmpDir, nil
	}

	return tmpDir, nil
}

// WriteFiles writes the decoded cdata to the filesystem
func WriteFiles(files map[string]string, targetDir string) error {
	for path, cdata := range files {
		content, err := DecodeCData(cdata)
		if err != nil {
			return fmt.Errorf("decoding file %s failed: %v", path, err)
		}

		fullPath := filepath.Join(targetDir, path)
		// Ensure directory exists
		if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
			return fmt.Errorf("failed to create path %s: %v", fullPath, err)
		}

		if err := ioutil.WriteFile(fullPath, content, 0644); err != nil {
			return fmt.Errorf("failed to write file %s: %v", fullPath, err)
		}
	}
	return nil
}

// ParseEnv parses .env string into map
func ParseEnv(envStr string) map[string]string {
	envMap := make(map[string]string)
	if envStr == "" {
		return envMap
	}
	scanner := bufio.NewScanner(strings.NewReader(envStr))
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			envMap[parts[0]] = parts[1]
		}
	}
	return envMap
}

// CompileJob handles the compilation stage
func CompileJob(job *Job, compiler string, targetDir string) error {
	// Determine executable name based on language
	execName := "main"
	if job.Lang == "c++" || job.Lang == "cuda" {
		execName = "a.out"
	}

	var cmdArgs []string

	switch job.Lang {
	case "c++":
		cmdArgs = append(cmdArgs, job.CompileArgs, "-o", execName, "main.cpp")
	case "cuda":
		cmdArgs = append(cmdArgs, job.CompileArgs, "-o", execName, "main.cu")
	case "go":
		cmdArgs = append(cmdArgs, "build", "-o", execName, ".")
	case "python", "julia":
		// No compilation for interpreted languages, just prepare
		return nil
	}

	// Execute compilation
	_, stderr, err := ExecuteCommand(compiler, cmdArgs, nil, targetDir)
	if err != nil {
		return fmt.Errorf("compilation error: %v, stderr: %s", err, stderr)
	}

	// For Go, move the binary out of the build cache or ensure it's accessible
	if job.Lang == "go" {
		// Build usually puts binary in current dir or bin
		// We rely on the execution phase to find it or we can move it
		// For simplicity, we assume the execution command handles pathing or we move it
		src := filepath.Join(targetDir, execName)
		dst := filepath.Join(targetDir, "run")
		if _, err := os.Stat(src); err == nil {
			os.Rename(src, dst)
		}
	}

	return nil
}

// ExecuteJob handles the execution stage
func ExecuteJob(job *Job, targetDir string) (string, string, error) {
	var execName string
	var args []string

	switch job.Lang {
	case "c++":
		execName = "a.out"
	case "cuda":
		execName = "a.out"
	case "go":
		execName = "run"
	case "python":
		execName = "python"
	case "julia":
		execName = "julia"
	}

	if job.Lang == "go" {
		args = []string{"run"}
	}

	if job.ExecuteArgs != "" {
		// Parse simple args (split by space) - simple parsing for non-ascii
		args = append(args, strings.Fields(job.ExecuteArgs)...)
	}

	// Run the binary
	return ExecuteCommand(execName, args, nil, targetDir)
}