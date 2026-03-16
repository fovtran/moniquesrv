# Remote Execution API Documentation

## Base URL
`http://localhost:8080/api/v1`

## Endpoints

curl -X POST "http://192.168.0.12:8084/api/v1/submit" -H "Content-Type: application/json" -d '{"name": "John Doe", "email": "john@example.com"}'

curl -X POST "http://192.168.0.12:8084/api/v1/submit" -H "Content-Type: application/json" -d '{
  "language": "python",
  "files": {
    "RHEOSTAT.py": "cdata_base64_encoded_string",
  },
  "env": "MY_VAR=value\nDEBUG=true",
  "work_dir": "src"
}'

### 1. Submit Job
Submits a compilation and execution job to the server.

**Method:** `POST`

**Request Body:**
```json
{
  "language": "c++", // Supported: c++, cuda, go, python, julia
  "files": {
    "main.cpp": "cdata_base64_encoded_string",
    "utils.cpp": "cdata_base64_encoded_string"
  },
  "env": "MY_VAR=value\nDEBUG=true",
  "compile_args": "-O2 -std=c++17",
  "execute_args": "",
  "work_dir": "src"
}
```

**Response:**
```json
{
  "job_id": "550e8400-e29b-41d4-a716-446655440000",
  "status": "pending"
}
```

### 2. Get Job Status
Polls the status of a specific job. Returns independent timing for compilation and execution stages.

**Method:** `GET`

**URL:** `/jobs/{job_id}/status`

**Response:**
```json
{
  "job_id": "550e8400-e29b-41d4-a716-446655440000",
  "status": "executing", // pending, compiling, executing, completed, failed
  "stage": "execution", // compiling, execution
  "start_time": 1698765432100,
  "end_time": null,
  "duration_ms": 0,
  "message": "Running binary..."
}
```

### 3. Get Job Result
Retrieves the stdout, stderr, and file outputs after completion.

**Method:** `GET`

**URL:** `/jobs/{job_id}/result`

**Response:**
```json
{
  "job_id": "550e8400-e29b-41d4-a716-446655440000",
  "stdout": "Hello World\n",
  "stderr": "",
  "files": [
    {
      "path": "main",
      "content": "cdata_base64..."
    }
  ]
}
```

## `cdata` Format
Files are sent as Base64 encoded strings to ensure compatibility with non-ASCII characters and binary data.

## Environment Variables
Environment variables are passed as a string in `.env` format (Key=Value per line).
