1.  **Architecture Overview**: The solution consists of a Go-based server handling concurrent compilation/execution jobs and two clients (Go and Python) for submitting jobs and polling results.
2.  **Server Logic**:
    *   **Compiler Detection**: Uses `os.Getenv` to check for compilers (nvcc, g++, go, python, julia) in the Windows PowerShell environment.
    *   **Job Management**: Maintains a map of active jobs with states (Pending, Compiling, Executing, Completed, Failed).
    *   **File Handling**: Accepts a JSON payload with `cdata` (Base64 encoded files) and `.env` strings. Extracts files to a temporary directory structure preserving the key hierarchy.
    *   **Execution Flow**:
        *   Stage 1: Compilation (e.g., `g++ -o main main.cpp`).
        *   Stage 2: Execution (e.g., `./main`).
        *   Stages are tracked independently to allow precise timing.
    *   **API**: Provides `/submit`, `/jobs/{id}/status`, and `/jobs/{id}/result` endpoints.
3.  **Client Logic**:
    *   **Go Client**: Structured HTTP client using `net/http`.
    *   **Python Client**: Uses `requests` library for HTTP interactions.
    *   **Features**: Encode files to `cdata`, handle `.env`, poll status, and retrieve logs.
4.  **Data Format**: JSON for API, Base64 for file content (`cdata`), and standard environment variable format (`.env`) for environment passing.
5.  **Output**: Generated files include the server implementation, Go client, Python client, and API documentation.