class DComputeError(Exception):
    """Base exception for all DCompute SDK errors."""


class APIError(DComputeError):
    """Raised when the API returns an unexpected HTTP status."""

    def __init__(self, status_code: int, message: str):
        self.status_code = status_code
        self.message = message
        super().__init__(f"HTTP {status_code}: {message}")


class JobNotFoundError(DComputeError):
    """Raised when a job ID does not exist."""

    def __init__(self, job_id: str):
        self.job_id = job_id
        super().__init__(f"job not found: {job_id}")


class JobTimeoutError(DComputeError):
    """Raised when wait() exceeds the given timeout."""

    def __init__(self, job_id: str, timeout: float):
        self.job_id = job_id
        self.timeout = timeout
        super().__init__(f"job {job_id} did not finish within {timeout}s")


class SandboxNotFoundError(DComputeError):
    """Raised when a sandbox ID does not exist."""

    def __init__(self, sandbox_id: str):
        self.sandbox_id = sandbox_id
        super().__init__(f"sandbox not found: {sandbox_id}")
