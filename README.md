# Generated Project

## Summary
1.  **Server (`server/main.go`, `server/job.go`, `server/compiler.go`)**:
    *   Implements a REST API for remote execution.
    *   Detects compilers (nvcc, g++, go, python, julia) from environment variables.
    *   Handles file passing via `cdata` (Base64) and structure preservation.
    *   Manages job states (Pending, Compiling, Executing, Completed, Failed) with independent timing for stages.
    *   Executes compilation and execution commands sequentially in a goroutine.
    *   Provides endpoints: `/submit`, `/jobs/{id}/status`, `/jobs/{id}/result`.

2.  **Client (Go)**:
    *   Structured `Client` struct using `net/http`.
    *   Functions: `SubmitJob`, `PollStatus`, `GetResult`, `WaitForCompletion`.
    *   Handles encoding files to Base64 (`cdata`) before submission.

3.  **Client (Python)**:
    *   Uses `requests` library.
    *   Mirrors Go client functionality with `ExecutionClient` class.
    *   Handles file reading and Base64 encoding.

4.  **Documentation**:
    *   `docs/API.md` defines the JSON schema, endpoints, and data formats.

## Revisited Prompt
Refine the server logic to handle recursive directory structures more robustly for the file passing mechanism, and ensure the Go client properly handles non-ASCII characters in compile arguments during the polling loop.
