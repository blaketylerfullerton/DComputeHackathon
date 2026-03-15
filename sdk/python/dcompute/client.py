from __future__ import annotations

import socket
import time
from typing import Optional

import requests

from .exceptions import APIError, JobNotFoundError, JobTimeoutError
from .models import Execution, Job, JobLogs, JobStatus


class DCompute:
    """Client for the DCompute serverless compute API.

    Usage::

        client = DCompute("http://localhost:8080")
        job = client.submit(command="echo hello", image="python:3.11")
        result = client.wait(job.id)
        print(result.result)
    """

    def __init__(self, api_url: str = "http://localhost:8080"):
        self.api_url = api_url.rstrip("/")
        self._session = requests.Session()

    def submit(
        self,
        command: str,
        image: str = "python:3.11",
        code: str = "",
    ) -> Job:
        """Submit a compute job and return a Job with its ID."""
        resp = self._session.post(
            f"{self.api_url}/jobs",
            json={
                "image": image,
                "command": command,
                "code": code,
                "hostname": socket.gethostname(),
            },
        )
        self._check(resp)
        return Job(id=resp.json()["job_id"])

    def status(self, job_id: str) -> JobStatus:
        """Get the current status (and result if finished) of a job."""
        resp = self._session.get(f"{self.api_url}/jobs/{job_id}")
        self._check(resp, job_id=job_id)
        data = resp.json()
        return JobStatus(status=data["status"], result=data.get("result", ""))

    def logs(self, job_id: str) -> JobLogs:
        """Get the logs for a job."""
        resp = self._session.get(f"{self.api_url}/jobs/{job_id}/logs")
        self._check(resp, job_id=job_id)
        return JobLogs(logs=resp.json()["logs"])

    def wait(
        self,
        job_id: str,
        timeout: float = 60.0,
        poll_interval: float = 0.5,
    ) -> JobStatus:
        """Poll until the job reaches a terminal state or timeout is exceeded."""
        deadline = time.monotonic() + timeout
        while True:
            result = self.status(job_id)
            if result.is_terminal:
                return result
            if time.monotonic() >= deadline:
                raise JobTimeoutError(job_id, timeout)
            time.sleep(min(poll_interval, deadline - time.monotonic()))

    def _check(
        self,
        resp: requests.Response,
        job_id: Optional[str] = None,
    ) -> None:
        if resp.status_code == 404 and job_id:
            raise JobNotFoundError(job_id)
        if not resp.ok:
            msg = resp.text
            try:
                msg = resp.json().get("error", msg)
            except ValueError:
                pass
            raise APIError(resp.status_code, msg)
