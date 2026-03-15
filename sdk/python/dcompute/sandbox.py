from __future__ import annotations

from dataclasses import dataclass, field
from typing import Any, Dict, Optional

import requests

from .exceptions import APIError, SandboxNotFoundError


@dataclass
class ExecResult:
    """Result of executing a command inside a sandbox."""
    stdout: str = ""
    stderr: str = ""
    exit_code: int = 0


@dataclass
class Sandbox:
    """A persistent, interactive compute environment.

    Usage::

        from dcompute import Sandbox

        # Create a basic sandbox
        sandbox = Sandbox.create()

        # Create with a git repo cloned in
        sandbox = Sandbox.create(
            source={"git": {"url": "https://github.com/user/repo"}}
        )

        # Run commands
        result = sandbox.exec("echo hello")
        print(result.stdout)

        # Extend the timeout
        sandbox.extend_timeout(2 * 60 * 60 * 1000)  # add 2 hours

        # Clean up
        sandbox.destroy()
    """

    id: str
    status: str = "creating"
    expires_at: str = ""
    _api_url: str = field(default="", repr=False)
    _session: requests.Session = field(default_factory=requests.Session, repr=False)

    @classmethod
    def create(
        cls,
        *,
        api_url: str = "http://100.97.69.120:8080",
        image: str = "",
        source: Optional[Dict[str, Any]] = None,
        timeout_ms: int = 300_000,
    ) -> Sandbox:
        """Create a new sandbox and return it once it's running.

        Args:
            api_url: Base URL of the DCompute API.
            image: Container image for the sandbox environment.
            source: Optional source to initialise the sandbox with.
                    Supports ``{"git": {"url": "https://..."}}``.
            timeout_ms: Initial timeout in milliseconds (default 5 min).
        """
        session = requests.Session()
        body: Dict[str, Any] = {}
        if image:
            body["image"] = image
        if source:
            body["source"] = source
        if timeout_ms:
            body["timeout_ms"] = timeout_ms

        resp = session.post(f"{api_url.rstrip('/')}/sandboxes", json=body)
        _check(resp)

        data = resp.json()
        return cls(
            id=data["id"],
            status=data["status"],
            expires_at=data.get("expires_at", ""),
            _api_url=api_url.rstrip("/"),
            _session=session,
        )

    def exec(self, command: str) -> ExecResult:
        """Execute a command inside this sandbox."""
        resp = self._session.post(
            f"{self._api_url}/sandboxes/{self.id}/exec",
            json={"command": command},
        )
        _check(resp, sandbox_id=self.id)
        data = resp.json()
        return ExecResult(
            stdout=data.get("stdout", ""),
            stderr=data.get("stderr", ""),
            exit_code=data.get("exit_code", 0),
        )

    def extend_timeout(self, timeout_ms: int) -> str:
        """Add additional time to this sandbox's lifetime.

        Args:
            timeout_ms: Additional time in milliseconds.

        Returns:
            The new expiration timestamp as an ISO string.
        """
        resp = self._session.post(
            f"{self._api_url}/sandboxes/{self.id}/extend",
            json={"timeout_ms": timeout_ms},
        )
        _check(resp, sandbox_id=self.id)
        data = resp.json()
        self.expires_at = data.get("expires_at", self.expires_at)
        return self.expires_at

    def refresh(self) -> None:
        """Refresh this sandbox's status from the server."""
        resp = self._session.get(f"{self._api_url}/sandboxes/{self.id}")
        _check(resp, sandbox_id=self.id)
        data = resp.json()
        self.status = data["status"]
        self.expires_at = data.get("expires_at", self.expires_at)

    def destroy(self) -> None:
        """Destroy this sandbox and release all resources."""
        resp = self._session.delete(f"{self._api_url}/sandboxes/{self.id}")
        _check(resp, sandbox_id=self.id)
        self.status = "stopped"

    def __enter__(self) -> Sandbox:
        return self

    def __exit__(self, *_: object) -> None:
        self.destroy()


def _check(
    resp: requests.Response,
    sandbox_id: Optional[str] = None,
) -> None:
    if resp.status_code == 204:
        return
    if resp.status_code == 404 and sandbox_id:
        raise SandboxNotFoundError(sandbox_id)
    if not resp.ok:
        msg = resp.text
        try:
            msg = resp.json().get("error", msg)
        except ValueError:
            pass
        raise APIError(resp.status_code, msg)
