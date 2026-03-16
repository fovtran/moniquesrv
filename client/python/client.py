import base64
import json
import os
import requests
import time

API_BASE = "http://192.168.0.12:8084/api/v1"

class ExecutionClient:
    def __init__(self, base_url=API_BASE):
        self.base_url = base_url

    def submit_job(self, language, files, env="", compile_args="", execute_args="", work_dir=""):
        """
        Submits a job to the server.
        :param language: c++, cuda, go, python, julia
        :param files: dict {filename: content_string}
        :param env: .env string
        :param compile_args: compiler flags
        :param execute_args: execution flags
        :param work_dir: target directory inside temp
        """
        # Encode files to cdata (base64)
        cdata_files = {}
        for filename, content in files.items():
            cdata_files[filename] = base64.b64encode(content.encode('utf-8')).decode('utf-8')

        payload = {
            "language": language,
            "files": cdata_files,
            "env": env,
            "compile_args": compile_args,
            "execute_args": execute_args,
            "work_dir": work_dir
        }

        try:
            response = requests.post(f"{self.base_url}/submit", json=payload)
#            response.raise_for_status()
            data = response.json()
            return data.get("job_id")
        except requests.exceptions.RequestException as e:
            print(f"Submit error: {e}")
            return None

    def poll_status(self, job_id):
        """Polls the status endpoint."""
        try:
            response = requests.get(f"{self.base_url}/jobs/{job_id}/status")
            response.raise_for_status()
            return response.json()
        except requests.exceptions.RequestException as e:
            print(f"Poll error: {e}")
            return None

    def get_result(self, job_id):
        """Retrieves final results."""
        try:
            response = requests.get(f"{self.base_url}/jobs/{job_id}/result")
            response.raise_for_status()
            return response.json()
        except requests.exceptions.RequestException as e:
            print(f"Result error: {e}")
            return None

    def wait_for_completion(self, job_id, interval=1):
        """Polls until job is completed or failed."""
        while True:
            status_data = self.poll_status(job_id)
            if not status_data:
                break
            
            status = status_data.get("status")
            print(f"Job {job_id}: {status} ({status_data.get('stage')})")

            if status in ["completed", "failed"]:
                return status_data

            time.sleep(interval)

def main():
    import sys

    if len(sys.argv) < 2:
        print("Usage: python client.py <language> <file1> [<file2> ...]")
        print("Supported: c++, cuda, go, python, julia")
        sys.exit(1)

    language = sys.argv[1]
    files = {}

    # Read files
    for filename in sys.argv[2:]:
        if os.path.exists(filename):
            with open(filename, 'r', encoding='utf-8') as f:
                files[filename] = f.read()
        else:
            print(f"Warning: {filename} not found, skipping.")

    client = ExecutionClient()

    # Submit
    job_id = client.submit_job(language, files)
    if not job_id:
        sys.exit(1)

    print(f"Submitted job: {job_id}")

    # Wait and Poll
    result = client.wait_for_completion(job_id)

    if not result:
        sys.exit(1)

    print(f"\n=== Job {job_id} Status: {result['status']} ===")
    if result.get('duration_ms'):
        print(f"Total Duration: {result['duration_ms']} ms")
    print(f"Stage: {result.get('stage')}")
    print(f"Message: {result.get('message')}")

    if result.get('stdout'):
        print("\n--- STDOUT ---")
        print(result['stdout'])

    if result.get('stderr'):
        print("\n--- STDERR ---")
        print(result['stderr'])

    if result['status'] == "failed":
        sys.exit(1)

if __name__ == "__main__":
    main()
