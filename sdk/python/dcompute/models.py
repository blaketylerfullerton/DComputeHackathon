from dataclasses import dataclass


@dataclass
class Job:
    """Returned after submitting a job."""
    id: str


@dataclass
class JobStatus:
    """Returned when checking a job's status."""
    status: str
    result: str = ""

    @property
    def is_terminal(self) -> bool:
        return self.status in ("completed", "failed")

    @property
    def succeeded(self) -> bool:
        return self.status == "completed"


@dataclass
class JobLogs:
    """Returned when fetching a job's logs."""
    logs: str
    
@dataclass
class Execution:
    """Result of run_command() or run_code()."""
    job_id: str
    status: str
    stdout: str = ""
    logs: str = ""

    @property
    def succeeded(self) -> bool:
        return self.status == "completed"
